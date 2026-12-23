// Package riwayat menyimpan titik-titik grafik.
package riwayat

type Titik struct {
	Jam string  `json:"jam"`
	Cpu int     `json:"cpu"`
	Ram int     `json:"ram"`
	Rx  float64 `json:"rx"`
	Tx  float64 `json:"tx"`
}

// Tambah menambahkan satu titik dan membuang yang tertua di atas batas.
func Tambah(r []Titik, t Titik, batas int) []Titik {
	r = append(r, t)
	if len(r) > batas {
		r = append([]Titik{}, r[len(r)-batas:]...)
	}
	return r
}
