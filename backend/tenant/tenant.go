// Package tenant: identitas tenant untuk multi-tenant per schema Postgres (search_path 1:1). Salinan yang disesuaikan untuk Gin dari
// sudocore2/backend/tenant (modul Go terpisah, belum ada kode bersama): aturan dan istilah di
// documentation/sudocore2/STANDAR/STANDAR_MULTI_TENANT_2026-11-30.md, audit sudobridge di
// documentation/sudobridge/PLANNING/PLANNING_AUDIT_MULTI_TENANT_SUDOBRIDGE.md.
//
// Tenant = kode 4 karakter (^[a-z][a-z0-9]{3}$) = nama schema = baris di public.tenant. Kode dibawa lewat context.Context; wrapper koneksi
// (config/tenant_connector.go) membacanya dan menjalankan SET search_path = <kode> saat koneksi diambil dari pool. TANPA tenant di context ->
// error eksplisit (gagal tertutup), TIDAK ada tenant cadangan.
//
// Perbedaan dengan sudocore2 (Fiber): di Gin, request memakai *gin.Context sebagai context.Context, dan gin.Context.Value hanya melayani kunci
// bertipe string KECUALI engine.ContextWithFallback = true (default false). Karena itu di Gin tenant disimpan di c.Keys lewat kunci string GinKey
// (SetGin), yang terbaca dari c.Value(GinKey) tanpa mengubah semantik pembatalan konteks request. Context biasa (mis. goroutine, tes) memakai
// WithContext.
package tenant

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// SystemSchema: schema bersama (daftar tenant). Hanya dipakai lewat WithSystem.
const SystemSchema = "public"

// GinKey: kunci string di c.Keys tempat kode tenant disimpan (dibaca gin.Context.Value tanpa ContextWithFallback).
const GinKey = "sudobridge.tenant"

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9]{3}$`)

// ErrNoTenant: context tidak membawa tenant.
var ErrNoTenant = errors.New("tenant tidak ada di context (request/proses ini belum membawa kode tenant)")

type ctxKey struct{}
type systemKey struct{}

// ValidCode: bentuk kode tenant yang sah. Ini juga pagar injeksi SQL: kode disambung langsung ke "SET search_path = <kode>" (SET tidak menerima
// parameter), jadi HANYA kode lolos pola ini yang boleh sampai sana.
func ValidCode(code string) bool { return codePattern.MatchString(code) }

// WithContext membawa kode tenant di context biasa (goroutine, tes). Kode tidak valid tidak ditolak di sini; ditolak oleh Resolve.
func WithContext(ctx context.Context, code string) context.Context {
	// Salin: jangan menyimpan string yang mungkin menunjuk ke buffer yang dipakai ulang.
	return context.WithValue(ctx, ctxKey{}, strings.Clone(code))
}

// WithSystem menandai context untuk akses schema bersama (public): membaca public.tenant. Jangan dipakai untuk data tenant.
func WithSystem(ctx context.Context) context.Context {
	return context.WithValue(ctx, systemKey{}, true)
}

// FromContext: kode tenant (bukan mode system) dari context biasa ATAU dari *gin.Context (kunci GinKey).
func FromContext(ctx context.Context) (string, bool) {
	if code, ok := ctx.Value(ctxKey{}).(string); ok && code != "" {
		return code, true
	}
	if code, ok := ctx.Value(GinKey).(string); ok && code != "" {
		return code, true
	}
	return "", false
}

// Resolve: schema yang harus dipasang di koneksi untuk ctx ini. WithSystem -> "public"; selain itu kode tenant yang valid; selain itu error.
func Resolve(ctx context.Context) (string, error) {
	if sys, _ := ctx.Value(systemKey{}).(bool); sys {
		return SystemSchema, nil
	}
	code, ok := FromContext(ctx)
	if !ok {
		return "", ErrNoTenant
	}
	if !ValidCode(code) {
		return "", fmt.Errorf("kode tenant %q tidak valid", code)
	}
	return code, nil
}

// SetGin memasang kode tenant di request Gin (c.Keys, kunci string GinKey), supaya terbaca dari c sebagai context.Context.
func SetGin(c *gin.Context, code string) {
	c.Set(GinKey, strings.Clone(code))
}

// Detached: context BARU yang hanya membawa tenant milik ctx (tanpa pembatalan/deadline/nilai lain dari request). Untuk pekerjaan yang hidup lebih
// lama dari request, mis. goroutine. *gin.Context tidak boleh dibawa ke goroutine (dipakai ulang oleh server setelah handler selesai).
func Detached(ctx context.Context) (context.Context, bool) {
	code, ok := FromContext(ctx)
	if !ok {
		return nil, false
	}
	return WithContext(context.Background(), code), true
}

// FromToken: kode tenant dari awalan token ("<kode>-<acak>", bagian sebelum "-" yang pertama). false bila tidak ada "-" atau awalannya bukan kode
// tenant yang valid (mis. token lama berformat UUID polos).
func FromToken(token string) (string, bool) {
	code, _, found := strings.Cut(token, "-")
	if !found || !ValidCode(code) {
		return "", false
	}
	return strings.Clone(code), true
}

// FromUsername: kode tenant = 4 karakter pertama username (huruf kecil). Sejalan dengan helpers.TenantCodeFromUsername.
func FromUsername(username string) (string, bool) {
	r := []rune(strings.ToLower(strings.TrimSpace(username)))
	if len(r) < 4 {
		return "", false
	}
	code := string(r[:4])
	if !ValidCode(code) {
		return "", false
	}
	return strings.Clone(code), true
}
