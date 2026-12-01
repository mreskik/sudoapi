package mobilenotify

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestParsePayload(t *testing.T) {
	cases := []struct {
		payload string
		tenant  string
		branch  int
		order   string
		ok      bool
	}{
		{"sudo:5:NOABC20261130123456", "sudo", 5, "NOABC20261130123456", true},
		{"tst1:14:NO1", "tst1", 14, "NO1", true},
		{"sudo:5:NO:dengan:titik", "sudo", 5, "NO:dengan:titik", true}, // SplitN 3: sisa tetap milik order_number
		// format lama (tanpa tenant) DITOLAK, tidak ada tenant cadangan
		{"5:NOABC20261130123456", "", 0, "", false},
		{"", "", 0, "", false},
		{"sudo:5", "", 0, "", false},
		{"SUDO:5:NO1", "", 0, "", false},   // kode tenant harus huruf kecil
		{"su-o:5:NO1", "", 0, "", false},   // bukan kode tenant
		{"sudo:abc:NO1", "", 0, "", false}, // branch bukan angka
		{"sudo:5:", "", 0, "", false},      // order kosong
	}
	for _, c := range cases {
		tn, b, o, ok := parsePayload(c.payload)
		if ok != c.ok || tn != c.tenant || b != c.branch || o != c.order {
			t.Errorf("parsePayload(%q) = (%q,%d,%q,%v); harapan (%q,%d,%q,%v)", c.payload, tn, b, o, ok, c.tenant, c.branch, c.order, c.ok)
		}
	}
}

func TestHubKeysAreTenantScoped(t *testing.T) {
	h := NewHub()
	a, b := &websocket.Conn{}, &websocket.Conn{}
	h.Register("sudo", 5, a)
	h.Register("tst1", 5, b) // branch_id sama, tenant beda

	if h.count("sudo", 5) != 1 || h.count("tst1", 5) != 1 {
		t.Fatalf("hitungan salah: sudo=%d tst1=%d", h.count("sudo", 5), h.count("tst1", 5))
	}
	h.Unregister("tst1", 5, b)
	if h.count("sudo", 5) != 1 || h.count("tst1", 5) != 0 {
		t.Fatalf("Unregister tst1 tidak boleh memengaruhi sudo: sudo=%d tst1=%d", h.count("sudo", 5), h.count("tst1", 5))
	}
	// Unregister dengan tenant yang salah tidak boleh mencabut koneksi tenant lain
	h.Unregister("tst1", 5, a)
	if h.count("sudo", 5) != 1 {
		t.Fatal("Unregister lintas tenant mencabut koneksi tenant lain")
	}
}

// Broadcast ke (tenant, branch) hanya sampai ke soket tenant itu, walau branch_id sama. Memakai WebSocket sungguhan.
func TestHubBroadcastIsolatedPerTenant(t *testing.T) {
	h := NewHub()
	up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		branch, _ := strconv.Atoi(r.URL.Query().Get("b"))
		tn := r.URL.Query().Get("t")
		h.Register(tn, branch, conn)
		defer h.Unregister(tn, branch, conn)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	dial := func(tn string, branch int) *websocket.Conn {
		u := "ws" + strings.TrimPrefix(srv.URL, "http") + "/?t=" + tn + "&b=" + strconv.Itoa(branch)
		c, _, err := websocket.DefaultDialer.Dial(u, nil)
		if err != nil {
			t.Fatalf("dial %s/%d: %v", tn, branch, err)
		}
		return c
	}
	cs := dial("sudo", 5)
	defer cs.Close()
	ct := dial("tst1", 5)
	defer ct.Close()

	// tunggu keduanya terdaftar
	deadline := time.Now().Add(2 * time.Second)
	for (h.count("sudo", 5) != 1 || h.count("tst1", 5) != 1) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if h.count("sudo", 5) != 1 || h.count("tst1", 5) != 1 {
		t.Fatal("koneksi tidak terdaftar tepat waktu")
	}

	h.Broadcast("sudo", 5, "ORDER-UNTUK-SUDO")

	cs.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg, err := cs.ReadMessage()
	if err != nil || string(msg) != "ORDER-UNTUK-SUDO" {
		t.Fatalf("soket sudo harus menerima pesan: %q, %v", msg, err)
	}

	ct.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	if _, msg, err := ct.ReadMessage(); err == nil {
		t.Fatalf("soket tst1 (branch_id sama) TIDAK boleh menerima pesan milik sudo, tetapi menerima %q", msg)
	}
}
