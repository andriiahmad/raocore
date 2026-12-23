package sistem

import (
	"strconv"
	"strings"
)

// Memori mengembalikan total dan yang tersedia, dalam bita.
func Memori() (total, ada uint64) {
	for _, b := range strings.Split(teks("/proc/meminfo"), "\n") {
		f := strings.Fields(b)
		if len(f) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			total = v * 1024
		case "MemAvailable:":
			ada = v * 1024
		}
	}
	return
}
