package sistem

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Partisi struct {
	Nama     string   `json:"nama"`
	Ukuran   uint64   `json:"ukuran"`
	Fs       *string  `json:"fs"`
	Mount    []string `json:"mount"`
	Terpakai *uint64  `json:"terpakai"`
	Tersedia *uint64  `json:"tersedia"`
}

type Smart struct {
	Status        *string `json:"smart"`
	SektorDiganti *int64  `json:"sektorDiganti"`
	Suhu          *int    `json:"suhu"`
	Jam           *int    `json:"jam"`
	SisaUmur      *int    `json:"sisaUmur"`
	HapusRata     *int64  `json:"-"` // atribut 167, untuk kartu SSD
	Lolos         bool    `json:"-"`
}

type Disk struct {
	Nama       string    `json:"nama"`
	Model      *string   `json:"model"`
	Jenis      string    `json:"jenis"`
	Antarmuka  *string   `json:"antarmuka"`
	Total      uint64    `json:"total"`
	Terpakai   *uint64   `json:"terpakai"`
	Tersedia   *uint64   `json:"tersedia"`
	BacaKBs    *float64  `json:"bacaKBs"`
	TulisKBs   *float64  `json:"tulisKBs"`
	BacaTotal  *uint64   `json:"bacaTotal"`
	TulisTotal *uint64   `json:"tulisTotal"`
	Partisi    []Partisi `json:"partisi"`
	Smart
}

// bilangan menerima angka lsblk baik ditulis sebagai angka maupun teks.
type bilangan struct{ v *uint64 }

func (b *bilangan) UnmarshalJSON(d []byte) error {
	if v, err := strconv.ParseUint(strings.Trim(string(d), `"`), 10, 64); err == nil {
		b.v = &v
	}
	return nil
}

type simpul struct {
	Name, Type, Tran, Model, Fstype string
	Rota                            bool
	Size, Fsused, Fsavail           bilangan
	Mountpoints                     []*string
	Children                        []simpul
}

type PembacaDisk struct {
	sektor     map[string][2]uint64
	waktu      time.Time
	smart      map[string]Smart
	waktuSmart time.Time
}

func NewPembacaDisk() *PembacaDisk { return &PembacaDisk{smart: map[string]Smart{}} }

func bacaSmart(nama string, usb, berputar bool) Smart {
	type laporan struct {
		SmartStatus *struct{ Passed bool } `json:"smart_status"`
		Temperature *struct{ Current *int }
		PowerOn     *struct{ Hours *int } `json:"power_on_time"`
		Ata         struct {
			Table []struct {
				ID    int
				Name  string
				Value int
				Raw   struct{ Value int64 }
			}
		} `json:"ata_smart_attributes"`
		Endurance *struct {
			CurrentPercent *int `json:"current_percent"`
		} `json:"endurance_used"`
		Nvme *struct {
			PercentageUsed *int `json:"percentage_used"`
		} `json:"nvme_smart_health_information_log"`
	}
	baca := func(tambahan ...string) (l laporan) {
		arg := append([]string{"-j", "-i", "-H", "-A", "-l", "devstat", "-n", "standby"}, tambahan...)
		_ = json.Unmarshal(keluaran("smartctl", append(arg, "/dev/"+nama)...), &l)
		return
	}
	l := baca()
	if usb && l.SmartStatus == nil {
		if s := baca("-d", "sat"); s.SmartStatus != nil {
			l = s
		}
	}

	var h Smart
	if l.SmartStatus != nil {
		h.Lolos = l.SmartStatus.Passed
		h.Status = ptr(map[bool]string{true: "Sehat", false: "Bermasalah"}[h.Lolos])
	}
	if l.Temperature != nil {
		h.Suhu = l.Temperature.Current
	}
	if l.PowerOn != nil {
		h.Jam = l.PowerOn.Hours
	}
	// Persen umur SSD hanya diisi kalau disknya sendiri melaporkannya.
	umur := regexp.MustCompile(`SSD_Life_Left|Percent_Lifetime_Remain|Remaining_Lifetime_Perc|Media_Wearout_Indicator|Wear_Leveling_Count`)
	var dariAtribut *int
	for _, a := range l.Ata.Table {
		switch {
		case a.ID == 5:
			h.SektorDiganti = ptr(a.Raw.Value)
		case a.ID == 167:
			h.HapusRata = ptr(a.Raw.Value)
		}
		if dariAtribut == nil && umur.MatchString(a.Name) && a.Value <= 100 {
			dariAtribut = ptr(a.Value)
		}
	}
	if !berputar {
		switch {
		case l.Nvme != nil && l.Nvme.PercentageUsed != nil:
			h.SisaUmur = ptr(max(0, 100-*l.Nvme.PercentageUsed))
		case l.Endurance != nil && l.Endurance.CurrentPercent != nil:
			h.SisaUmur = ptr(max(0, 100-*l.Endurance.CurrentPercent))
		default:
			h.SisaUmur = dariAtribut
		}
	}
	return h
}

