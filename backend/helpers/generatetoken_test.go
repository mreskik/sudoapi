package helpers

import (
	"regexp"
	"strings"
	"testing"
)

func TestTenantCodeFromUsername(t *testing.T) {
	for in, want := range map[string]string{"sudoalpa": "sudo", "SUDOres": "sudo", " abcd ": "abcd"} {
		if got, err := TenantCodeFromUsername(in); err != nil || got != want {
			t.Errorf("%q -> %q, %v (harus %q)", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "su", "sud", "1abcdef", "su-dofoo", "su_dofoo", "a.bcdef"} {
		if _, err := TenantCodeFromUsername(bad); err == nil {
			t.Errorf("username %q seharusnya ditolak", bad)
		}
	}
}

func TestGenerateTokenFormat(t *testing.T) {
	re := regexp.MustCompile(`^sudo-[0-9a-f]{64}$`)
	seen := map[string]bool{}
	for i := 0; i < 500; i++ {
		tok, err := GenerateToken("sudoalpa")
		if err != nil {
			t.Fatal(err)
		}
		if !re.MatchString(tok) || seen[tok] {
			t.Fatalf("format/keunikan salah: %q", tok)
		}
		seen[tok] = true
		if strings.SplitN(tok, "-", 2)[0] != "sudo" {
			t.Fatal("kode tenant harus terbaca dari bagian sebelum '-' pertama")
		}
	}
	if tok, _ := GenerateToken("BrewKasir"); !strings.HasPrefix(tok, "brew-") {
		t.Errorf("awalan harus brew-: %q", tok[:6])
	}
	if _, err := GenerateToken("ab"); err == nil {
		t.Error("username pendek harus ditolak")
	}
}
