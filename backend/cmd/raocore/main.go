// raocore: satu program untuk backend Rao Core.
//
// Dijalankan sebagai dua proses supaya haknya terpisah: pengumpul butuh root (SMART, daya CPU),
// sedangkan terminal sengaja tidak punya hak apa pun.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "pengumpul":
			jalankanPengumpul(os.Args[2:])
			return
		case "terminal":
			jalankanTerminal(os.Args[2:])
			return
		}
	}
	fmt.Fprintln(os.Stderr, "pakai: raocore pengumpul|terminal [opsi]   (atau: systemctl status 'raocore*')")
	os.Exit(2)
}
