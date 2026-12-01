package config

import (
	"context"
	"database/sql"
	"log"
	"os"

	"sudobridge/backend/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/extra/bundebug"
)

var DB *bun.DB

// InitDB membuka pool database. Jalur koneksi query HANYA di sini (wrapper tenant memasang search_path per koneksi dari context). Pengecualian yang
// disengaja: koneksi LISTEN di mobilenotify/listener.go (harus dipegang terus, tidak boleh dari pool; channel LISTEN berlaku se-database).
func InitDB() {
	dsn := "postgres://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASS") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME") + "?sslmode=disable"

	pgxCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("Error parse konfigurasi koneksi database : %v", err)
	}
	sqlDB := sql.OpenDB(&tenantConnector{inner: stdlib.GetConnector(*pgxCfg)})

	DB = bun.NewDB(sqlDB, pgdialect.New())

	if os.Getenv("APP_ENV") == "development" {
		DB.AddQueryHook(bundebug.NewQueryHook(bundebug.WithVerbose(true)))
	}

	// Daftar tenant (public.tenant). Gagal = aplikasi tidak boleh jalan: tanpa daftar ini tidak ada tenant yang bisa divalidasi.
	if err := tenant.InitRegistry(context.Background(), DB); err != nil {
		log.Fatalf("Gagal memuat daftar tenant : %v", err)
	}

	log.Println("database connected!")
}

func CloseDB() {
	if DB != nil {
		DB.Close()

		log.Println("DB Closed!")
	}
}