// DiskSistem memilih disk tempat "/" berada (sda, nvme0n1, vda, ...), bukan menebak nama.
// Kalau tidak ketemu, disk pertama yang bukan USB.
func DiskSistem(daftar []Disk) *Disk {
	for i := range daftar {
		for _, p := range daftar[i].Partisi {
			if slices.Contains(p.Mount, "/") {
				return &daftar[i]
			}
		}
	}
	for i := range daftar {
		if daftar[i].Jenis != "USB" {
			return &daftar[i]
		}
	}
	return nil
}

// Bermasalah hanya kalau disknya sendiri melaporkan masalah. Data yang tidak ada
// (NVMe tanpa atribut 5, disk virtual tanpa SMART) bukan berarti rusak.
func (s Smart) Bermasalah() bool {
	return (s.Status != nil && !s.Lolos) || (s.SektorDiganti != nil && *s.SektorDiganti > 0)
}

func (p *PembacaDisk) Baca() []Disk {
	var pohon struct{ Blockdevices []simpul }
	_ = json.Unmarshal(keluaran("lsblk", "-J", "-b", "-o", "NAME,TYPE,TRAN,ROTA,MODEL,SIZE,FSTYPE,MOUNTPOINTS,FSUSED,FSAVAIL"), &pohon)

	kini := time.Now()
	dt := kini.Sub(p.waktu).Seconds()
	sektor := map[string][2]uint64{}
	for _, b := range strings.Split(teks("/proc/diskstats"), "\n") {
		if f := strings.Fields(b); len(f) > 9 {
			r, _ := strconv.ParseUint(f[5], 10, 64)
			w, _ := strconv.ParseUint(f[9], 10, 64)
			sektor[f[2]] = [2]uint64{r, w}
		}
	}
	// Mount point milik host (PID 1), bukan bayangan dari sandbox layanan ini.
	host := map[string]bool{"[SWAP]": true}
	for _, b := range strings.Split(teks("/proc/1/mounts"), "\n") {
		if f := strings.Fields(b); len(f) > 1 {
			host[strings.ReplaceAll(f[1], `\040`, " ")] = true
		}
	}
	if kini.Sub(p.waktuSmart) > time.Minute {
		p.smart, p.waktuSmart = map[string]Smart{}, kini
	}

	hasil := []Disk{}
	abaikan := regexp.MustCompile(`^(loop|ram|zram|fd)`)
	for _, d := range pohon.Blockdevices {
		if d.Type != "disk" || abaikan.MatchString(d.Name) || d.Size.v == nil || *d.Size.v == 0 {
			continue
		}
		var daftar []simpul
		var telusuri func(simpul)
		telusuri = func(s simpul) {
			for _, c := range s.Children {
				daftar = append(daftar, c)
				telusuri(c)
			}
		}
		telusuri(d)
		if len(daftar) == 0 && d.Fstype != "" { // disk tanpa tabel partisi
			daftar = []simpul{d}
		}

		usb := d.Tran == "usb"
		out := Disk{Nama: d.Name, Total: *d.Size.v, Partisi: []Partisi{}}
		switch {
		case usb:
			out.Jenis = "USB"
		case d.Rota:
			out.Jenis = "HDD"
		default:
			out.Jenis = "SSD"
		}
		if m := strings.TrimSpace(d.Model); m != "" {
			out.Model = &m
		}
		if d.Tran != "" {
			out.Antarmuka = ptr(d.Tran)
		}
		var pakai, ada uint64
		terpasang := false
		for _, s := range daftar {
			part := Partisi{Nama: s.Name, Mount: []string{}, Terpakai: s.Fsused.v, Tersedia: s.Fsavail.v}
			if s.Size.v != nil {
				part.Ukuran = *s.Size.v
			}
			if s.Fstype != "" {
				part.Fs = ptr(s.Fstype)
			}
			for _, m := range s.Mountpoints {
				if m != nil && host[*m] && !slices.Contains(part.Mount, *m) {
					part.Mount = append(part.Mount, *m)
				}
			}
			if s.Fsused.v != nil && s.Fsavail.v != nil {
				pakai, ada, terpasang = pakai+*s.Fsused.v, ada+*s.Fsavail.v, true
			}
			out.Partisi = append(out.Partisi, part)
		}
		if terpasang {
			out.Terpakai, out.Tersedia = &pakai, &ada
		}
		if s1, ok := sektor[d.Name]; ok {
			out.BacaTotal, out.TulisTotal = ptr(s1[0]*512), ptr(s1[1]*512)
			if s0, ok := p.sektor[d.Name]; ok && dt > 0 && dt < 300 {
				laju := func(i int) *float64 {
					if s1[i] < s0[i] {
						return nil
					}
					return ptr(math.Round(float64(s1[i]-s0[i])*512/dt/1024*10) / 10)
				}
				out.BacaKBs, out.TulisKBs = laju(0), laju(1)
			}
		}
		if _, ok := p.smart[d.Name]; !ok {
			p.smart[d.Name] = bacaSmart(d.Name, usb, d.Rota)
		}
		out.Smart = p.smart[d.Name]
		hasil = append(hasil, out)
	}
	p.sektor, p.waktu = sektor, kini
	return hasil
}
