package main

import (
	"log"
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
)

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

	henti := make(chan struct{})
	var tunggu sync.WaitGroup
	jaga := func(nama string, atur *syscall.SysProcAttr) {
		defer tunggu.Done()
		for {
			c := exec.Command(diri, nama)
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
	go jaga("pengumpul", nil)
	// Groups kosong: semua grup tambahan root ikut dibuang.
	go jaga("terminal", &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: []uint32{}}})

	sinyal := make(chan os.Signal, 1)
	signal.Notify(sinyal, syscall.SIGINT, syscall.SIGTERM)
	<-sinyal
	close(henti)
	tunggu.Wait()
}
