// Package terminal melayani Terminal dan File di dashboard.
//
// Layanan ini jalan sebagai user tanpa hak. Login memakai akun Linux: sshd di 127.0.0.1
// yang memeriksa kata sandinya, dan semua shell serta operasi file berjalan sebagai akun itu.
// Kata sandi tidak disimpan. Tidak ada isian dari web yang masuk ke perintah shell.
package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

const (
	diamWeb      = 15 * time.Minute // sesi login: batas diam
	maksWeb      = 8 * time.Hour    // sesi login: batas total
	diamTerminal = 30 * time.Minute // terminal tanpa ketikan ditutup
	maksTerminal = 4
	maksGagal    = 5 // salah sandi per alamat per jeda
	jedaGagal    = 5 * time.Minute
	maksCatatan  = 5 << 20 // per sesi terminal
	simpanCatat  = 30 * 24 * time.Hour
	maksUnggah   = 4 << 30
	maksTeks     = 200 << 10
	maksDaftar   = 3000
	namaKue      = "sesi_term"
)

// Server menyimpan seluruh keadaan di memori; restart berarti semua harus masuk lagi.
type Server struct {
	Conf, LogDir, AlamatSSH string
	LamaAdmin               time.Duration

	mu       sync.Mutex
	web      map[string]*sesiWeb
	terminal map[string]*sesiTerminal
	gagal    map[string][]time.Time
	audit    *log.Logger
	kunciH   ssh.HostKeyCallback
}

type sesiWeb struct {
	token, user, ip string
	dibuat, dipakai time.Time
	klien           *ssh.Client
	biasa           *sftp.Client
	admin           *saluranAdmin
}

type saluranAdmin struct {
	sftp    *sftp.Client
	sesi    *ssh.Session
	sampai  time.Time
	timer   *time.Timer
	ditutup atomic.Bool
}

// penulisAudit menambahkan cap waktu seperti catatan sebelumnya.
type penulisAudit struct{ f *os.File }

func (p penulisAudit) Write(b []byte) (int, error) {
	_, err := p.f.WriteString(time.Now().Format("2006-01-02 15:04:05,000 ") + string(b))
	return len(b), err
}

// Baru menyiapkan folder catatan dan kunci host.
func Baru(conf, logDir, alamatSSH string) (*Server, error) {
	if err := os.MkdirAll(filepath.Join(logDir, "sesi"), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(logDir, "audit.log"), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	kunci, err := knownhosts.New(filepath.Join(conf, "known_hosts"))
	if err != nil {
		return nil, err
	}
	s := &Server{Conf: conf, LogDir: logDir, AlamatSSH: alamatSSH, LamaAdmin: 10 * time.Minute, kunciH: kunci,
		web: map[string]*sesiWeb{}, terminal: map[string]*sesiTerminal{}, gagal: map[string][]time.Time{},
		audit: log.New(penulisAudit{f}, "", 0)}
	go s.bersihBersih()
	return s, nil
}

// Rute mengembalikan semua alamat /term/.
func (s *Server) Rute() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /term/api/masuk", s.masuk)
	m.HandleFunc("POST /term/api/keluar", s.keluar)
	m.HandleFunc("GET /term/api/saya", s.saya)
	m.HandleFunc("POST /term/api/tutup", s.putus)
	m.HandleFunc("GET /term/ws", s.soket)
	m.HandleFunc("GET /term/api/berkas", s.daftar)
	m.HandleFunc("GET /term/api/unduh", s.unduh)
	m.HandleFunc("GET /term/api/lihat", s.lihat)
	m.HandleFunc("POST /term/api/unggah", s.unggah)
	m.HandleFunc("POST /term/api/folder", s.folderBaru)
	m.HandleFunc("POST /term/api/admin", s.admin)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		m.ServeHTTP(w, r)
	})
}

func acak(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // tanpa angka acak tidak boleh membuat token
	}
	return hex.EncodeToString(b)
}

func jawab(w http.ResponseWriter, kode int, isi any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kode)
	_ = json.NewEncoder(w).Encode(isi)
}

func galat(w http.ResponseWriter, kode int, pesan string) {
	jawab(w, kode, map[string]string{"galat": pesan})
}

