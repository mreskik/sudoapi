// Package sessiontracker -- state in-memory per session token POS (master_branch_pos_session),
// dipakai middleware.BranchTokenAuth tiap kali token lolos validasi. 2 hal disimpan beda cara:
//
//   - LastUsedAt -- SELALU in-memory, TIDAK PERNAH ditulis ke DB. Sengaja "hilang" (balik nil)
//     tiap sudobridge restart -- trade-off disetujui biar gak nambah 1 UPDATE query per
//     request cuma buat timestamp yang nilainya nyaris gak penting presisinya. Diekspos ke
//     sudocore2 lewat endpoint internal (lihat internal_handler.go).
//   - AppVersion/OSVersion/IPAddress -- metadata yang PERLU persisten (device beneran ganti
//     versi/lokasi, bukan angka yang terus jalan kayak timestamp), jadi tetap ditulis ke DB
//     (master_branch_pos_session), tapi di-THROTTLE lewat cache di sini -- UPDATE DB cuma
//     kejadian kalau nilainya beda dari yang udah diketahui, bukan tiap request.
//
// Multi-tenant (2026-11-30): id sesi (master_branch_pos_session.id) adalah urutan PER TENANT, jadi dua tenant bisa punya sesi dengan id yang sama.
// Semua state di sini WAJIB berkunci (tenant, id); berkunci id saja membuat dua tenant saling menimpa (last_used_at tertukar, dan UPDATE metadata satu
// tenant bisa dilewati karena cache menganggapnya sudah sama).
package sessiontracker

import (
	"strings"
	"sync"
	"time"
)

type Metadata struct {
	AppVersion string
	OSVersion  string
	IPAddress  string
}

// key: identitas sesi lintas tenant.
type key struct {
	tenant string
	id     int64
}

type tracker struct {
	mu       sync.RWMutex
	lastUsed map[key]time.Time
	lastMeta map[key]Metadata
}

var global = &tracker{
	lastUsed: make(map[key]time.Time),
	lastMeta: make(map[key]Metadata),
}

// TouchLastUsed -- catat "dipakai sekarang" buat sesi (tenant, id) ini. Dipanggil tiap request yang
// lolos BranchTokenAuth, murah (in-memory doang).
func TouchLastUsed(tenant string, sessionId int64) {
	// Salin: tenant bisa berasal dari string yang menunjuk ke buffer yang dipakai ulang; disimpan sebagai kunci map jangka panjang.
	k := key{tenant: strings.Clone(tenant), id: sessionId}
	global.mu.Lock()
	global.lastUsed[k] = time.Now()
	global.mu.Unlock()
}

// GetLastUsed -- buat dibaca endpoint internal (sudocore2 nanya lewat sini). nil kalau belum
// pernah dipakai sejak sudobridge ini nyala (termasuk sesaat setelah restart).
func GetLastUsed(tenant string, sessionId int64) *time.Time {
	global.mu.RLock()
	defer global.mu.RUnlock()
	t, ok := global.lastUsed[key{tenant: tenant, id: sessionId}]
	if !ok {
		return nil
	}
	return &t
}

// GetLastUsedBatch -- versi batch buat endpoint internal (List monitoring bisa punya banyak
// baris sekaligus, jangan sampai sudocore2 kudu panggil endpoint ini 1 per 1 row).
func GetLastUsedBatch(tenant string, sessionIds []int64) map[int64]*time.Time {
	global.mu.RLock()
	defer global.mu.RUnlock()
	result := make(map[int64]*time.Time, len(sessionIds))
	for _, id := range sessionIds {
		if t, ok := global.lastUsed[key{tenant: tenant, id: id}]; ok {
			tCopy := t
			result[id] = &tCopy
		} else {
			result[id] = nil
		}
	}
	return result
}

// ShouldUpdateMetadata -- bandingkan metadata baru vs cache terakhir yang diketahui. Balikin
// true (dan update cache-nya) kalau ADA yang beda -- caller baru UPDATE DB kalau true, jadi
// request yang metadata-nya gak berubah sama sekali gak nyentuh DB.
func ShouldUpdateMetadata(tenant string, sessionId int64, incoming Metadata) bool {
	k := key{tenant: strings.Clone(tenant), id: sessionId}
	global.mu.Lock()
	defer global.mu.Unlock()

	cached, ok := global.lastMeta[k]
	if ok && cached == incoming {
		return false
	}
	global.lastMeta[k] = Metadata{
		AppVersion: strings.Clone(incoming.AppVersion),
		OSVersion:  strings.Clone(incoming.OSVersion),
		IPAddress:  strings.Clone(incoming.IPAddress),
	}
	return true
}
