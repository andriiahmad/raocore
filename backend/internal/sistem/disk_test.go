package sistem

import "testing"

func disk(nama, jenis string, mount ...string) Disk {
	return Disk{Nama: nama, Jenis: jenis, Partisi: []Partisi{{Nama: nama + "1", Mount: mount}}}
}

func TestDiskSistem(t *testing.T) {
	for _, k := range []struct {
		nama, mau string
		daftar    []Disk
	}{
		{"sata", "sda", []Disk{disk("sda", "SSD", "/"), disk("sdb", "HDD", "/mnt")}},
		{"nvme setelah disk lain", "nvme0n1", []Disk{disk("sda", "HDD", "/data"), disk("nvme0n1", "SSD", "/boot", "/")}},
		{"disk virtual", "vda", []Disk{disk("vda", "HDD", "/")}},
		{"akar tidak ketemu: lewati USB", "sdb", []Disk{disk("sda", "USB"), disk("sdb", "SSD")}},
	} {
		if d := DiskSistem(k.daftar); d == nil || d.Nama != k.mau {
			t.Errorf("%s: dapat %v, mau %s", k.nama, d, k.mau)
		}
	}
	if DiskSistem(nil) != nil {
		t.Error("tanpa disk harus nil")
	}
}

func TestSmartBermasalah(t *testing.T) {
	nol, tiga, sehat, gagal := int64(0), int64(3), "Sehat", "Bermasalah"
	for _, k := range []struct {
		nama string
		s    Smart
		mau  bool
	}{
		{"tanpa SMART (VM)", Smart{}, false},
		{"NVMe sehat, tanpa atribut 5", Smart{Status: &sehat, Lolos: true}, false},
		{"SATA sehat", Smart{Status: &sehat, Lolos: true, SektorDiganti: &nol}, false},
		{"SMART gagal", Smart{Status: &gagal}, true},
		{"ada sektor diganti", Smart{Status: &sehat, Lolos: true, SektorDiganti: &tiga}, true},
	} {
		if k.s.Bermasalah() != k.mau {
			t.Errorf("%s: mau %v", k.nama, k.mau)
		}
	}
}
