package terminal

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pkg/sftp"
)

// Satu saluran SFTP per login melayani banyak permintaan sekaligus,
// jadi batas sesi sshd tidak tersentuh.
func opsiSFTP() []sftp.ClientOption {
	return []sftp.ClientOption{sftp.UseConcurrentReads(true), sftp.UseConcurrentWrites(true), sftp.MaxConcurrentRequestsPerFile(32)}
}

// Hanya jenis yang aman ditampilkan langsung. SVG dan HTML sengaja tidak ada (bisa membawa skrip).
var jenisLihat = map[string]string{
	"png": "image/png", "jpg": "image/jpeg", "jpeg": "image/jpeg", "gif": "image/gif", "webp": "image/webp", "bmp": "image/bmp", "avif": "image/avif",
	"mp4": "video/mp4", "m4v": "video/mp4", "webm": "video/webm", "ogv": "video/ogg", "mov": "video/quicktime", "mkv": "video/x-matroska",
	"mp3": "audio/mpeg", "m4a": "audio/mp4", "ogg": "audio/ogg", "wav": "audio/wav", "flac": "audio/flac",
	"pdf": "application/pdf",
}

// berkasSesi: wajib sudah login. Mengembalikan saluran sesuai hak saat ini (admin = root).
func (s *Server) berkasSesi(w http.ResponseWriter, r *http.Request) (*sesiWeb, *sftp.Client, int) {
	sw := s.sesi(r, true)
	if sw == nil {
		galat(w, http.StatusUnauthorized, "Belum masuk.")
		return nil, nil, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sw.admin != nil && time.Now().Before(sw.admin.sampai) {
		return sw, sw.admin.sftp, 1
	}
	return sw, sw.biasa, 0
}

func galatBerkas(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		galat(w, http.StatusNotFound, "File atau folder tidak ditemukan.")
	case errors.Is(err, os.ErrPermission):
		galat(w, http.StatusForbidden, "Akunmu tidak punya izin di sini.")
	default:
		galat(w, http.StatusBadRequest, "Operasi gagal (mungkin sudah ada, atau disk penuh).")
	}
}

func jalurSah(v string) (string, bool) {
	if v == "" {
		v = "."
	}
	return v, len(v) <= 4000 && !strings.ContainsRune(v, 0)
}

func namaSah(n string) bool {
	return n != "" && n != "." && n != ".." && len(n) <= 250 && !strings.ContainsAny(n, "/\x00")
}

func (s *Server) daftar(w http.ResponseWriter, r *http.Request) {
	sw, c, adm := s.berkasSesi(w, r)
	if sw == nil {
		return
	}
	jalur, ok := jalurSah(r.URL.Query().Get("dir"))
	if !ok {
		galat(w, http.StatusBadRequest, "Jalur tidak sah.")
		return
	}
	asli, err := c.RealPath(jalur)
	if err != nil {
		galatBerkas(w, err)
		return
	}
	isi, err := c.ReadDir(asli)
	if err != nil {
		galatBerkas(w, err)
		return
	}
	type baris struct {
		Nama   string `json:"nama"`
		Folder bool   `json:"folder"`
		Biasa  bool   `json:"biasa"`
		Ukuran int64  `json:"ukuran"`
		Waktu  int64  `json:"waktu"`
		Tautan string `json:"tautan,omitempty"`
	}
	hasil := []baris{}
	for _, f := range isi[:min(len(isi), maksDaftar)] {
		b := baris{Nama: strings.ToValidUTF8(f.Name(), "�"), Folder: f.IsDir(), Biasa: f.Mode().IsRegular(), Ukuran: f.Size(), Waktu: f.ModTime().Unix()}
		if f.Mode()&fs.ModeSymlink != 0 { // ikuti untuk tahu jenisnya, tapi tetap ditandai sebagai tautan
			p := path.Join(asli, f.Name())
			b.Tautan, _ = c.ReadLink(p)
			if t, err := c.Stat(p); err == nil {
				b.Folder, b.Biasa, b.Ukuran, b.Waktu = t.IsDir(), t.Mode().IsRegular(), t.Size(), t.ModTime().Unix()
			}
		}
		hasil = append(hasil, b)
	}
	sort.Slice(hasil, func(i, j int) bool {
		if hasil[i].Folder != hasil[j].Folder {
			return hasil[i].Folder
		}
		return strings.ToLower(hasil[i].Nama) < strings.ToLower(hasil[j].Nama)
	})
	if adm == 1 {
		s.audit.Printf("daftar user=%s ip=%s admin=1 jalur=%q", sw.user, ipKlien(r), asli)
	}
	jawab(w, http.StatusOK, map[string]any{"dir": asli, "user": sw.user, "admin": s.sisaAdmin(sw), "isi": hasil})
}

