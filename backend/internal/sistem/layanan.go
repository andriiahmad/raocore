package sistem

import (
	"strconv"
	"strings"
)

type Proses struct {
	Nama string  `json:"nama"`
	Ram  int     `json:"ram"`
	Cpu  float64 `json:"cpu"`
}

type Layanan struct {
	Nama  string `json:"nama"`
	Aktif bool   `json:"aktif"`
}

// ProsesTeratas: pemakai RAM terbesar (hanya nama, tanpa argumen) dan jumlah seluruh proses.
func ProsesTeratas(n int) ([]Proses, int) {
	baris := strings.Split(strings.TrimSpace(string(keluaran("ps", "-eo", "rss=,pcpu=,comm=", "--sort=-rss"))), "\n")
	hasil := []Proses{}
	for _, b := range baris[:min(n, len(baris))] {
		f := strings.Fields(b)
		if len(f) < 3 {
			continue
		}
		rss, _ := strconv.Atoi(f[0])
		cpu, _ := strconv.ParseFloat(f[1], 64)
		hasil = append(hasil, Proses{Nama: strings.Join(f[2:], " "), Ram: (rss + 512) / 1024, Cpu: cpu})
	}
	return hasil, len(baris)
}

func DaftarLayanan() []Layanan {
	hasil := []Layanan{}
	for _, n := range []string{"caddy", "ssh", "smbd", "nmbd", "docker", "casaos", "casaos-gateway", "raocore-pengumpul", "raocore-terminal"} {
		if strings.TrimSpace(string(keluaran("systemctl", "show", n, "-p", "LoadState", "--value"))) != "loaded" {
			continue
		}
		hasil = append(hasil, Layanan{n, strings.TrimSpace(string(keluaran("systemctl", "is-active", n))) == "active"})
	}
	return hasil
}

func LayananGagal() int {
	s := strings.TrimSpace(string(keluaran("systemctl", "--failed", "--no-legend")))
	if s == "" {
		return 0
	}
	return len(strings.Split(s, "\n"))
}

func UpdateTertunda() int {
	return strings.Count(string(keluaran("apt", "list", "--upgradable")), "upgradable from")
}
