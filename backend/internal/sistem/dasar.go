// Package sistem membaca keadaan server. Nilai yang tidak bisa dibaca dibiarkan nil
// (tampil "N/A" di dashboard), tidak pernah ditebak.
package sistem

import (
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// GiB dipakai untuk semua angka "G" di dashboard.
const GiB = 1 << 30

func keluaran(nama string, arg ...string) []byte {
	// Banyak alat (smartctl, systemctl) keluar dengan kode bukan nol padahal isinya berguna.
	out, _ := exec.Command(nama, arg...).Output()
	return out
}

func teks(jalur string) string {
	b, err := os.ReadFile(jalur)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func angka(jalur string) (uint64, bool) {
	v, err := strconv.ParseUint(teks(jalur), 10, 64)
	return v, err == nil
}

// Bulat membulatkan ke sejumlah angka di belakang koma.
func Bulat(v float64, koma int) float64 {
	p := math.Pow(10, float64(koma))
	return math.Round(v*p) / p
}

func ptr[T any](v T) *T { return &v }