// ipKlien: hanya Caddy yang bisa menyambung, jadi X-Forwarded-For berasal darinya.
func ipKlien(r *http.Request) string {
	if x := r.Header.Get("X-Forwarded-For"); x != "" {
		bagian := strings.Split(x, ",")
		return strings.TrimSpace(bagian[len(bagian)-1])
	}
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

// asalSah menolak permintaan lintas situs (CSRF dan pembajakan WebSocket).
func asalSah(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && u.Scheme == "https" && u.Host == r.Host
}

// data membaca badan JSON kecil dari halaman kita sendiri.
func data(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	if !asalSah(r) || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		galat(w, http.StatusForbidden, "Permintaan ditolak.")
		return nil, false
	}
	d := map[string]any{}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&d); err != nil {
		galat(w, http.StatusBadRequest, "Isian tidak sah.")
		return nil, false
	}
	return d, true
}

var polaAkun = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// izin: akun yang boleh masuk. root (uid 0) selalu ditolak.
func (s *Server) izin(nama string) bool {
	b, err := os.ReadFile(filepath.Join(s.Conf, "pengguna"))
	if err != nil {
		return false
	}
	for _, baris := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(baris) == nama && polaAkun.MatchString(nama) {
			u, err := user.Lookup(nama)
			return err == nil && u.Uid != "0"
		}
	}
	return false
}

// ambilJatah mencatat percobaan SEBELUM diperiksa, supaya yang serentak ikut terbatas.
// Kalau ternyata sah, kembalikan() hanya menghapus catatan percobaan itu sendiri:
// login akun lain tidak boleh mereset hitungan salah sandi.
// Alamat asal bisa dipercaya karena yang bisa menyambung cuma Caddy (soket unix).
func (s *Server) ambilJatah(ip string) (kembalikan func(), boleh bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for a, daftar := range s.gagal {
		baru := daftar[:0]
		for _, t := range daftar {
			if time.Since(t) < jedaGagal {
				baru = append(baru, t)
			}
		}
		if len(baru) == 0 {
			delete(s.gagal, a)
			continue
		}
		s.gagal[a] = baru
	}
	if len(s.gagal[ip]) >= maksGagal {
		return nil, false
	}
	tiket := time.Now()
	s.gagal[ip] = append(s.gagal[ip], tiket)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, t := range s.gagal[ip] {
			if t == tiket {
				s.gagal[ip] = append(s.gagal[ip][:i], s.gagal[ip][i+1:]...)
				return
			}
		}
	}, true
}

// sesi mengembalikan sesi login yang masih berlaku, atau nil.
func (s *Server) sesi(r *http.Request, sentuh bool) *sesiWeb {
	k, err := r.Cookie(namaKue)
	if err != nil {
		return nil
	}
	return s.periksa(k.Value, sentuh)
}

func (s *Server) periksa(token string, sentuh bool) *sesiWeb {
	s.mu.Lock()
	w := s.web[token]
	habis := w != nil && (time.Since(w.dipakai) > diamWeb || time.Since(w.dibuat) > maksWeb)
	if w != nil && !habis && sentuh {
		w.dipakai = time.Now()
	}
	s.mu.Unlock()
	if habis {
		s.akhiri(token, "kedaluwarsa")
		return nil
	}
	return w
}

func (s *Server) sentuh(w *sesiWeb) {
	s.mu.Lock()
	w.dipakai = time.Now()
	s.mu.Unlock()
}

func (s *Server) akhiri(token, alasan string) {
	s.mu.Lock()
	w := s.web[token]
	delete(s.web, token)
	var tutup []*sesiTerminal
	for _, t := range s.terminal {
		if t.token == token {
			tutup = append(tutup, t)
		}
	}
	s.mu.Unlock()
	if w == nil {
		return
	}
	for _, t := range tutup {
		t.tutup(alasan)
	}
	s.matikanAdmin(w, alasan)
	_ = w.klien.Close()
	s.audit.Printf("keluar user=%s ip=%s alasan=%s", w.user, w.ip, alasan)
}

