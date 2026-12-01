package setup

import (
	"database/sql"
	"errors"
	"sudobridge/backend/config"
	"sudobridge/backend/tenant"
	"sudobridge/tester"
	"context"
	"testing"
)

func TestSetupService(t *testing.T) {

	testere := tester.New()
	defer func() {
		testere.Close()
	}()

	t.Run("Testing GetDataBranch()", func(t *testing.T) {
		// t.Log("============== testing GetDataBranch =============")
		setupservice := NewSetupService(config.DB)
		data, _, err := setupservice.CekLogin(tenant.WithContext(context.Background(), "sudo"), "user", "user")
		// "user tidak ditemukan" (sql.ErrNoRows) adalah hasil yang sah: tes ini membuktikan query CekLogin mencapai tabel di schema tenant (sebelum
		// multi-tenant, galatnya relation does not exist). User "user" tidak ada di DB dev; yang gagal harus galat lain.
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("======= ERROR TEST : %s", err)
			return
		}
		t.Log(data)
	})

}
