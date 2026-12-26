package terminal

// Uji untuk temuan keamanan. Operasi file memakai sftp-server asli lewat pipa,
// tanpa SSH, jadi bisa jalan di mesin mana pun yang punya openssh-sftp-server.

import (
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/pkg/sftp"
)

const sftpServer = "/usr/lib/openssh/sftp-server"

func klien(t *testing.T) *sftp.Client {
	t.Helper()
	if _, err := os.Stat(sftpServer); err != nil {
		t.Skip("openssh-sftp-server tidak ada")
	}
	c := exec.Command("/bin/sh", "-c", "umask 022; exec "+sftpServer)
	masuk, _ := c.StdinPipe()
	keluar, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	k, err := sftp.NewClientPipe(keluar, masuk, opsiSFTP()...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { k.Close(); _ = c.Wait() })
	return k
}

func tulisFile(t *testing.T, jalur, isi string, mode fs.FileMode) {
	t.Helper()
	if err := os.WriteFile(jalur, []byte(isi), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(jalur, mode); err != nil {
		t.Fatal(err)
	}
}

func isiFolder(t *testing.T, dir string) string {
	t.Helper()
	e, _ := os.ReadDir(dir)
	var n []string
	for _, x := range e {
		n = append(n, x.Name())
	}
	return strings.Join(n, " ")
}

// pengintip memanggil periksa setelah sebagian data sudah sampai di server.
type pengintip struct {
	ke      int
	periksa func()
}

func (p *pengintip) Read(b []byte) (int, error) {
	p.ke++
	switch p.ke {
	case 1:
		return copy(b, "rahasia"), nil
	case 2:
		time.Sleep(100 * time.Millisecond)
		p.periksa()
		return copy(b, "-baru"), nil
	}
	return 0, io.EOF
}

// Temuan 1: selagi diunggah, user lain tidak boleh bisa membaca isinya.
func TestUnggahanSementaraTidakTerbacaUserLain(t *testing.T) {
	c, dir := klien(t), t.TempDir()
	tulisFile(t, filepath.Join(dir, "rahasia"), "lama", 0o600)
	diperiksa := false
	_, _, err := simpanBerkas(c, filepath.Join(dir, "rahasia"), &pengintip{periksa: func() {
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, _ error) error {
			if !strings.HasPrefix(d.Name(), ".unggah-") {
				return nil
			}
			i, _ := d.Info()
			diperiksa = true
			if i.Mode().Perm()&0o055 != 0 {
				t.Errorf("sementara terbuka untuk user lain: %s %v", d.Name(), i.Mode())
			}
			if d.IsDir() {
				return fs.SkipDir // folder tertutup: isinya tidak terjangkau
			}
			return nil
		})
	}}, -1, true, false)
	if err != nil || !diperiksa {
		t.Fatalf("err=%v diperiksa=%v", err, diperiksa)
	}
	if i, _ := os.Stat(filepath.Join(dir, "rahasia")); i.Mode().Perm() != 0o600 {
		t.Errorf("izin berubah jadi %v", i.Mode())
	}
}

// Temuan 1: setuid dan pemilik bertahan saat ditimpa di mode admin.
func TestTimpaMempertahankanSetuidDanPemilik(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("butuh root untuk chown")
	}
	c, dir := klien(t), folderRoot(t)
	f := filepath.Join(dir, "alat")
	tulisFile(t, f, "lama", 0o755)
	if err := os.Chown(f, 65534, 65534); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f, fs.ModeSetuid|0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := simpanBerkas(c, f, strings.NewReader("baru"), 4, true, true); err != nil {
		t.Fatal(err)
	}
	i, _ := os.Stat(f)
	if i.Mode()&fs.ModeSetuid == 0 || i.Sys().(*syscall.Stat_t).Uid != 65534 {
		t.Errorf("mode=%v uid=%d", i.Mode(), i.Sys().(*syscall.Stat_t).Uid)
	}
}