// bukaBiasa membuka file biasa (bukan folder atau perangkat).
func bukaBiasa(c *sftp.Client, jalur string) (*sftp.File, os.FileInfo, error) {
	info, err := c.Stat(jalur)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil, errors.New("bukan file biasa")
	}
	f, err := c.Open(jalur)
	return f, info, err
}

// penyentuh memperpanjang sesi login selama data masih mengalir.
type penyentuh struct {
	w  io.Writer
	s  *Server
	sw *sesiWeb
}

func (p penyentuh) Write(b []byte) (int, error) {
	p.s.sentuh(p.sw)
	return p.w.Write(b)
}

func (s *Server) unduh(w http.ResponseWriter, r *http.Request) {
	sw, c, adm := s.berkasSesi(w, r)
	if sw == nil {
		return
	}
	jalur, _ := jalurSah(r.URL.Query().Get("path"))
	f, info, err := bukaBiasa(c, jalur)
	if err != nil {
		galatBerkas(w, err)
		return
	}
	defer f.Close()
	// Selalu sebagai lampiran, supaya file HTML tidak dijalankan di alamat dashboard.
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(path.Base(jalur)))
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	s.audit.Printf("unduh user=%s ip=%s admin=%d ukuran=%d jalur=%q", sw.user, ipKlien(r), adm, info.Size(), jalur)
	_, _ = f.WriteTo(penyentuh{w, s, sw})
}

// pembaca memberi http.ServeContent kemampuan lompat, dengan penyangga besar
// supaya permintaan SFTP berjalan beberapa sekaligus.
type pembaca struct {
	f              *sftp.File
	ukuran, posisi int64
	awal           int64
	penyangga      []byte
	s              *Server
	sw             *sesiWeb
}

func (p *pembaca) Seek(o int64, dari int) (int64, error) {
	switch dari {
	case io.SeekCurrent:
		o += p.posisi
	case io.SeekEnd:
		o += p.ukuran
	}
	if o < 0 {
		return 0, fs.ErrInvalid
	}
	p.posisi = o
	return o, nil
}

func (p *pembaca) Read(b []byte) (int, error) {
	if p.posisi >= p.ukuran {
		return 0, io.EOF
	}
	if p.posisi < p.awal || p.posisi >= p.awal+int64(len(p.penyangga)) {
		buf := make([]byte, min(256<<10, p.ukuran-p.posisi))
		n, err := p.f.ReadAt(buf, p.posisi)
		if n == 0 {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return 0, err
		}
		p.penyangga, p.awal = buf[:n], p.posisi
		p.s.sentuh(p.sw)
	}
	n := copy(b, p.penyangga[p.posisi-p.awal:])
	p.posisi += int64(n)
	return n, nil
}

