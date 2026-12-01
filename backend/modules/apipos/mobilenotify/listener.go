package mobilenotify

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"sudobridge/backend/tenant"

	"github.com/jackc/pgx/v5"
)

// RunListener: goroutine background, jalan SEKALI dari main.go (`go mobilenotify.RunListener(hub)`),
// hidup selama proses sudobridge hidup. Pakai koneksi RAW pgx TERPISAH dari config.DB (yang
// pool, buat query CRUD biasa) -- LISTEN butuh 1 koneksi yang dipegang TERUS, gak boleh
// dibalikin ke pool/dipinjem query lain (beda dari pola query biasa di codebase ini).
//
// Auto-reconnect: kalau koneksi putus (network/DB restart), loop luar bikin ulang koneksi +
// LISTEN lagi dari nol, jeda 5 detik biar gak spam retry.
func RunListener(hub *Hub) {
	dsn := "postgres://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASS") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME")

	for {
		if err := listenOnce(hub, dsn); err != nil {
			log.Println("mobilenotify: listener error, reconnect 5 detik lagi:", err)
		}
		time.Sleep(5 * time.Second)
	}
}

func listenOnce(hub *Hub, dsn string) error {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, "LISTEN mb_order_paid"); err != nil {
		return err
	}
	log.Println("mobilenotify: LISTEN mb_order_paid aktif")

	for {
		notification, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}

		tenantCode, branchID, orderNumber, ok := parsePayload(notification.Payload)
		if !ok {
			log.Println("mobilenotify: payload gak valid (format baru: tenant:branch_id:order_number), dilewatin:", notification.Payload)
			continue
		}

		log.Println("mobilenotify: notifikasi masuk -- tenant", tenantCode, "branch", branchID, "order", orderNumber)
		hub.Broadcast(tenantCode, branchID, orderNumber)
	}
}

// parsePayload: "{tenant}:{branch_id}:{order_number}" -- format multi-tenant (2026-11-30) yang HARUS ditulis sudomobile
// (finalizeSettledPayment() dan order_wallet_payment.go). Channel LISTEN berlaku se-database, jadi satu listener menerima notifikasi SEMUA tenant dan
// payload wajib memuat tenant; branch_id saja ambigu (id per tenant). order_number sendiri gak pernah ngandung ":" (format
// "NO"+branch_code+timestamp+random, lihat generators.go sudomobile), jadi SplitN 3 aman.
//
// Format lama "{branch_id}:{order_number}" (tanpa tenant) DITOLAK: tidak ada tenant cadangan. Selama sudomobile belum menulis format baru,
// notifikasi order mobile ke POS dibuang dengan log.
func parsePayload(payload string) (tenantCode string, branchID int, orderNumber string, ok bool) {
	parts := strings.SplitN(payload, ":", 3)
	if len(parts) != 3 {
		return "", 0, "", false
	}
	if !tenant.ValidCode(parts[0]) {
		return "", 0, "", false
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil || parts[2] == "" {
		return "", 0, "", false
	}
	return parts[0], id, parts[2], true
}
