package middleware

import (
	"bytes"
	"encoding/json"
	"io"

	"sudobridge/backend/helpers"
	"sudobridge/backend/tenant"

	"github.com/gin-gonic/gin"
)

// maxSetupBody: batas baca body untuk rute setup (body-nya hanya {username,password,device_hostname}).
const maxSetupBody = 1 << 20

// SetupTenantFromLogin memasang tenant untuk grup /pos/setup/*, yang TANPA token: tiap handler setup membaca {username,password} dari body lalu memanggil
// CekLogin (48 dari 48 handler, dan tidak ada pemanggilan service lain sebelum CekLogin). Tenant = 4 huruf pertama username (sama dengan sudocore2),
// divalidasi ke public.tenant SEBELUM handler berjalan, karena CekLogin sendiri sudah query ke master_users (tabel di schema tenant).
//
// Body dibaca lalu DIPULIHKAN agar handler tetap bisa membacanya lewat ShouldBindJSON. Username kosong/pendek/tenant tak dikenal dijawab SAMA dengan
// login salah ("username or password is incorrect!"), supaya endpoint ini tidak membongkar kode tenant mana yang ada. Tidak ada tenant cadangan.
func SetupTenantFromLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		res := helpers.NewResponse()

		raw, err := io.ReadAll(io.LimitReader(c.Request.Body, maxSetupBody))
		if err != nil {
			c.JSON(200, res.GeneralError())
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(raw))

		var login struct {
			Username string `json:"username"`
		}
		if err := json.Unmarshal(raw, &login); err != nil {
			c.JSON(200, res.GeneralError())
			c.Abort()
			return
		}

		code, ok := tenant.FromUsername(login.Username)
		if ok {
			_, ok = tenant.Lookup(c.Request.Context(), code)
		}
		if !ok {
			c.JSON(200, res.GeneralError().SetMessage("username or password is incorrect!"))
			c.Abort()
			return
		}
		tenant.SetGin(c, code)

		c.Next()
	}
}