func (s *Server) lihat(w http.ResponseWriter, r *http.Request) {
	sw, c, adm := s.berkasSesi(w, r)
	if sw == nil {
		return
	}
	jalur, _ := jalurSah(r.URL.Query().Get("path"))
	sebagaiTeks := r.URL.Query().Get("teks") == "1"
	jenis := jenisLihat[strings.ToLower(strings.TrimPrefix(path.Ext(jalur), "."))]
	if !sebagaiTeks && jenis == "" {
		galat(w, http.StatusUnsupportedMediaType, "Jenis file ini tidak bisa dipratinjau.")
		return
	}
	f, info, err := bukaBiasa(c, jalur)
	if err != nil {
		galatBerkas(w, err)
		return
	}
	defer f.Close()
	if a := r.Header.Get("Range"); a == "" || strings.HasPrefix(a, "bytes=0-") {
		s.audit.Printf("lihat user=%s ip=%s admin=%d jalur=%q", sw.user, ipKlien(r), adm, jalur)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "inline")
	if !sebagaiTeks {
		w.Header().Set("Content-Type", jenis)
		http.ServeContent(w, r, "", info.ModTime(), &pembaca{f: f, ukuran: info.Size(), s: s, sw: sw})
		return
	}
	isi, err := io.ReadAll(io.LimitReader(f, maksTeks))
	if err != nil {
		galatBerkas(w, err)
		return
	}
	if strings.ContainsRune(string(isi), 0) {
		galat(w, http.StatusUnsupportedMediaType, "Ini bukan file teks.")
		return
	}
	terpotong := "0"
	if info.Size() > int64(len(isi)) {
		terpotong = "1"
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Terpotong", terpotong)
	if !utf8.Valid(isi) {
		isi = []byte(strings.ToValidUTF8(string(isi), "�"))
	}
	_, _ = w.Write(isi)
}

type pembacaHidup struct {
	r  io.Reader
	s  *Server
	sw *sesiWeb
}

func (p pembacaHidup) Read(b []byte) (int, error) {
	p.s.sentuh(p.sw)
	return p.r.Read(b)
}

// unggah mengalirkan isi ke nama sementara, lalu mengganti namanya kalau sudah lengkap.
func (s *Server) unggah(w http.ResponseWriter, r *http.Request) {
	if !asalSah(r) || r.Header.Get("Content-Type") != "application/octet-stream" {
		galat(w, http.StatusForbidden, "Permintaan ditolak.")
		return
	}
	sw, c, adm := s.berkasSesi(w, r)
	if sw == nil {
		return
	}
	q := r.URL.Query()
	nama := q.Get("nama")
	dir, ok := jalurSah(q.Get("dir"))
	if !ok || !namaSah(nama) {
		galat(w, http.StatusBadRequest, "Nama file tidak sah.")
		return
	}
	tujuan, timpa := path.Join(dir, nama), q.Get("timpa") == "1"
	badan := http.MaxBytesReader(w, r.Body, maksUnggah)
	tujuan, n, err := simpanBerkas(c, tujuan, pembacaHidup{badan, s, sw}, r.ContentLength, timpa, adm == 1)
	if err != nil {
		_, _ = io.Copy(io.Discard, badan) // habiskan kiriman supaya browser menerima jawabannya
		if errors.Is(err, errSudahAda) {
			galat(w, http.StatusConflict, "Sudah ada file dengan nama itu.")
			return
		}
		if errors.Is(err, errBukanRoot) {
			galat(w, http.StatusForbidden, pesanBukanRoot)
			return
		}
		if errors.Is(err, errTautan) {
			galat(w, http.StatusBadRequest, "Itu tautan (symlink). Unggah langsung ke folder tujuannya.")
			return
		}
		galatBerkas(w, err)
		return
	}
	s.audit.Printf("unggah user=%s ip=%s admin=%d ukuran=%d jalur=%q", sw.user, ipKlien(r), adm, n, tujuan)
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
}

var (
	errSudahAda  = errors.New("sudah ada")
	errTautan    = errors.New("tautan")
	errBukanRoot = errors.New("folder tidak dikuasai root")
)

const pesanBukanRoot = "Mode admin hanya menulis ke folder milik root. Folder ini bisa diubah user lain; matikan mode admin atau pakai Terminal."

// dikuasaiRoot mengembalikan jalur asli folder, hanya kalau tiap bagiannya dari "/" milik root
// dan tidak bisa ditulisi user lain. Dengan begitu tidak ada yang bisa menukar isinya
// selagi root menulis, jadi tidak perlu berlomba dengan siapa pun.
func dikuasaiRoot(c *sftp.Client, dir string) (string, error) {
	asli, err := c.RealPath(dir)
	if err != nil {
		return "", err
	}
	for p := asli; ; p = path.Dir(p) {
		i, err := c.Lstat(p)
		if err != nil {
			return "", err
		}
		st, ok := i.Sys().(*sftp.FileStat)
		if !ok || !i.IsDir() || st.UID != 0 || i.Mode().Perm()&0o002 != 0 || (i.Mode().Perm()&0o020 != 0 && st.GID != 0) {
			return "", errBukanRoot
		}
		if p == "/" {
			return asli, nil
		}
	}
}

// simpanBerkas menulis isi ke dalam folder sementara yang hanya bisa dibuka pemiliknya,
// lalu memindahkannya ke tujuan kalau sudah lengkap. Tautan (symlink) tidak pernah diikuti:
// menimpanya ditolak, supaya file yang ditunjuk tidak berubah tanpa disadari.
func simpanBerkas(c *sftp.Client, tujuan string, isi io.Reader, panjang int64, timpa, admin bool) (string, int64, error) {
	if admin { // dipakai jalur aslinya, jadi tidak ada tautan di tengah jalur
		dir, err := dikuasaiRoot(c, path.Dir(tujuan))
		if err != nil {
			return "", 0, err
		}
		tujuan = path.Join(dir, path.Base(tujuan))
	}
	periksa := func() (fs.FileInfo, error) { // nil, nil = belum ada
		i, err := c.Lstat(tujuan)
		switch {
		case errors.Is(err, os.ErrNotExist):
			return nil, nil
		case err != nil:
			return nil, err
		case !timpa:
			return nil, errSudahAda
		case i.Mode()&fs.ModeSymlink != 0:
			return nil, errTautan
		}
		return i, nil
	}
	if _, err := periksa(); err != nil {
		return "", 0, err
	}

	folder := path.Join(path.Dir(tujuan), ".unggah-"+acak(6))
	if err := c.Mkdir(folder); err != nil {
		return "", 0, err
	}
	sementara := path.Join(folder, "isi")
	selesai := false
	defer func() {
		if !selesai { // batal atau gagal: tidak boleh ada sisa
			_ = c.Remove(sementara)
		}
		_ = c.RemoveDirectory(folder)
	}()
	// Ditutup SEBELUM ada isinya. setgid warisan folder induk dipertahankan supaya grup file tetap benar.
	info, err := c.Stat(folder)
	if err != nil {
		return "", 0, err
	}
	if err := c.Chmod(folder, 0o700|info.Mode()&fs.ModeSetgid); err != nil {
		return "", 0, err
	}

	f, err := c.OpenFile(sementara, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		return "", 0, err
	}
	n, err := f.ReadFromWithConcurrency(isi, 32)
	if errTutup := f.Close(); err == nil {
		err = errTutup
	}
	if err == nil && panjang >= 0 && n != panjang {
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return "", 0, err
	}

	if !timpa {
		err = c.Rename(sementara, tujuan) // gagal kalau sudah ada
	} else {
		lama, errLama := periksa() // diperiksa lagi: bisa berubah selama unggahan
		if errLama != nil {
			return "", 0, errLama
		}
		if lama != nil {
			// Pemilik dulu, baru izin: chown menghapus bit setuid dan setgid.
			if st, ok := lama.Sys().(*sftp.FileStat); ok && admin {
				if err := c.Chown(sementara, int(st.UID), int(st.GID)); err != nil {
					return "", 0, err
				}
			}
			if err := c.Chmod(sementara, lama.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky)); err != nil {
				return "", 0, err
			}
		}
		err = c.PosixRename(sementara, tujuan) // ganti secara utuh
	}
	if err != nil {
		return "", 0, err
	}
	selesai = true
	return tujuan, n, nil
}

func (s *Server) folderBaru(w http.ResponseWriter, r *http.Request) {
	d, ok := data(w, r)
	if !ok {
		return
	}
	sw, c, adm := s.berkasSesi(w, r)
	if sw == nil {
		return
	}
	nama, _ := d["nama"].(string)
	mentah, _ := d["dir"].(string)
	dir, ok := jalurSah(mentah)
	if !ok || !namaSah(nama) {
		galat(w, http.StatusBadRequest, "Nama folder tidak sah.")
		return
	}
	if adm == 1 {
		asli, err := dikuasaiRoot(c, dir)
		if errors.Is(err, errBukanRoot) {
			galat(w, http.StatusForbidden, pesanBukanRoot)
			return
		} else if err != nil {
			galatBerkas(w, err)
			return
		}
		dir = asli
	}
	jalur := path.Join(dir, nama)
	if err := c.Mkdir(jalur); err != nil {
		galatBerkas(w, err)
		return
	}
	s.audit.Printf("folder_baru user=%s ip=%s admin=%d jalur=%q", sw.user, ipKlien(r), adm, jalur)
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
}