// Temuan 2: menimpa tautan tidak boleh mengubah file yang ditunjuk.
func TestTimpaTautanDitolak(t *testing.T) {
	c, dir := klien(t), folderRoot(t)
	sasaran := filepath.Join(dir, "sasaran")
	tulisFile(t, sasaran, "asli", 0o600)
	if err := os.Symlink(sasaran, filepath.Join(dir, "catatan.txt")); err != nil {
		t.Fatal(err)
	}
	for _, admin := range []bool{false, true} {
		_, _, err := simpanBerkas(c, filepath.Join(dir, "catatan.txt"), strings.NewReader("jahat"), 5, true, admin)
		if err == nil {
			t.Errorf("admin=%v: tautan diterima", admin)
		}
		if b, _ := os.ReadFile(sasaran); string(b) != "asli" {
			t.Fatalf("admin=%v: file tujuan berubah: %q", admin, b)
		}
	}
	if n := isiFolder(t, dir); n != "catatan.txt sasaran" {
		t.Errorf("ada sisa: %s", n)
	}
}

// folderRoot: folder yang seluruh jalurnya dikuasai root (/tmp bisa ditulisi siapa saja).
func folderRoot(t *testing.T) string {
	t.Helper()
	if os.Getuid() != 0 {
		t.Skip("butuh root")
	}
	d, err := os.MkdirTemp("/root", "uji-raocore-")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(d) })
	return d
}

