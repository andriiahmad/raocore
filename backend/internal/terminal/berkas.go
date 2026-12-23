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
	}
	hasil := []baris{}
	for _, f := range isi[:min(len(isi), maksDaftar)] {
		if f.Mode()&fs.ModeSymlink != 0 { // tautan: ikuti untuk tahu jenisnya
			if t, err := c.Stat(path.Join(asli, f.Name())); err == nil {
				hasil = append(hasil, baris{f.Name(), t.IsDir(), t.Mode().IsRegular(), t.Size(), t.ModTime().Unix()})
				continue
			}
		}
		hasil = append(hasil, baris{strings.ToValidUTF8(f.Name(), "�"), f.IsDir(), f.Mode().IsRegular(), f.Size(), f.ModTime().Unix()})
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
	tolak := func(err error) {
		_, _ = io.Copy(io.Discard, badan) // habiskan kiriman supaya browser menerima jawabannya
		galatBerkas(w, err)
	}
	if !timpa {
		if _, err := c.Lstat(tujuan); err == nil {
			_, _ = io.Copy(io.Discard, badan)
			galat(w, http.StatusConflict, "Sudah ada file dengan nama itu.")
			return
		} else if !errors.Is(err, os.ErrNotExist) {
			tolak(err)
			return
		}
	}
	sementara := path.Join(dir, ".unggah-"+acak(6))
	f, err := c.OpenFile(sementara, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		tolak(err)
		return
	}
	selesai := false
	defer func() {
		if !selesai { // batal atau gagal: tidak boleh ada sisa
			_ = c.Remove(sementara)
		}
	}()
	n, err := f.ReadFromWithConcurrency(pembacaHidup{badan, s, sw}, 32)
	if errTutup := f.Close(); err == nil {
		err = errTutup
	}
	if err == nil && r.ContentLength >= 0 && n != r.ContentLength {
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		tolak(err)
		return
	}
	if timpa {
		if lama, err := c.Stat(tujuan); err == nil {
			// Tautan: ganti isi file yang ditunjuk, bukan tautannya. Izin (dan pemilik) dipertahankan.
			if asli, err := c.RealPath(tujuan); err == nil {
				tujuan = asli
			}
			_ = c.Chmod(sementara, lama.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky))
			if st, ok := lama.Sys().(*sftp.FileStat); ok && adm == 1 {
				if err := c.Chown(sementara, int(st.UID), int(st.GID)); err != nil {
					galatBerkas(w, err)
					return
				}
			}
		}
		err = c.PosixRename(sementara, tujuan) // ganti secara utuh
	} else {
		err = c.Rename(sementara, tujuan) // gagal kalau sudah ada
	}
	if err != nil {
		galatBerkas(w, err)
		return
	}
	selesai = true
	s.audit.Printf("unggah user=%s ip=%s admin=%d ukuran=%d jalur=%q", sw.user, ipKlien(r), adm, n, tujuan)
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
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
	jalur := path.Join(dir, nama)
	if err := c.Mkdir(jalur); err != nil {
		galatBerkas(w, err)
		return
	}
	s.audit.Printf("folder_baru user=%s ip=%s admin=%d jalur=%q", sw.user, ipKlien(r), adm, jalur)
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
}
