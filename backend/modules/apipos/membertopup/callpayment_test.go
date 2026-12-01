package membertopup

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// sudopayment sejak 2026-11-30 mewajibkan token cabang POS; callPayment HARUS meneruskan header Authorization milik request sudobridge, untuk ketiga
// pemanggilan (minta QR, cek status, batalkan). Server tiruan merekam header yang diterimanya.
func TestCallPaymentForwardsBranchToken(t *testing.T) {
	type seen struct{ method, path, auth, ctype, body string }
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, seen{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), string(b)})
		w.Write([]byte(`{"code":0}`))
	}))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	t.Setenv("APP_PAYMENT_HOST", u.Hostname())
	t.Setenv("APP_PAYMENT_PORT", u.Port())

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/pos/member-topup/1", nil)
	c.Request.Header.Set("Authorization", "Bearer sudo-abcdef")

	calls := []struct {
		method, path string
		body         []byte
	}{
		{http.MethodPost, "/payment-gateway/qris", []byte(`{"order_id":"X"}`)},
		{http.MethodGet, "/payment-gateway/REF-1", nil},
		{http.MethodPost, "/payment-gateway/REF-1/cancel", nil},
	}
	for _, cl := range calls {
		res, err := callPayment(c, cl.method, cl.path, cl.body)
		if err != nil {
			t.Fatalf("%s %s: %v", cl.method, cl.path, err)
		}
		res.Body.Close()
	}

	if len(got) != 3 {
		t.Fatalf("server menerima %d permintaan, harapan 3", len(got))
	}
	for i, s := range got {
		if s.auth != "Bearer sudo-abcdef" {
			t.Errorf("#%d %s %s: Authorization=%q, harapan token request diteruskan", i, s.method, s.path, s.auth)
		}
		if s.method == http.MethodPost && s.ctype != "application/json" {
			t.Errorf("#%d: POST harus Content-Type JSON, dapat %q", i, s.ctype)
		}
	}
	if !strings.Contains(got[0].body, `"order_id":"X"`) {
		t.Errorf("body POST qris tidak diteruskan: %q", got[0].body)
	}

	// tanpa header Authorization di request asal: tidak mengarang token
	c2, _ := gin.CreateTestContext(httptest.NewRecorder())
	c2.Request = httptest.NewRequest("GET", "/x", nil)
	got = nil
	res, err := callPayment(c2, http.MethodGet, "/payment-gateway/REF-2", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(got) != 1 || got[0].auth != "" {
		t.Errorf("tanpa token asal, header tidak boleh diisi: %+v", got)
	}
}
