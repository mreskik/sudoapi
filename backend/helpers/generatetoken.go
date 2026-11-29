package helpers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// defaultTenantCode: kode tenant sementara (2026-11-29, tahap awal rencana multi-tenant per schema
// db_<kode>) -- env TENANT_CODE kalau diisi, kalau kosong "sudo". Harus SAMA dengan kode yang dipakai
// sudocore2/sudomobile/sudobarber. Nanti diganti hasil resolusi tenant.
const defaultTenantCode = "sudo"

// tenantCodePattern: huruf kecil + angka, mulai huruf, TEPAT 4 karakter, tanpa "-" (pemisah kode dan acak).
var tenantCodePattern = regexp.MustCompile(`^[a-z][a-z0-9]{3}$`)

func tenantCode() string {
	if c := strings.ToLower(strings.TrimSpace(os.Getenv("TENANT_CODE"))); c != "" {
		return c
	}
	return defaultTenantCode
}

// GenerateToken bikin token "<kode tenant>-<64 hex>": 256-bit acak (32 byte, hex 64 karakter) diawali
// kode tenant, mis. "sudo-9f2c...". Dipakai buat generate token baru per device pas install POS
// (master_branch_pos_session.token, varchar(255) sejak migration 365 -- sebelumnya varchar(64)).
// Token lama 64 karakter tanpa awalan tetap valid (dicocokkan apa adanya).
func GenerateToken() (string, error) {
	code := tenantCode()
	if !tenantCodePattern.MatchString(code) {
		return "", fmt.Errorf("kode tenant %q tidak valid (huruf kecil/angka, mulai huruf, TEPAT 4 karakter, tanpa '-')", code)
	}
	b := make([]byte, 32) // 256-bit
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return code + "-" + hex.EncodeToString(b), nil
}
