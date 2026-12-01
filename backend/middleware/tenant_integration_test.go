//go:build integration

package middleware

// Tes integrasi multi-tenant lewat Gin asli. Butuh database dev yang hidup (public.tenant harus ada):
//
//	go test -tags integration ./backend/middleware/ -count=1 -v
//
// Membuat dua schema sementara (itn1, itn2) beserta barisnya di public.tenant, lalu menguji BranchTokenAuth dan SetupTenantFromLogin dengan permintaan
// BERGANTIAN antar tenant. id sesi sengaja SAMA (3) di kedua tenant untuk membuktikan tidak ada kolisi (sessiontracker berkunci (tenant, id)).
// Semua data sementara dihapus di akhir.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"sudobridge/backend/config"
	"sudobridge/backend/tenant"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func TestTenantIsolationThroughGin(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil || os.Getenv("DB_HOST") == "" {
		t.Skip("env database tidak tersedia")
	}
	config.InitDB()
	// DB sengaja tidak ditutup: t.Cleanup (DROP SCHEMA) berjalan SETELAH fungsi tes dan butuh koneksi.

	sys := tenant.WithSystem(context.Background())
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := config.DB.NewRaw(q, args...).Exec(sys); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}

	tokens := map[string]string{"itn1": "itn1-aaaaaaaa11111111aaaaaaaa11111111", "itn2": "itn2-bbbbbbbb22222222bbbbbbbb22222222"}
	branch := map[string]int64{"itn1": 11, "itn2": 22}
	// jumlah baris berbeda per tenant: bukti query DATA setelah middleware juga mengenai schema yang benar
	extraSessions := map[string]int{"itn1": 0, "itn2": 2}
	users := map[string]int{"itn1": 1, "itn2": 3}

	for code := range tokens {
		exec("DROP SCHEMA IF EXISTS " + code + " CASCADE")
		exec("CREATE SCHEMA " + code)
		exec("CREATE TABLE " + code + ".master_branch_pos_session (id bigint PRIMARY KEY, branch_id bigint, token varchar(255), flag_active boolean, app_version text, os_version text, ip_address text)")
		exec("CREATE TABLE " + code + ".master_users (id int PRIMARY KEY, username text, password text, status text)")
		exec("INSERT INTO "+code+".master_branch_pos_session (id, branch_id, token, flag_active) VALUES (3, ?, ?, true)", branch[code], tokens[code])
		for i := 0; i < extraSessions[code]; i++ {
			exec("INSERT INTO "+code+".master_branch_pos_session (id, branch_id, token, flag_active) VALUES (?, 99, ?, false)", 100+i, "itnx-"+code+string(rune('a'+i)))
		}
		for i := 0; i < users[code]; i++ {
			exec("INSERT INTO "+code+".master_users (id, username, password, status) VALUES (?, ?, 'x', '1')", i+1, code+"admin"+string(rune('a'+i)))
		}
		exec("INSERT INTO public.tenant (code, name, is_active) VALUES (?, 'tes integrasi', true) ON CONFLICT (code) DO UPDATE SET is_active = true", code)
		code := code
		t.Cleanup(func() {
			config.DB.NewRaw("DROP SCHEMA IF EXISTS " + code + " CASCADE").Exec(sys)
			config.DB.NewRaw("DELETE FROM public.tenant WHERE code = ?", code).Exec(sys)
		})
	}
	if err := tenant.Refresh(context.Background()); err != nil {
		t.Fatalf("refresh registry: %v", err)
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	pos := engine.Group("/pos", BranchTokenAuth(config.DB))
	pos.GET("/whoami", func(c *gin.Context) {
		code, _ := tenant.FromContext(c)
		var n int
		if err := config.DB.NewRaw("SELECT count(*) FROM master_branch_pos_session").Scan(c, &n); err != nil {
			c.JSON(500, gin.H{"err": err.Error()})
			return
		}
		b, _ := c.Get("pos_branch_id")
		c.JSON(200, gin.H{"tenant": code, "branch": b, "sessions": n})
	})
	setup := engine.Group("/setup", SetupTenantFromLogin())
	setup.POST("/probe", func(c *gin.Context) {
		var login struct {
			Username string `json:"username"`
		}
		if err := c.ShouldBindJSON(&login); err != nil { // membuktikan body DIPULIHKAN setelah dibaca middleware
			c.JSON(200, gin.H{"err": "body hilang: " + err.Error()})
			return
		}
		var n int
		if err := config.DB.NewRaw("SELECT count(*) FROM master_users").Scan(c, &n); err != nil {
			c.JSON(200, gin.H{"err": err.Error()})
			return
		}
		code, _ := tenant.FromContext(c)
		c.JSON(200, gin.H{"tenant": code, "users": n, "username": login.Username})
	})

	do := func(method, path, token, body string, hdr map[string]string) (int, map[string]any) {
		var req *http.Request
		if body != "" {
			req = httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(method, path, nil)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	// 1. bergantian antar tenant (id sesi sama = 3); header metadata sama di kedua tenant
	hdr := map[string]string{"X-App-Version": "v1", "X-OS-Version": "win11"}
	order := []string{"itn1", "itn2", "itn1", "itn1", "itn2", "itn1", "itn2", "itn2", "itn1", "itn2"}
	for round := 0; round < 4; round++ {
		for i, code := range order {
			status, out := do("GET", "/pos/whoami", tokens[code], "", hdr)
			if status != 200 {
				t.Fatalf("putaran %d #%d tenant %s: HTTP %d %v", round, i, code, status, out)
			}
			if out["tenant"] != code {
				t.Fatalf("putaran %d #%d: tenant %v, harapan %s", round, i, out["tenant"], code)
			}
			if int64(out["branch"].(float64)) != branch[code] {
				t.Fatalf("putaran %d #%d tenant %s: branch %v, harapan %d", round, i, code, out["branch"], branch[code])
			}
			if int(out["sessions"].(float64)) != 1+extraSessions[code] {
				t.Fatalf("putaran %d #%d tenant %s: query DATA mengenai schema salah: sessions=%v, harapan %d", round, i, code, out["sessions"], 1+extraSessions[code])
			}
		}
	}

	// 2. token yang ditolak
	for name, token := range map[string]string{
		"tanpa token":               "",
		"token lama tanpa awalan":   "0190a3b2-aaaa-7bbb-cccc-1234567890ab",
		"awalan tenant tak dikenal": "zzzz-abcdef",
		"awalan itn2 pada hex itn1": "itn2-aaaaaaaa11111111aaaaaaaa11111111",
		"awalan itn1 pada hex itn2": "itn1-bbbbbbbb22222222bbbbbbbb22222222",
	} {
		if status, _ := do("GET", "/pos/whoami", token, "", nil); status != 401 {
			t.Errorf("%s: HTTP %d, harapan 401", name, status)
		}
	}

	// 3. goroutine metadata membawa tenant: kedua tenant (id sesi sama, metadata sama) HARUS sama-sama ter-UPDATE
	deadline := time.Now().Add(3 * time.Second)
	for {
		var v1, v2 string
		config.DB.NewRaw("SELECT coalesce(app_version,'') FROM itn1.master_branch_pos_session WHERE id = 3").Scan(sys, &v1)
		config.DB.NewRaw("SELECT coalesce(app_version,'') FROM itn2.master_branch_pos_session WHERE id = 3").Scan(sys, &v2)
		if v1 == "v1" && v2 == "v1" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("metadata device tidak ter-UPDATE di kedua tenant: itn1=%q itn2=%q (kolisi tracker atau goroutine tanpa tenant)", v1, v2)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// 4. rute setup: tenant dari username di body, body dipulihkan, query mengenai schema yang benar
	setupOrder := []string{"itn1", "itn2", "itn2", "itn1", "itn2", "itn1"}
	for i, code := range setupOrder {
		status, out := do("POST", "/setup/probe", "", `{"username":"`+strings.ToUpper(code)+`adminx","password":"x"}`, nil)
		if status != 200 || out["tenant"] != code || int(out["users"].(float64)) != users[code] || out["err"] != nil {
			t.Fatalf("setup #%d tenant %s: HTTP %d %v (harapan tenant=%s users=%d)", i, code, status, out, code, users[code])
		}
	}
	for name, body := range map[string]string{
		"username tenant tak dikenal": `{"username":"zzzzadmin","password":"x"}`,
		"username terlalu pendek":     `{"username":"ab","password":"x"}`,
		"username kosong":             `{"username":"","password":"x"}`,
	} {
		_, out := do("POST", "/setup/probe", "", body, nil)
		if out["message"] != "username or password is incorrect!" {
			t.Errorf("%s: respons %v, harapan pesan login salah (tidak membongkar tenant)", name, out)
		}
	}
	if _, out := do("POST", "/setup/probe", "", `bukan json`, nil); out["tenant"] != nil {
		t.Errorf("body bukan JSON seharusnya ditolak, dapat %v", out)
	}
}
