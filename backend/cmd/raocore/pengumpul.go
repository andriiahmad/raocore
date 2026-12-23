package main

import (
	"encoding/json"
	"flag"
	"log"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"rao-core/internal/api"
	"rao-core/internal/riwayat"
	"rao-core/internal/sistem"
)

func jam(format string) string { return time.Now().Format(format) }

func beban() float64 {
	b, _ := os.ReadFile("/proc/loadavg")
	v, _ := strconv.ParseFloat(strings.Fields(string(b) + " 0")[0], 64)
	return v
}

type langsung struct {
	Rx       float64         `json:"rx"`
	Tx       float64         `json:"tx"`
	Cpu      int             `json:"cpu"`
	Beban    float64         `json:"beban"`
	RamPakai float64         `json:"ramPakai"`
	Ram      int             `json:"ram"`
	Prosesor sistem.Prosesor `json:"prosesor"`
	Riwayat  []riwayat.Titik `json:"riwayat"`
}

func tiapDuaDetik(tujuan string) {
	cpu, net := sistem.NewPembacaCPU(), &sistem.LaluLintas{}
	net.Baca()
	var r []riwayat.Titik
	for range time.Tick(2 * time.Second) {
		pakai, info := cpu.Baca()
		rx, tx := net.Baca()
		total, ada := sistem.Memori()
		ramPakai := int(math.Round(100 - float64(ada)*100/float64(total)))
		r = riwayat.Tambah(r, riwayat.Titik{Jam: jam("15.04.05"), Cpu: pakai, Ram: ramPakai, Rx: rx, Tx: tx}, 60)
		err := api.Tulis(tujuan, langsung{Rx: rx, Tx: tx, Cpu: pakai, Beban: beban(), Prosesor: info, Riwayat: r,
			RamPakai: sistem.Bulat(float64(total-ada)/sistem.GiB, 1), Ram: 100 - ramPakai})
		if err != nil {
			log.Print(err)
		}
	}
}

type status struct {
	Jaringan     sistem.Jaringan  `json:"jaringan"`
	Prosesor     sistem.Prosesor  `json:"prosesor"`
	Disks        []sistem.Disk    `json:"disks"`
	Disk         int              `json:"disk"`
	DiskPakai    float64          `json:"diskPakai"`
	DiskTotal    int              `json:"diskTotal"`
	Ram          int              `json:"ram"`
	RamPakai     float64          `json:"ramPakai"`
	RamTotal     float64          `json:"ramTotal"`
	Cpu          int              `json:"cpu"`
	Inti         int              `json:"inti"`
	Beban        float64          `json:"beban"`
	Update       int              `json:"update"`
	Suhu         *int             `json:"suhu"`
	JamSsd       *int             `json:"jamSsd"`
	Hapus        *int64           `json:"hapus"`
	SsdOk        bool             `json:"ssd_ok"`
	Smart        *string          `json:"ssd_smart"` // nil = tidak tersedia
	Gagal        int              `json:"gagal"`
	Hari         int              `json:"hari"`
	JamNyala     int              `json:"jamNyala"`
	Rx           float64          `json:"rx"`
	Tx           float64          `json:"tx"`
	RxTotal      float64          `json:"rxTotal"`
	TxTotal      float64          `json:"txTotal"`
	Kartu        string           `json:"kartu"`
	JumlahProses int              `json:"jumlahProses"`
	Proses       []sistem.Proses  `json:"proses"`
	Layanan      []sistem.Layanan `json:"layanan"`
	Riwayat      []riwayat.Titik  `json:"riwayat"`
	Nama         string           `json:"nama"`
	Waktu        string           `json:"waktu"`
}

type simpanan struct {
	Riwayat []riwayat.Titik `json:"riwayat"`
	Apt     struct {
		T int64 `json:"t"`
		N int   `json:"n"`
	} `json:"apt"`
}

