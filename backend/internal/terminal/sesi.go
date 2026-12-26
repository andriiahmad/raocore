package terminal

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"
)

type sesiTerminal struct {
	id, token, user, ip string
	sejak, terakhir     time.Time
	s                   *Server
	ssh                 *ssh.Session // dijaga s.mu
	selesai             bool         // dijaga s.mu
	ws                  *websocket.Conn
	catatan             *os.File
	sekali              sync.Once
	terkirim            chan struct{} // ditutup setelah alasan penutupan sampai ke browser
}

func (t *sesiTerminal) tutup(alasan string) {
	t.sekali.Do(func() {
		t.s.mu.Lock()
		delete(t.s.terminal, t.id)
		t.selesai = true
		shell := t.ssh
		t.s.mu.Unlock()
		if shell != nil {
			_ = shell.Signal(ssh.SIGHUP)
			_ = shell.Close()
		}
		t.s.audit.Printf("sesi_tutup id=%s user=%s ip=%s lama=%ds alasan=%s", t.id, t.user, t.ip, int(time.Since(t.sejak).Seconds()), alasan)
		// Close menunggu balasan browser, jadi jangan menahan pemanggil.
		go func() {
			if t.ws != nil {
				_ = t.ws.Close(websocket.StatusNormalClosure, alasan)
			}
			close(t.terkirim)
		}()
	})
}

// pasang menyimpan shell yang baru dibuat. false = sesinya sudah ditutup selagi disiapkan.
func (t *sesiTerminal) pasang(sesi *ssh.Session, catatan *os.File) bool {
	t.s.mu.Lock()
	defer t.s.mu.Unlock()
	if t.selesai {
		return false
	}
	t.ssh, t.catatan = sesi, catatan
	return true
}

func ukuranSah(v string, bawaan, maks int) int {
	n, err := strconv.Atoi(v)
	if err != nil {
		return bawaan
	}
	return max(2, min(maks, n))
}

func (s *Server) soket(w http.ResponseWriter, r *http.Request) {
	// Autentikasi diperiksa sebelum koneksi dinaikkan menjadi WebSocket.
	sw := s.sesi(r, true)
	if sw == nil {
		galat(w, http.StatusUnauthorized, "Belum masuk.")
		return
	}
	if !asalSah(r) {
		galat(w, http.StatusForbidden, "Permintaan ditolak.")
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true}) // asal sudah diperiksa di atas
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(65536)

	if !s.izin(sw.user) {
		_ = ws.Close(websocket.StatusPolicyViolation, "pengguna_ditolak")
		return
	}
	t := &sesiTerminal{id: acak(4), token: sw.token, user: sw.user, ip: ipKlien(r), sejak: time.Now(), terakhir: time.Now(), s: s, ws: ws, terkirim: make(chan struct{})}
	s.mu.Lock()
	penuh := len(s.terminal) >= maksTerminal
	if !penuh {
		s.terminal[t.id] = t // tempatnya dipesan dulu supaya batas tidak terlampaui
	}
	s.mu.Unlock()
	if penuh {
		_ = ws.Close(websocket.StatusTryAgainLater, "terlalu_banyak_sesi")
		return
	}
	lepas := func() {
		s.mu.Lock()
		delete(s.terminal, t.id)
		s.mu.Unlock()
	}

	sesi, err := sw.klien.NewSession()
	if err != nil {
		lepas()
		_ = ws.Close(websocket.StatusInternalError, "gagal_membuka")
		return
	}
	kolom := ukuranSah(r.URL.Query().Get("kolom"), 80, 500)
	baris := ukuranSah(r.URL.Query().Get("baris"), 24, 300)
	masuk, e1 := sesi.StdinPipe()
	keluar, e2 := sesi.StdoutPipe()
	e3 := sesi.RequestPty("xterm-256color", baris, kolom, ssh.TerminalModes{ssh.ECHO: 1})
	var e4 error
	if e1 == nil && e2 == nil && e3 == nil {
		e4 = sesi.Shell()
	}
	nama := fmt.Sprintf("%s-%s-%s.log", time.Now().Format("20060102-150405"), t.id, t.user)
	catatan, e5 := os.OpenFile(filepath.Join(s.LogDir, "sesi", nama), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	for _, e := range []error{e1, e2, e3, e4, e5} {
		if e != nil {
			lepas()
			_ = sesi.Close()
			if catatan != nil {
				_ = catatan.Close()
			}
			_ = ws.Close(websocket.StatusInternalError, "gagal_membuka")
			return
		}
	}
	if !t.pasang(sesi, catatan) { // diputus atau logout selagi disiapkan
		_ = sesi.Close()
		_ = catatan.Close()
		<-t.terkirim
		return
	}
	// Jalan sebelum CloseNow: tunggu dulu alasan penutupannya terkirim.
	defer func() {
		t.tutup("browser_putus")
		<-t.terkirim
	}()
	s.audit.Printf("sesi_buka id=%s user=%s ip=%s", t.id, t.user, t.ip)

	ctx, batal := context.WithCancel(context.Background())
	defer batal()

	go func() { // shell -> browser
		defer catatan.Close()
		buf := make([]byte, 16<<10)
		tertulis := 0
		for {
			n, err := keluar.Read(buf)
			if n > 0 {
				// Yang dicatat hanya keluaran; sandi yang diketik (mis. untuk sudo) tidak digemakan.
				if tertulis < maksCatatan {
					_, _ = catatan.Write(buf[:min(n, maksCatatan-tertulis)])
					tertulis += n
				}
				// Write menunggu sampai terkirim, jadi keluaran deras tidak menumpuk di memori.
				if ws.Write(ctx, websocket.MessageBinary, buf[:n]) != nil {
					t.tutup("browser_putus")
					return
				}
			}
			if err != nil {
				t.tutup("selesai")
				return
			}
		}
	}()
	go func() { // tanda hidup
		tik := time.NewTicker(30 * time.Second)
		defer tik.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tik.C:
				c, selesai := context.WithTimeout(ctx, 20*time.Second)
				err := ws.Ping(c)
				selesai()
				if err != nil {
					t.tutup("browser_putus")
					return
				}
			}
		}
	}()

	for { // browser -> shell
		_, isi, err := ws.Read(ctx)
		if err != nil {
			t.tutup("browser_putus")
			return
		}
		if s.periksa(t.token, true) == nil {
			t.tutup("sesi_berakhir")
			return
		}
		var d struct {
			T     string `json:"t"`
			D     string `json:"d"`
			Kolom int    `json:"kolom"`
			Baris int    `json:"baris"`
		}
		if json.Unmarshal(isi, &d) != nil {
			t.tutup("pesan_tidak_sah")
			return
		}
		switch d.T {
		case "k":
			s.mu.Lock()
			t.terakhir = time.Now()
			s.mu.Unlock()
			if _, err := io.WriteString(masuk, d.D); err != nil {
				t.tutup("selesai")
				return
			}
		case "u":
			_ = sesi.WindowChange(max(2, min(300, d.Baris)), max(2, min(500, d.Kolom)))
		}
	}
}

