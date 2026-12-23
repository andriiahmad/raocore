// raocore: satu daemon untuk backend Rao Core.
//
// Proses induk (root) menjalankan dua anak dengan hak terpisah: pengumpul tetap root (SMART,
// daya CPU), sedangkan terminal turun menjadi user tanpa hak sebelum membuka port apa pun.
package main

import (
	"fmt"
	"os"
)

func main() {
	perintah := "jalan"
	if len(os.Args) > 1 {
		perintah = os.Args[1]
	}
	switch perintah {
	case "jalan":
		jalankanInduk()
	case "pengumpul":
		jalankanPengumpul(os.Args[2:])
	case "terminal":
		jalankanTerminal(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, "pakai: raocore [jalan|pengumpul|terminal]")
		os.Exit(2)
	}
}