func tiapDuaPuluhDetik(tujuan, berkasSimpan string) {
	cpu, net, disk := sistem.NewPembacaCPU(), &sistem.LaluLintas{}, sistem.NewPembacaDisk()
	var lama simpanan
	if b, err := os.ReadFile(berkasSimpan); err == nil {
		_ = json.Unmarshal(b, &lama) // riwayat dan cache update dari proses sebelumnya
	}
	net.Baca()
	disk.Baca()
	time.Sleep(time.Second)

	satu := func() {
		pakai, info := cpu.Baca()
		rx, tx := net.Baca()
		total, ada := sistem.Memori()
		if time.Now().UnixMilli()-lama.Apt.T > 10*60*1000 { // apt lambat
			lama.Apt.T, lama.Apt.N = time.Now().UnixMilli(), sistem.UpdateTertunda()
		}
		var fs syscall.Statfs_t
		_ = syscall.Statfs("/", &fs)
		terpakai := fs.Blocks - fs.Bfree
		detik := 0.0
		if b, err := os.ReadFile("/proc/uptime"); err == nil {
			detik, _ = strconv.ParseFloat(strings.Fields(string(b))[0], 64)
		}
		nama, _ := os.Hostname()
		s := status{
			Jaringan: sistem.BacaJaringan(), Prosesor: info, Disks: disk.Baca(),
			Disk:      int(math.Round(float64(terpakai) * 100 / float64(terpakai+fs.Bavail))),
			DiskPakai: sistem.Bulat(float64(terpakai*uint64(fs.Bsize))/sistem.GiB, 1),
			DiskTotal: int(math.Round(float64(fs.Blocks*uint64(fs.Bsize)) / sistem.GiB)),
			Ram:       int(math.Round(float64(ada) * 100 / float64(total))),
			RamPakai:  sistem.Bulat(float64(total-ada)/sistem.GiB, 1),
			RamTotal:  sistem.Bulat(float64(total)/sistem.GiB, 1),
			Cpu:       pakai, Inti: info.Thread, Beban: beban(), Update: lama.Apt.N,
			Gagal: sistem.LayananGagal(), Hari: int(detik) / 86400, JamNyala: int(detik) % 86400 / 3600,
			Rx: rx, Tx: tx, Kartu: net.Kartu,
			RxTotal: sistem.Bulat(float64(net.RxTotal)/sistem.GiB, 1),
			TxTotal: sistem.Bulat(float64(net.TxTotal)/sistem.GiB, 1),
			Layanan: sistem.DaftarLayanan(), Nama: nama, Waktu: jam("15.04"),
		}
		s.Proses, s.JumlahProses = sistem.ProsesTeratas(6)
		// Kartu "SSD" di dashboard memakai disk sistem. Tanpa data SMART: tidak dianggap rusak.
		s.SsdOk = true
		if d := sistem.DiskSistem(s.Disks); d != nil {
			s.Suhu, s.JamSsd, s.Hapus, s.Smart = d.Suhu, d.Jam, d.HapusRata, d.Status
			s.SsdOk = !d.Bermasalah()
		}
		lama.Riwayat = riwayat.Tambah(lama.Riwayat, riwayat.Titik{Jam: s.Waktu, Cpu: pakai, Ram: 100 - s.Ram, Rx: rx, Tx: tx}, 90)
		s.Riwayat = lama.Riwayat
		if err := api.Tulis(berkasSimpan, lama); err != nil {
			log.Print(err)
		}
		if err := api.Tulis(tujuan, s); err != nil {
			log.Print(err)
		}
	}
	satu()
	for range time.Tick(20 * time.Second) {
		satu()
	}
}

// jalankanPengumpul (root): CPU/RAM/jaringan tiap 2 detik, sisanya tiap 20 detik.
func jalankanPengumpul(arg []string) {
	flag := flag.NewFlagSet("raocore pengumpul", flag.ExitOnError)
	web := flag.String("web", "/opt/rao-core/web", "folder status.json")
	data := flag.String("data", "/opt/rao-core/data", "folder riwayat")
	jalan := flag.String("run", "/run/shirao", "folder cpu.json (tmpfs)")
	_ = flag.Parse(arg)
	go tiapDuaDetik(filepath.Join(*jalan, "cpu.json"))
	go tiapDuaPuluhDetik(filepath.Join(*web, "status.json"), filepath.Join(*data, "riwayat.json"))
	henti := make(chan os.Signal, 1)
	signal.Notify(henti, syscall.SIGINT, syscall.SIGTERM)
	<-henti
}
