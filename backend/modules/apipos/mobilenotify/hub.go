// Package mobilenotify: relay "ada order mobile baru" dari sudomobile ke worker POS
// (worker_mobile_customer) per branch, lewat WebSocket. sudomobile cuma nembak pg_notify()
// (fire-and-forget, gak nunggu siapa pun) -- sudobridge yang LISTEN (listener.go) & nerusin ke
// worker POS yang lagi konek buat branch itu (hub.go, handler.go). Disepakati 2026-08-26, lihat
// CATATAN INTERNAL.md sudomobile.
//
// Multi-tenant (2026-11-30): branch_id adalah id PER TENANT, jadi hub berkunci (tenant, branch_id). Berkunci branch_id saja membuat notifikasi
// order branch 5 tenant A sampai ke WebSocket branch 5 tenant B.
package mobilenotify

import (
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

// hubKey: identitas branch lintas tenant.
type hubKey struct {
	tenant   string
	branchID int
}

// Hub: registry koneksi WS AKTIF, dikelompokkan per (tenant, branch_id). 1 hub dipakai bareng oleh
// listener.go (nulis/broadcast) dan handler.go (daftar/bubar) -- makanya butuh mutex, 2-2nya
// jalan di goroutine beda.
type Hub struct {
	mu    sync.Mutex
	conns map[hubKey][]*websocket.Conn
}

func NewHub() *Hub {
	return &Hub{conns: make(map[hubKey][]*websocket.Conn)}
}

func newKey(tenant string, branchID int) hubKey {
	// Salin: tenant disimpan sebagai kunci map jangka panjang; jangan menyimpan string yang mungkin menunjuk ke buffer yang dipakai ulang.
	return hubKey{tenant: strings.Clone(tenant), branchID: branchID}
}

func (h *Hub) Register(tenant string, branchID int, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	k := newKey(tenant, branchID)
	h.conns[k] = append(h.conns[k], conn)
}

func (h *Hub) Unregister(tenant string, branchID int, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	k := newKey(tenant, branchID)
	list := h.conns[k]
	for i, c := range list {
		if c == conn {
			h.conns[k] = append(list[:i], list[i+1:]...)
			break
		}
	}
	if len(h.conns[k]) == 0 {
		delete(h.conns, k)
	}
}

// Broadcast: kirim message ke SEMUA koneksi yang lagi terdaftar buat (tenant, branchID) ini. Copy slice-nya
// dulu SEBELUM nulis ke koneksi (di luar lock) -- WriteMessage bisa lambat/blocking (network),
// gak boleh nahan lock hub selama itu (nge-block Register/Unregister dari goroutine lain).
func (h *Hub) Broadcast(tenant string, branchID int, message string) {
	h.mu.Lock()
	conns := append([]*websocket.Conn{}, h.conns[hubKey{tenant: tenant, branchID: branchID}]...)
	h.mu.Unlock()

	for _, c := range conns {
		_ = c.WriteMessage(websocket.TextMessage, []byte(message))
	}
}

// count: jumlah koneksi terdaftar untuk (tenant, branchID) (dipakai tes).
func (h *Hub) count(tenant string, branchID int) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.conns[hubKey{tenant: tenant, branchID: branchID}])
}
