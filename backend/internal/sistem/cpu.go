package sistem

import (
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const rapl = "/sys/class/powercap/intel-rapl:0"

type Prosesor struct {
	Model       *string  `json:"model"`
	IntiFisik   *int     `json:"intiFisik"`
	Thread      int      `json:"thread"`
	Mhz         *int     `json:"mhz"`
	PerThread   []int    `json:"perThread"`
	MhzMin      *int     `json:"mhzMin"`
	MhzMaks     *int     `json:"mhzMaks"`
	Watt        *float64 `json:"watt"`
	JenisWatt   *string  `json:"jenisWatt"`
	JendelaWatt *int     `json:"jendelaWatt"`
}

// PembacaCPU menyimpan cuplikan sebelumnya; tiap jadwal memakai pembacanya sendiri.
type PembacaCPU struct {
	tetap       Prosesor
	estimasi    bool
	inti        []string
	total, diam uint64
	uj          uint64
	waktu       time.Time
}

func NewPembacaCPU() *PembacaCPU {
	p := &PembacaCPU{}
	info := teks("/proc/cpuinfo")
	cari := func(pola string) string {
		if m := regexp.MustCompile(pola).FindStringSubmatch(info); m != nil {
			return m[1]
		}
		return ""
	}
	if m := cari(`(?m)^model name\s*:\s*(.+)$`); m != "" {
		p.tetap.Model = ptr(strings.Join(strings.Fields(m), " "))
	}
	// RAPL di Sandy/Ivy Bridge dan AMD adalah hitungan model internal, bukan pengukuran.
	nomor, _ := strconv.Atoi(cari(`(?m)^model\s*:\s*(\d+)`))
	p.estimasi = !strings.Contains(info, "GenuineIntel") || slices.Contains([]int{42, 45, 58, 62}, nomor)

	ent, _ := os.ReadDir("/sys/devices/system/cpu")
	nama := regexp.MustCompile(`^cpu\d+$`)
	fisik := map[string]bool{}
	for _, e := range ent {
		if !nama.MatchString(e.Name()) {
			continue
		}
		p.inti = append(p.inti, e.Name())
		t := "/sys/devices/system/cpu/" + e.Name() + "/topology/"
		if id := teks(t + "core_id"); id != "" {
			fisik[teks(t+"physical_package_id")+":"+id] = true
		}
	}
	p.tetap.Thread = len(p.inti)
	if len(fisik) > 0 {
		p.tetap.IntiFisik = ptr(len(fisik))
	}
	if f := p.frekuensi("cpuinfo_min_freq"); len(f) > 0 {
		p.tetap.MhzMin = ptr(f[0])
	}
	if f := p.frekuensi("cpuinfo_max_freq"); len(f) > 0 {
		p.tetap.MhzMaks = ptr(f[0])
	}
	p.total, p.diam = cuplik()
	p.uj, _ = angka(rapl + "/energy_uj")
	p.waktu = time.Now()
	return p
}

func (p *PembacaCPU) frekuensi(berkas string) []int {
	hasil := []int{}
	for _, c := range p.inti {
		if v, ok := angka("/sys/devices/system/cpu/" + c + "/cpufreq/" + berkas); ok {
			hasil = append(hasil, int(math.Round(float64(v)/1000)))
		}
	}
	return hasil
}

func cuplik() (total, diam uint64) {
	baris, _, _ := strings.Cut(teks("/proc/stat"), "\n")
	f := strings.Fields(baris)
	for i := 1; i < len(f) && i <= 8; i++ {
		v, _ := strconv.ParseUint(f[i], 10, 64)
		total += v
		if i == 4 || i == 5 { // idle dan iowait
			diam += v
		}
	}
	return
}

// Baca mengembalikan pemakaian CPU (persen) sejak pemanggilan sebelumnya.
func (p *PembacaCPU) Baca() (int, Prosesor) {
	total, diam := cuplik()
	pakai := 0
	if d := total - p.total; d > 0 {
		pakai = int(math.Round(100 * (1 - float64(diam-p.diam)/float64(d))))
	}
	p.total, p.diam = total, diam

	info := p.tetap
	info.PerThread = p.frekuensi("scaling_cur_freq")
	if n := len(info.PerThread); n > 0 {
		j := 0
		for _, v := range info.PerThread {
			j += v
		}
		info.Mhz = ptr(int(math.Round(float64(j) / float64(n))))
	}

	uj, ok := angka(rapl + "/energy_uj")
	kini := time.Now()
	if detik := kini.Sub(p.waktu).Seconds(); ok && p.uj > 0 && detik > 0.2 {
		d := int64(uj) - int64(p.uj)
		if d < 0 { // penghitung berputar balik
			maks, _ := angka(rapl + "/max_energy_range_uj")
			d += int64(maks)
		}
		if d >= 0 {
			jenis := "terukur"
			if p.estimasi {
				jenis = "estimasi"
			}
			info.Watt = ptr(Bulat(float64(d)/1e6/detik, 1))
			info.JenisWatt = &jenis
			info.JendelaWatt = ptr(int(math.Round(detik)))
		}
	}
	p.uj, p.waktu = uj, kini
	return pakai, info
}
