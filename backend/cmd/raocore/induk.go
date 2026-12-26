package main

import (
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const (
	akunTerminal = "shirao-term"
	folderLog    = "/var/log/shirao-terminal"
	soketTerm    = "/run/shirao/term.sock" // hanya root dan grup caddy
	grupWeb      = "caddy"
)

// bukaSoket membuat soket unix yang cuma bisa disambungi Caddy. Proses lain di server ini
// tidak bisa menjangkau terminal, apalagi memalsukan alamat asal.
func bukaSoket() (*os.File, error) {
	g, err := user.LookupGroup(grupWeb)
	if err != nil {
		return nil, err
	}
	gid, _ := strconv.Atoi(g.Gid)
	_ = os.Remove(soketTerm)
	lama := syscall.Umask(0o177) // tidak boleh sempat terbuka sebelum chown
	l, err := net.Listen("unix", soketTerm)
	syscall.Umask(lama)
	if err != nil {
		return nil, err
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	if err := os.Chown(soketTerm, 0, gid); err != nil {
		return nil, err
	}
	if err := os.Chmod(soketTerm, 0o660); err != nil {
		return nil, err
	}
	f, err := l.(*net.UnixListener).File()
	_ = l.Close()
	return f, err
}

// jalankanInduk menjaga kedua proses anak; yang berhenti sendiri dinyalakan lagi.
func jalankanInduk() {
	u, err := user.Lookup(akunTerminal)
	if err != nil {
		log.Fatalf("user %s belum ada: %v", akunTerminal, err)
	}
	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)
	if uid == 0 {
		log.Fatal("terminal tidak boleh jalan sebagai root")
	}
	if err := os.MkdirAll(folderLog, 0o750); err != nil {
		log.Fatal(err)
	}
	if err := os.Chown(folderLog, uid, gid); err != nil {
		log.Fatal(err)
	}
	diri, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	diri = filepath.Clean(diri)

	soket, err := bukaSoket()
	if err != nil {
		log.Fatal(err)
	}

	henti := make(chan struct{})
	var tunggu sync.WaitGroup
	jaga := func(nama string, atur *syscall.SysProcAttr, berkas []*os.File, arg ...string) {
		defer tunggu.Done()
		for {
			c := exec.Command(diri, append([]string{nama}, arg...)...)
			c.ExtraFiles = berkas // berkas pertama menjadi fd 3 di anak
			c.Stdout, c.Stderr, c.SysProcAttr = os.Stdout, os.Stderr, atur
			c.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C.UTF-8"}
			if err := c.Start(); err != nil {
				log.Printf("%s gagal dijalankan: %v", nama, err)
			} else {
				selesai := make(chan error, 1)
				go func() { selesai <- c.Wait() }()
				select {
				case err := <-selesai:
					log.Printf("%s berhenti: %v; dinyalakan lagi", nama, err)
				case <-henti:
					_ = c.Process.Signal(syscall.SIGTERM)
					<-selesai
					return
				}
			}
			select {
			case <-henti:
				return
			case <-time.After(2 * time.Second):
			}
		}
	}
	tunggu.Add(2)
	go jaga("pengumpul", nil, nil)
	// Groups kosong: semua grup tambahan root ikut dibuang.
	go jaga("terminal", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: []uint32{}}}, []*os.File{soket}, "-fd", "3")

	sinyal := make(chan os.Signal, 1)
	signal.Notify(sinyal, syscall.SIGINT, syscall.SIGTERM)
	<-sinyal
	close(henti)
	tunggu.Wait()
}
