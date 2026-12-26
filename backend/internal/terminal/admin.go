package terminal

import (
	"io"
	"net/http"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const perintahSFTPRoot = "sudo -S -k -p '' /usr/lib/openssh/sftp-server"

// perintahTetap menjalankan perintah yang teksnya tetap (tanpa isian dari web).
func perintahTetap(klien *ssh.Client, perintah, masukan string) bool {
	sesi, err := klien.NewSession()
	if err != nil {
		return false
	}
	defer sesi.Close()
	pipa, err := sesi.StdinPipe()
	if err != nil || sesi.Start(perintah) != nil {
		return false
	}
	_, _ = io.WriteString(pipa, masukan)
	_ = pipa.Close()
	selesai := make(chan error, 1)
	go func() { selesai <- sesi.Wait() }()
	select {
	case err := <-selesai:
		return err == nil
	case <-time.After(20 * time.Second):
		return false
	}
}

// bukaRoot membuka satu saluran sftp-server lewat sudo. Sandinya tidak disimpan setelah ini.
func bukaRoot(klien *ssh.Client, sandi string) (*saluranAdmin, error) {
	sesi, err := klien.NewSession()
	if err != nil {
		return nil, err
	}
	masuk, e1 := sesi.StdinPipe()
	keluar, e2 := sesi.StdoutPipe()
	if e1 != nil || e2 != nil {
		_ = sesi.Close()
		return nil, io.ErrClosedPipe
	}
	if err := sesi.Start(perintahSFTPRoot); err != nil {
		_ = sesi.Close()
		return nil, err
	}
	// sudo membaca tepat satu baris, sisanya sampai ke sftp-server.
	if _, err := io.WriteString(masuk, sandi+"\n"); err != nil {
		_ = sesi.Close()
		return nil, err
	}
	c, err := sftp.NewClientPipe(keluar, masuk, opsiSFTP()...)
	if err != nil {
		_ = sesi.Close()
		return nil, err
	}
	return &saluranAdmin{sftp: c, sesi: sesi}, nil
}

// sisaAdmin: detik tersisa mode admin.
func (s *Server) sisaAdmin(w *sesiWeb) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if w.admin == nil {
		return 0
	}
	return max(0, int(time.Until(w.admin.sampai).Seconds()+0.5))
}

func (s *Server) matikanAdmin(w *sesiWeb, alasan string) { s.matikanAdminJika(w, nil, alasan) }

// matikanAdminJika: kalau `hanya` diisi, cuma saluran itu yang boleh dimatikan
// (pengatur waktu lama tidak boleh mematikan mode admin yang baru).
func (s *Server) matikanAdminJika(w *sesiWeb, hanya *saluranAdmin, alasan string) {
	s.mu.Lock()
	a := w.admin
	if a == nil || (hanya != nil && a != hanya) {
		s.mu.Unlock()
		return
	}
	w.admin = nil
	s.mu.Unlock()
	tutupSaluran(a)
	s.audit.Printf("admin_mati user=%s ip=%s alasan=%s", w.user, w.ip, alasan)
}

func tutupSaluran(a *saluranAdmin) {
	a.ditutup.Store(true)
	if a.timer != nil {
		a.timer.Stop()
	}
	if a.sesi != nil {
		_ = a.sesi.Close()
	}
	if c := a.sftp; c != nil {
		go func() { _ = c.Close() }()
	}
}

// pasangAdmin mengganti saluran root dalam satu langkah, jadi tidak ada yang tertinggal.
// false = sesi loginnya sudah berakhir; salurannya langsung ditutup.
func (s *Server) pasangAdmin(w *sesiWeb, a *saluranAdmin) bool {
	s.mu.Lock()
	if s.web[w.token] != w {
		s.mu.Unlock()
		tutupSaluran(a)
		return false
	}
	lama := w.admin
	a.sampai = time.Now().Add(s.LamaAdmin)
	a.timer = time.AfterFunc(s.LamaAdmin, func() { s.matikanAdminJika(w, a, "waktu_habis") })
	w.admin = a
	s.mu.Unlock()
	if lama != nil {
		tutupSaluran(lama)
		s.audit.Printf("admin_mati user=%s ip=%s alasan=diperbarui", w.user, w.ip)
	}
	return true
}

// admin menyalakan atau mematikan mode admin. Menyalakan wajib mengetik ulang kata sandi.
func (s *Server) admin(w http.ResponseWriter, r *http.Request) {
	d, ok := data(w, r)
	if !ok {
		return
	}
	sw := s.sesi(r, true)
	if sw == nil {
		galat(w, http.StatusUnauthorized, "Belum masuk.")
		return
	}
	if mati, _ := d["mati"].(bool); mati {
		s.matikanAdmin(sw, "dimatikan")
		jawab(w, http.StatusOK, map[string]any{"ok": true, "admin": 0})
		return
	}
	ip := ipKlien(r)
	sandi, _ := d["sandi"].(string)
	kembalikan, boleh := s.ambilJatah(ip)
	if !boleh {
		galat(w, http.StatusTooManyRequests, "Terlalu banyak percobaan. Coba lagi 5 menit lagi.")
		return
	}
	if perintahTetap(sw.klien, "sudo -n -k true", "") {
		galat(w, http.StatusForbidden, "Akun ini sudo tanpa sandi; mode admin tidak diizinkan.")
		return
	}
	var a *saluranAdmin
	sah := sandi != "" && len(sandi) <= 200
	for _, c := range sandi {
		if c == '\r' || c == '\n' || c == 0 {
			sah = false
		}
	}
	// Diperiksa dulu: kalau sandi salah, sudo akan menelan data protokol dan menggantung.
	if sah && perintahTetap(sw.klien, "sudo -S -k -p '' true", sandi+"\n") {
		a, _ = bukaRoot(sw.klien, sandi)
	}
	if a == nil {
		s.audit.Printf("admin_gagal user=%s ip=%s", sw.user, ip)
		galat(w, http.StatusForbidden, "Kata sandi salah, atau akun ini tidak punya hak sudo.") // 403: login biasa tetap berlaku
		return
	}
	kembalikan()
	if !s.pasangAdmin(sw, a) {
		galat(w, http.StatusUnauthorized, "Sesi login sudah berakhir.")
		return
	}
	s.audit.Printf("admin_nyala user=%s ip=%s", sw.user, ip)
	jawab(w, http.StatusOK, map[string]any{"ok": true, "admin": int(s.LamaAdmin.Seconds())})
}
