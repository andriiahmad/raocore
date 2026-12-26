package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"syscall"
	"time"

	"rao-core/internal/terminal"
)

// jalankanTerminal (user tanpa hak): Terminal dan File. Hanya di 127.0.0.1; Caddy yang memasang HTTPS.
func jalankanTerminal(arg []string) {
	flag := flag.NewFlagSet("raocore terminal", flag.ExitOnError)
	alamat := flag.String("dengar", "127.0.0.1:8767", "alamat HTTP (untuk uji)")
	fd := flag.Int("fd", 0, "soket yang sudah dibuka induk")
	conf := flag.String("conf", "/etc/shirao-terminal", "folder konfigurasi")
	catatan := flag.String("log", "/var/log/shirao-terminal", "folder catatan")
	sshd := flag.String("ssh", "127.0.0.1:22", "alamat sshd lokal")
	admin := flag.Duration("admin", 10*time.Minute, "lama mode admin")
	_ = flag.Parse(arg)
	syscall.Umask(0o077)
	s, err := terminal.Baru(*conf, *catatan, *sshd)
	if err != nil {
		log.Fatal(err)
	}
	s.LamaAdmin = *admin
	// Tanpa batas baca/tulis: unggahan besar dan video berjalan lama.
	h := &http.Server{Addr: *alamat, Handler: s.Rute(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	if *fd == 0 {
		log.Fatal(h.ListenAndServe())
	}
	soket, err := net.FileListener(os.NewFile(uintptr(*fd), "soket"))
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(h.Serve(soket))
}
