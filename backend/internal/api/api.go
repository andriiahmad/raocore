// Package api menulis data dashboard sebagai file JSON yang disajikan Caddy.
package api

import (
	"encoding/json"
	"os"
)

// Tulis mengganti file secara utuh, jadi pembaca tidak pernah melihat separuh isi.
func Tulis(jalur string, isi any) error {
	b, err := json.Marshal(isi)
	if err != nil {
		return err
	}
	if err := os.WriteFile(jalur+".tmp", b, 0o644); err != nil {
		return err
	}
	if err := os.Chmod(jalur+".tmp", 0o644); err != nil {
		return err
	}
	return os.Rename(jalur+".tmp", jalur)
}
