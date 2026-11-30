package helpers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// tenantCodePattern: huruf kecil + angka, mulai huruf, TEPAT 4 karakter (tanpa "-": pemisah kode dan acak).
var tenantCodePattern = regexp.MustCompile(`^[a-z][a-z0-9]{3}$`)

// TenantCodeFromUsername: kode tenant = 4 karakter pertama username yang LOGIN BERHASIL, huruf kecil
// (2026-11-30, keputusan user; bukan env lagi) -- mis. "sudoalpa" -> "sudo". Selaras dengan sudocore2 dan
// sudobarber. Username terlalu pendek / awalannya tidak valid ditolak.
func TenantCodeFromUsername(username string) (string, error) {
	r := []rune(strings.ToLower(strings.TrimSpace(username)))
	if len(r) < 4 {
		return "", fmt.Errorf("username %q terlalu pendek: kode tenant butuh 4 karakter pertama", username)
	}
	code := string(r[:4])
	if !tenantCodePattern.MatchString(code) {
		return "", fmt.Errorf("4 karakter pertama username %q tidak valid sebagai kode tenant (huruf kecil/angka, mulai huruf)", username)
	}
	return code, nil
}

// GenerateToken bikin token "<kode tenant>-<64 hex>": 256-bit acak (32 byte, hex 64 karakter) diawali
// kode tenant dari username yang login, mis. "sudo-9f2c...". Dipakai buat generate token baru per device
// pas install POS (master_branch_pos_session.token, varchar(255) sejak migration 365 -- sebelumnya
// varchar(64)). Token lama 64 karakter tanpa awalan tetap valid (dicocokkan apa adanya).
func GenerateToken(username string) (string, error) {
	code, err := TenantCodeFromUsername(username)
	if err != nil {
		return "", err
	}
	b := make([]byte, 32) // 256-bit
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return code + "-" + hex.EncodeToString(b), nil
}
