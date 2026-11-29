package helpers

import (
	"regexp"
	"strings"
	"testing"
)

func TestGenerateTokenFormat(t *testing.T) {
	t.Setenv("TENANT_CODE", "")
	re := regexp.MustCompile(`^sudo-[0-9a-f]{64}$`)
	seen := map[string]bool{}
	for i := 0; i < 500; i++ {
		tok, err := GenerateToken()
		if err != nil {
			t.Fatal(err)
		}
		if !re.MatchString(tok) {
			t.Fatalf("format salah: %q", tok)
		}
		if seen[tok] {
			t.Fatal("token kembar")
		}
		seen[tok] = true
		if strings.SplitN(tok, "-", 2)[0] != "sudo" {
			t.Fatal("kode tenant harus terbaca dari bagian sebelum '-' pertama")
		}
	}
}

func TestGenerateTokenTenantEnv(t *testing.T) {
	t.Setenv("TENANT_CODE", " Abc1 ")
	tok, err := GenerateToken()
	if err != nil || !strings.HasPrefix(tok, "abc1-") {
		t.Fatalf("env harus di-trim & huruf kecil: %q, %v", tok, err)
	}
	t.Setenv("TENANT_CODE", "bad-code")
	if _, err := GenerateToken(); err == nil {
		t.Fatal("kode berisi '-' harus ditolak")
	}
}

func TestGenerateTokenKodeHarus4Karakter(t *testing.T) {
	for _, code := range []string{"sud", "sudoo", "su", "terlalupanjang"} {
		t.Setenv("TENANT_CODE", code)
		if _, err := GenerateToken(); err == nil {
			t.Errorf("kode %q (bukan 4 karakter) harus ditolak", code)
		}
	}
	t.Setenv("TENANT_CODE", "ab12")
	if tok, err := GenerateToken(); err != nil || tok[:5] != "ab12-" {
		t.Errorf("kode 4 karakter harus diterima: %v", err)
	}
}
