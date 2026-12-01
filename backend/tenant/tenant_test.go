package tenant

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"unsafe"

	"github.com/gin-gonic/gin"
)

func TestValidCode(t *testing.T) {
	ok := []string{"sudo", "tst1", "a123", "zzzz"}
	bad := []string{"", "sud", "sudoo", "SUDO", "1udo", "su-o", "su_o", "su o", "su'o", "public", "sudo;"}
	for _, c := range ok {
		if !ValidCode(c) {
			t.Errorf("ValidCode(%q) seharusnya true", c)
		}
	}
	for _, c := range bad {
		if ValidCode(c) {
			t.Errorf("ValidCode(%q) seharusnya false", c)
		}
	}
}

func TestResolvePlainContext(t *testing.T) {
	if _, err := Resolve(context.Background()); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("tanpa tenant harus ErrNoTenant, dapat %v", err)
	}
	if got, err := Resolve(WithContext(context.Background(), "sudo")); err != nil || got != "sudo" {
		t.Fatalf("Resolve tenant sah = %q, %v", got, err)
	}
	// kode tidak valid tidak boleh lolos (pagar injeksi: kode disambung langsung ke SET search_path)
	for _, bad := range []string{"", "SUDO", "sudo; drop table x", "public", "su'do"} {
		if got, err := Resolve(WithContext(context.Background(), bad)); err == nil {
			t.Errorf("Resolve(%q) seharusnya error, dapat %q", bad, got)
		}
	}
	if got, err := Resolve(WithSystem(context.Background())); err != nil || got != SystemSchema {
		t.Fatalf("mode system harus public, dapat %q, %v", got, err)
	}
}

// Di Gin, *gin.Context adalah context.Context, tetapi Value() hanya melayani kunci string (kecuali ContextWithFallback). Tenant harus terbaca dari
// *gin.Context langsung (itulah yang dipakai Scan(c, ...) di seluruh sudobridge), TANPA ContextWithFallback.
func TestResolveGinContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)

	if _, err := Resolve(c); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("gin.Context tanpa tenant harus ErrNoTenant, dapat %v", err)
	}
	SetGin(c, "tst1")
	if got, err := Resolve(c); err != nil || got != "tst1" {
		t.Fatalf("Resolve(gin.Context) = %q, %v; harapan tst1", got, err)
	}
	if got, ok := FromContext(c); !ok || got != "tst1" {
		t.Fatalf("FromContext(gin.Context) = %q, %v", got, ok)
	}
	// kode tidak valid di gin.Context juga ditolak
	c2, _ := gin.CreateTestContext(httptest.NewRecorder())
	c2.Request = httptest.NewRequest("GET", "/", nil)
	SetGin(c2, "x; drop")
	if _, err := Resolve(c2); err == nil {
		t.Fatal("kode tidak valid di gin.Context seharusnya ditolak")
	}
}

func TestDetachedCarriesOnlyTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	if _, ok := Detached(c); ok {
		t.Fatal("Detached tanpa tenant harus ok=false")
	}
	SetGin(c, "sudo")
	c.Set("pos_branch_id", int64(7)) // nilai lain milik request TIDAK boleh ikut

	d, ok := Detached(c)
	if !ok {
		t.Fatal("Detached gagal")
	}
	if got, err := Resolve(d); err != nil || got != "sudo" {
		t.Fatalf("Resolve(Detached) = %q, %v", got, err)
	}
	if d.Value("pos_branch_id") != nil {
		t.Fatal("Detached tidak boleh membawa nilai request lain")
	}
	if d.Err() != nil || d.Done() != nil {
		t.Fatal("Detached tidak boleh punya pembatalan/deadline dari request")
	}
	if _, has := d.Deadline(); has {
		t.Fatal("Detached tidak boleh punya deadline")
	}
}

func TestFromToken(t *testing.T) {
	cases := []struct {
		token string
		code  string
		ok    bool
	}{
		{"sudo-9f2c1a", "sudo", true},
		{"tst1-0000", "tst1", true},
		{"0190a3b2-aaaa-7bbb-cccc-1234567890ab", "", false}, // UUID lama: awalan 8 karakter
		{"deadbeefdeadbeef", "", false},                     // 64 hex lama tanpa "-"
		{"SUDO-abc", "", false},                             // huruf besar tidak sah
		{"-abc", "", false},
		{"", "", false},
		{"su-do-abc", "", false}, // awalan 2 karakter
	}
	for _, c := range cases {
		code, ok := FromToken(c.token)
		if ok != c.ok || code != c.code {
			t.Errorf("FromToken(%q) = %q, %v; harapan %q, %v", c.token, code, ok, c.code, c.ok)
		}
	}
}

func TestFromUsername(t *testing.T) {
	cases := []struct {
		user string
		code string
		ok   bool
	}{
		{"sudoalpa", "sudo", true},
		{"SUDOres", "sudo", true},
		{"  sudores ", "sudo", true},
		{"sudo", "sudo", true},
		{"abc", "", false},
		{"1abcdef", "", false},
		{"su-oxx", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		code, ok := FromUsername(c.user)
		if ok != c.ok || code != c.code {
			t.Errorf("FromUsername(%q) = %q, %v; harapan %q, %v", c.user, code, ok, c.code, c.ok)
		}
	}
}

// Regresi (bug Fiber di sudocore2, 2026-11-30): string yang menunjuk ke buffer yang dipakai ulang tidak boleh disimpan apa adanya. Gin sendiri tidak
// memakai buffer bersama, tetapi salinan murah dan menutup kelas bug ini kalau framework/versi berubah.
func TestStoredCodesAreCopies(t *testing.T) {
	buf := []byte("sudo")
	aliased := unsafe.String(&buf[0], len(buf))
	ctx := WithContext(context.Background(), aliased)
	copy(buf, "tst1")
	if got, err := Resolve(ctx); err != nil || got != "sudo" {
		t.Fatalf("WithContext tidak menyalin: Resolve = %q, %v", got, err)
	}

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	buf2 := []byte("sudo")
	SetGin(c, unsafe.String(&buf2[0], len(buf2)))
	copy(buf2, "tst1")
	if got, err := Resolve(c); err != nil || got != "sudo" {
		t.Fatalf("SetGin tidak menyalin: Resolve = %q, %v", got, err)
	}

	tb := []byte("sudo-abcdef")
	code, ok := FromToken(unsafe.String(&tb[0], len(tb)))
	if !ok {
		t.Fatal("FromToken gagal")
	}
	copy(tb, "tst1-zzzzzz")
	if code != "sudo" {
		t.Fatalf("hasil FromToken ikut berubah menjadi %q", code)
	}
}