func (s *Server) masuk(w http.ResponseWriter, r *http.Request) {
	d, ok := data(w, r)
	if !ok {
		return
	}
	ip := ipKlien(r)
	nama, _ := d["user"].(string)
	sandi, _ := d["sandi"].(string)
	kembalikan, boleh := s.ambilJatah(ip)
	if !boleh {
		s.audit.Printf("masuk_diblokir ip=%s", ip)
		galat(w, http.StatusTooManyRequests, "Terlalu banyak percobaan. Coba lagi 5 menit lagi.")
		return
	}
	var klien *ssh.Client
	if s.izin(nama) && sandi != "" && len(sandi) <= 200 {
		klien, _ = ssh.Dial("tcp", s.AlamatSSH, &ssh.ClientConfig{
			User: nama,
			Auth: []ssh.AuthMethod{ssh.Password(sandi), ssh.KeyboardInteractive(
				func(_, _ string, tanya []string, _ []bool) ([]string, error) {
					j := make([]string, len(tanya))
					for i := range j {
						j[i] = sandi
					}
					return j, nil
				})},
			HostKeyCallback:   s.kunciH,
			HostKeyAlgorithms: []string{ssh.KeyAlgoED25519},
			Timeout:           10 * time.Second,
		})
	}
	var biasa *sftp.Client
	if klien != nil {
		var err error
		if biasa, err = sftp.NewClient(klien, opsiSFTP()...); err != nil {
			_ = klien.Close()
			klien = nil
		}
	}
	if klien == nil {
		if len(nama) > 32 {
			nama = nama[:32]
		}
		s.audit.Printf("masuk_gagal user=%q ip=%s", nama, ip)
		time.Sleep(time.Second)
		galat(w, http.StatusUnauthorized, "Akun atau kata sandi salah.")
		return
	}
	kembalikan()
	if k, err := r.Cookie(namaKue); err == nil {
		s.akhiri(k.Value, "login_ulang")
	}
	sw := &sesiWeb{token: acak(32), user: nama, ip: ip, dibuat: time.Now(), dipakai: time.Now(), klien: klien, biasa: biasa}
	s.mu.Lock()
	s.web[sw.token] = sw
	s.mu.Unlock()
	go s.jaga(sw)
	http.SetCookie(w, &http.Cookie{Name: namaKue, Value: sw.token, Path: "/term", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	s.audit.Printf("masuk_ok user=%s ip=%s", nama, ip)
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
}

// jaga mengirim tanda hidup; kalau koneksi SSH putus, sesi login ikut berakhir.
func (s *Server) jaga(w *sesiWeb) {
	putus := make(chan struct{})
	go func() { _ = w.klien.Wait(); close(putus) }()
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-putus:
			s.akhiri(w.token, "koneksi_induk_hilang")
			return
		case <-t.C:
			if _, _, err := w.klien.SendRequest("keepalive@openssh.com", true, nil); err != nil {
				_ = w.klien.Close()
			}
		}
	}
}

func (s *Server) keluar(w http.ResponseWriter, r *http.Request) {
	if _, ok := data(w, r); !ok {
		return
	}
	if k, err := r.Cookie(namaKue); err == nil {
		s.akhiri(k.Value, "logout")
	}
	http.SetCookie(w, &http.Cookie{Name: namaKue, Value: "", Path: "/term", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) bersihBersih() {
	for range time.Tick(30 * time.Second) {
		s.mu.Lock()
		var token []string
		for k := range s.web {
			token = append(token, k)
		}
		var diam []*sesiTerminal
		for _, t := range s.terminal {
			if time.Since(t.terakhir) > diamTerminal {
				diam = append(diam, t)
			}
		}
		s.mu.Unlock()
		for _, k := range token {
			s.periksa(k, false)
		}
		for _, t := range diam {
			t.tutup("diam_terlalu_lama")
		}
		ent, _ := os.ReadDir(filepath.Join(s.LogDir, "sesi"))
		for _, e := range ent {
			if i, err := e.Info(); err == nil && time.Since(i.ModTime()) > simpanCatat {
				_ = os.Remove(filepath.Join(s.LogDir, "sesi", e.Name()))
			}
		}
	}
}