// saya: hanya sesi milik akun sendiri yang terlihat.
func (s *Server) saya(w http.ResponseWriter, r *http.Request) {
	sw := s.sesi(r, false) // pertanyaan berkala tidak memperpanjang sesi
	if sw == nil {
		galat(w, http.StatusUnauthorized, "Belum masuk.")
		return
	}
	type baris struct {
		ID    string `json:"id"`
		User  string `json:"user"`
		IP    string `json:"ip"`
		Sejak int64  `json:"sejak"`
		Milik bool   `json:"milik"`
	}
	s.mu.Lock()
	var milik []*sesiTerminal
	for _, x := range s.terminal {
		if x.user == sw.user {
			milik = append(milik, x)
		}
	}
	sort.Slice(milik, func(i, j int) bool { return milik[i].sejak.Before(milik[j].sejak) }) // urut waktu dibuka
	daftar := []baris{}
	for _, x := range milik {
		daftar = append(daftar, baris{x.id, x.user, x.ip, x.sejak.Unix(), x.token == sw.token})
	}
	penuh := len(s.terminal) >= maksTerminal
	s.mu.Unlock()
	jawab(w, http.StatusOK, map[string]any{"user": sw.user, "maks": maksTerminal, "penuh": penuh, "sesi": daftar})
}

func (s *Server) putus(w http.ResponseWriter, r *http.Request) {
	d, ok := data(w, r)
	if !ok {
		return
	}
	sw := s.sesi(r, true)
	if sw == nil {
		galat(w, http.StatusUnauthorized, "Belum masuk.")
		return
	}
	id, _ := d["id"].(string)
	s.mu.Lock()
	t := s.terminal[id]
	s.mu.Unlock()
	if t != nil && t.user == sw.user {
		s.audit.Printf("sesi_diputus id=%s oleh=%s ip=%s", t.id, sw.user, ipKlien(r))
		t.tutup("diputus")
	}
	jawab(w, http.StatusOK, map[string]bool{"ok": true})
}
