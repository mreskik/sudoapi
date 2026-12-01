package middleware

import (
	"context"
	"strings"

	"sudobridge/backend/helpers"
	"sudobridge/backend/modules/apipos/sessiontracker"
	"sudobridge/backend/tenant"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
)

type sessionLookup struct {
	Id       int64 `bun:"id"`
	BranchId int64 `bun:"branch_id"`
}

// BranchTokenAuth (2026-10-16, sistem session POS dinamis multi-device): validasi SEKARANG ke
// master_branch_pos_session (bukan master_branch.token statis lagi) -- cek token ADA dan
// flag_active = true. branch_id hasil lookup disimpen ke context (key "pos_branch_id") biar
// handler lain bisa cross-check terhadap :branch_id di path URL kalau perlu diperketat lagi
// nanti (belum dipakai di titik ini, baru infrastructure-nya).
//
// 2026-10-19: tiap request yang lolos sini juga nyatet "dipakai sekarang" (in-memory,
// sessiontracker.TouchLastUsed) dan metadata device (X-App-Version/X-OS-Version header +
// IP request) -- DB cuma kesentuh kalau metadata-nya BEDA dari yang terakhir diketahui
// (sessiontracker.ShouldUpdateMetadata), biar gak nambah 1 UPDATE query di SETIAP request.
// Lihat documentation/sudocore2/DOKUMENTASI API/backend/MASTER/MASTER BRANCH POS SESSION.md (sudocore2) buat konteks lengkap.
//
// 2026-11-30 (multi-tenant): tenant dibaca dari awalan token ("<kode>-<64 hex>", dibuat saat setup POS), divalidasi ke public.tenant, dan dipasang
// SEBELUM query ke master_branch_pos_session (tabel itu ada di schema tenant). Token tanpa awalan tenant yang valid (token POS lama) atau berawalan
// tenant yang tidak dikenal/nonaktif ditolak: POS itu harus setup ulang. Tidak ada tenant cadangan.
func BranchTokenAuth(db *bun.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		res := helpers.NewResponse()

		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(401, res.SetCode(401).SetMessage("token tidak ditemukan"))
			c.Abort()
			return
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")

		tenantCode, ok := tenant.FromToken(token)
		if ok {
			_, ok = tenant.Lookup(c.Request.Context(), tenantCode)
		}
		if !ok {
			c.JSON(401, res.SetCode(401).SetMessage("token tidak valid"))
			c.Abort()
			return
		}
		tenant.SetGin(c, tenantCode)

		var session sessionLookup
		err := db.NewRaw("SELECT id, branch_id FROM master_branch_pos_session WHERE token = ? AND flag_active = true", token).Scan(c, &session)
		if err != nil {
			c.JSON(401, res.SetCode(401).SetMessage("token tidak valid"))
			c.Abort()
			return
		}

		c.Set("pos_branch_id", session.BranchId)

		sessiontracker.TouchLastUsed(tenantCode, session.Id)

		incoming := sessiontracker.Metadata{
			AppVersion: c.GetHeader("X-App-Version"),
			OSVersion:  c.GetHeader("X-OS-Version"),
			IPAddress:  c.ClientIP(),
		}
		if sessiontracker.ShouldUpdateMetadata(tenantCode, session.Id, incoming) {
			// goroutine hidup lebih lama dari request: *gin.Context TIDAK boleh dibawa (dipakai ulang server). Bawa konteks baru yang hanya
			// membawa tenant; tanpa itu UPDATE ini gagal tertutup (dan galatnya dibuang di bawah).
			bg, _ := tenant.Detached(c)
			go updateDeviceMetadata(bg, db, session.Id, incoming)
		}

		c.Next()
	}
}

// updateDeviceMetadata menyimpan metadata device (versi aplikasi/OS/IP) ke master_branch_pos_session. Dipanggil sebagai goroutine dengan konteks
// terlepas yang membawa tenant (tenant.Detached); galat sengaja dibuang: metadata hanya pelengkap monitoring dan tidak boleh menggagalkan request.
func updateDeviceMetadata(ctx context.Context, db *bun.DB, id int64, meta sessiontracker.Metadata) {
	_, _ = db.NewUpdate().Table("master_branch_pos_session").
		Set("app_version = ?", meta.AppVersion).
		Set("os_version = ?", meta.OSVersion).
		Set("ip_address = ?", meta.IPAddress).
		Where("id = ?", id).
		Exec(ctx)
}
