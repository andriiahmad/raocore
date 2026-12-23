package sistem

import (
	"encoding/hex"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Alamat struct {
	IP     string `json:"ip"`
	Prefix int    `json:"prefix"`
	Utama  bool   `json:"utama"`
}

type Jaringan struct {
	Antarmuka *string  `json:"antarmuka"`
	Status    string   `json:"status"`
	Mbps      *int     `json:"mbps"`
	Duplex    *string  `json:"duplex"`
	Nirkabel  bool     `json:"nirkabel"`
	IPv4      []Alamat `json:"ipv4"`
	Gateway   *string  `json:"gateway"`
}

// ruteUtama: rute default dengan metric terkecil.
func ruteUtama() (kartu, gateway string) {
	terbaik := -1
	for _, b := range strings.Split(teks("/proc/net/route"), "\n") {
		f := strings.Fields(b)
		if len(f) < 8 || f[1] != "00000000" {
			continue
		}
		metric, _ := strconv.Atoi(f[6])
		if terbaik >= 0 && metric >= terbaik {
			continue
		}
		terbaik, kartu, gateway = metric, f[0], ""
		if g, err := hex.DecodeString(f[2]); err == nil && len(g) == 4 {
			gateway = net.IPv4(g[3], g[2], g[1], g[0]).String() // heksa little-endian
		}
	}
	return
}

func BacaJaringan() Jaringan {
	j := Jaringan{Status: "Terputus", IPv4: []Alamat{}}
	nama, gw := ruteUtama()
	if nama == "" { // tanpa rute: kartu fisik pertama yang tercolok, atau yang pertama
		ent, _ := os.ReadDir("/sys/class/net")
		for _, e := range ent {
			if _, err := os.Stat("/sys/class/net/" + e.Name() + "/device"); err != nil {
				continue
			}
			if c, _ := angka("/sys/class/net/" + e.Name() + "/carrier"); c == 1 || nama == "" {
				nama = e.Name()
			}
		}
	}
	if nama == "" {
		return j
	}
	j.Antarmuka = &nama
	if gw != "" {
		j.Gateway = &gw
	}
	dir := "/sys/class/net/" + nama
	_, err := os.Stat(dir + "/wireless")
	j.Nirkabel = err == nil
	carrier, _ := angka(dir + "/carrier")
	if teks(dir+"/operstate") != "down" && carrier == 1 {
		j.Status = "Terhubung"
		// Kecepatan yang sedang dinegosiasikan, bukan kemampuan maksimum kartu.
		if j.Nirkabel {
			m := regexp.MustCompile(`tx bitrate:\s*([\d.]+) MBit`).FindSubmatch(keluaran("iw", "dev", nama, "link"))
			if m != nil {
				v, _ := strconv.ParseFloat(string(m[1]), 64)
				j.Mbps = ptr(int(v))
			}
		} else {
			if v, ok := angka(dir + "/speed"); ok && v > 0 && v < 1e7 {
				j.Mbps = ptr(int(v))
			}
			if d := teks(dir + "/duplex"); d != "" {
				j.Duplex = &d
			}
		}
	}
	// Hanya alamat privat (RFC 1918); IP publik tidak pernah disebut IPv4 lokal.
	if k, err := net.InterfaceByName(nama); err == nil {
		alamat, _ := k.Addrs()
		for _, a := range alamat {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil || !n.IP.IsPrivate() {
				continue
			}
			prefix, _ := n.Mask.Size()
			j.IPv4 = append(j.IPv4, Alamat{IP: n.IP.String(), Prefix: prefix, Utama: len(j.IPv4) == 0 && gw != ""})
		}
	}
	return j
}

// LaluLintas menghitung laju dalam KB/s sejak pemanggilan sebelumnya.
type LaluLintas struct {
	Kartu   string
	RxTotal uint64
	TxTotal uint64
	waktu   time.Time
}

func (l *LaluLintas) Baca() (rx, tx float64) {
	nama, _ := ruteUtama()
	var r, t uint64
	for _, b := range strings.Split(teks("/proc/net/dev"), "\n") {
		n, isi, ok := strings.Cut(b, ":")
		f := strings.Fields(isi)
		if ok && strings.TrimSpace(n) == nama && len(f) > 8 {
			r, _ = strconv.ParseUint(f[0], 10, 64)
			t, _ = strconv.ParseUint(f[8], 10, 64)
		}
	}
	kini := time.Now()
	if dt := kini.Sub(l.waktu).Seconds(); !l.waktu.IsZero() && dt > 0 && dt < 300 && nama == l.Kartu {
		if r >= l.RxTotal {
			rx = Bulat(float64(r-l.RxTotal)/dt/1024, 1)
		}
		if t >= l.TxTotal {
			tx = Bulat(float64(t-l.TxTotal)/dt/1024, 1)
		}
	}
	l.Kartu, l.RxTotal, l.TxTotal, l.waktu = nama, r, t, kini
	return
}