// Temuan 1 dan 2 (lanjutan): root tidak boleh menulis ke folder yang dikuasai user lain,
// karena pemiliknya bisa menukar isi folder itu selagi unggahan berjalan.
func TestAdminHanyaMenulisKeFolderMilikRoot(t *testing.T) {
	c, dasar := klien(t), folderRoot(t)
	buat := func(nama string, uid int, mode fs.FileMode) string {
		p := filepath.Join(dasar, nama)
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chown(p, uid, uid); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	milikUser := buat("bob", 65534, 0o755)
	terbuka := buat("bersama", 0, 0o777)
	dalam := filepath.Join(milikUser, "dalam") // milik root, tapi induknya milik user
	if err := os.Mkdir(dalam, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(milikUser, filepath.Join(dasar, "pintas")); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{milikUser, terbuka, dalam, filepath.Join(dasar, "pintas"), t.TempDir()} {
		if _, _, err := simpanBerkas(c, filepath.Join(d, "x"), strings.NewReader("x"), 1, false, true); err == nil {
			t.Errorf("admin boleh menulis ke %s", d)
		}
		if _, err := os.Lstat(filepath.Join(d, "x")); err == nil {
			t.Errorf("file terlanjur dibuat di %s", d)
		}
	}
	aman := buat("sistem", 0, 0o755)
	if _, _, err := simpanBerkas(c, filepath.Join(aman, "x"), strings.NewReader("x"), 1, false, true); err != nil {
		t.Errorf("folder milik root mestinya boleh: %v", err)
	}
	// mode biasa (bukan admin) tidak dibatasi: izinnya sudah dijaga sshd
	if _, _, err := simpanBerkas(c, filepath.Join(terbuka, "y"), strings.NewReader("y"), 1, false, false); err != nil {
		t.Errorf("mode biasa ikut ditolak: %v", err)
	}
}

type putus struct{}

func (putus) Read([]byte) (int, error) { return 0, errors.New("koneksi putus") }

func TestUnggahBiasaDanGagalTanpaSisa(t *testing.T) {
	c, dir := klien(t), t.TempDir()
	f := filepath.Join(dir, "a.txt")
	if _, n, err := simpanBerkas(c, f, strings.NewReader("halo"), 4, false, false); err != nil || n != 4 {
		t.Fatal(n, err)
	}
	if i, _ := os.Stat(f); i.Mode().Perm() != 0o644 {
		t.Errorf("file baru %v, mestinya 0644", i.Mode())
	}
	if _, _, err := simpanBerkas(c, f, strings.NewReader("x"), 1, false, false); !errors.Is(err, errSudahAda) {
		t.Errorf("tanpa timpa harus ditolak: %v", err)
	}
	for _, timpa := range []bool{false, true} {
		g := f
		if !timpa {
			g = filepath.Join(dir, "b.txt")
		}
		if _, _, err := simpanBerkas(c, g, putus{}, -1, timpa, false); err == nil {
			t.Error("kiriman putus harus gagal")
		}
	}
	if b, _ := os.ReadFile(f); string(b) != "halo" || isiFolder(t, dir) != "a.txt" {
		t.Errorf("isi=%q folder=%s", b, isiFolder(t, dir))
	}
}

func serverUji() *Server {
	return &Server{web: map[string]*sesiWeb{}, terminal: map[string]*sesiTerminal{}, gagal: map[string][]time.Time{},
		audit: log.New(io.Discard, "", 0), LamaAdmin: time.Hour}
}

// Temuan 3: login akun lain yang sah tidak boleh menghapus hitungan salah sandi.
func TestLoginSahTidakMeresetBatas(t *testing.T) {
	s := serverUji()
	for i := 0; i < maksGagal-1; i++ {
		if _, boleh := s.ambilJatah("10.0.0.9"); !boleh {
			t.Fatal("terlalu cepat diblokir")
		}
	}
	for i := 0; i < 3; i++ { // login sah berkali-kali
		kembalikan, boleh := s.ambilJatah("10.0.0.9")
		if !boleh {
			t.Fatal("login sah ikut diblokir sebelum batas")
		}
		kembalikan()
	}
	if _, boleh := s.ambilJatah("10.0.0.9"); !boleh {
		t.Fatal("percobaan kelima harus masih boleh")
	}
	if _, boleh := s.ambilJatah("10.0.0.9"); boleh {
		t.Fatal("percobaan keenam lolos: hitungan direset oleh login sah")
	}
}

// Temuan 4: menyalakan berbarengan tidak boleh meninggalkan saluran root yang hidup.
func TestMenyalakanAdminBerbarenganTidakBocor(t *testing.T) {
	for ulang := 0; ulang < 200; ulang++ {
		s := serverUji()
		w := &sesiWeb{token: "t"}
		s.web["t"] = w
		saluran := make([]*saluranAdmin, 8)
		var g sync.WaitGroup
		for i := range saluran {
			saluran[i] = &saluranAdmin{}
			g.Add(1)
			go func(a *saluranAdmin) { defer g.Done(); s.pasangAdmin(w, a) }(saluran[i])
		}
		g.Wait()
		s.matikanAdmin(w, "uji")
		for i, a := range saluran {
			if !a.ditutup.Load() {
				t.Fatalf("saluran root %d masih hidup setelah admin dimatikan (ulangan %d)", i, ulang)
			}
		}
	}
}

// Temuan 4: admin tidak boleh bisa dipasang pada sesi login yang sudah berakhir.
func TestAdminTidakDipasangPadaSesiYangSudahBerakhir(t *testing.T) {
	s := serverUji()
	a := &saluranAdmin{}
	s.pasangAdmin(&sesiWeb{token: "hilang"}, a)
	if !a.ditutup.Load() {
		t.Fatal("saluran root dibiarkan hidup tanpa sesi login")
	}
}

// Temuan 5: sesi terminal yang ditutup selagi disiapkan tidak boleh hidup lagi.
func TestTerminalDitutupSelagiDisiapkan(t *testing.T) {
	s := serverUji()
	baru := func() *sesiTerminal { return &sesiTerminal{id: "x", s: s, terkirim: make(chan struct{})} }
	x := baru()
	x.tutup("logout")
	if x.pasang(nil, nil) {
		t.Fatal("shell dipasang pada sesi yang sudah ditutup")
	}
	for i := 0; i < 200; i++ { // bersamaan, untuk -race
		y := baru()
		var g sync.WaitGroup
		g.Add(2)
		go func() { defer g.Done(); y.tutup("logout") }()
		go func() { defer g.Done(); y.pasang(nil, nil) }()
		g.Wait()
	}
}
