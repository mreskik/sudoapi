package membertopup

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Referensi top-up dikirim sebagai order_id ke sudopayment: 4 karakter pertama (huruf kecil) harus kode tenant, dan seluruhnya huruf besar.
func TestFormatTopupReference(t *testing.T) {
	got := formatTopupReference("tst9", "tu", "sbe", "20261119", 7)
	if got != "TST9TUSBE202611190007" {
		t.Fatalf("bentuk salah: %q", got)
	}
	if !regexp.MustCompile(`^[A-Z0-9]+$`).MatchString(got) {
		t.Fatalf("harus huruf besar semua: %q", got)
	}
	if strings.ToLower(got[:4]) != "tst9" {
		t.Fatalf("awalan %q tidak kembali ke kode tenant", got[:4])
	}
	// tenant berbeda, nomor urut dan cabang sama -> nomor berbeda (tidak bentrok di Midtrans satu akun)
	if a, b := formatTopupReference("sudo", "tu", "SBE", "20261119", 7), formatTopupReference("tst9", "tu", "SBE", "20261119", 7); a == b {
		t.Fatalf("dua tenant menghasilkan nomor sama: %q", a)
	}
}

// Gagal tertutup: tanpa tenant di request, nomor TIDAK dibuat dan database tidak disentuh (DB sengaja nil).
func TestGenerateTopupReferenceRequiresTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := &MemberTopupService{}
	if got, err := svc.generateTopupReference(c, 1); err == nil || got != "" {
		t.Fatalf("tanpa tenant harus galat dan kosong, dapat %q %v", got, err)
	}
}
