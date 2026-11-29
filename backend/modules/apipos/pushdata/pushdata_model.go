package pushdata

import (
	"time"

	"github.com/uptrace/bun"
)

// transaksi
type PosOrderModel struct {
	bun.BaseModel `bun:"table:pos_order"`

	OrderNumber   string  `bun:"order_number,pk" json:"order_number"`
	PaymentNumber *string `bun:"payment_number" json:"payment_number"`

	BranchID   int64 `bun:"branch_id" json:"branch_id"`
	TerminalID int32 `bun:"terminal_id" json:"terminal_id"`

	OrderName   string `bun:"order_name" json:"order_name"`
	OrderType   string `bun:"order_type" json:"order_type"`
	OrderSource string `bun:"order_source" json:"order_source"`

	TableSectionID *int32 `bun:"table_section_id" json:"table_section_id"`
	TableID        *int32 `bun:"table_id" json:"table_id"`

	TotalBatch *int32 `bun:"total_batch" json:"total_batch"`

	OrderDate time.Time `bun:"order_date" json:"order_date"`

	OrderQueue *int32 `bun:"order_queue" json:"order_queue"`

	OrderIn  *time.Time `bun:"order_in" json:"order_in"`
	OrderOut *time.Time `bun:"order_out" json:"order_out"`

	MemberID       *int32 `bun:"member_id" json:"member_id"`
	VisitPurposeID *int32 `bun:"visit_purpose_id" json:"visit_purpose_id"`

	Pax *int32 `bun:"pax" json:"pax"`

	Status string `bun:"status" json:"status"`

	WaiterName string `bun:"waiter_name" json:"waiter_name"`
	SenderName string `bun:"sender_name" json:"sender_name"`

	CustomerPhoneNumber *string `bun:"customer_phone_number" json:"customer_phone_number"`
	ChasierName         *string `bun:"chasier_name" json:"chasier_name"`

	DeliveryCost string `bun:"delivery_cost,type:numeric(20,2)" json:"delivery_cost"`
	OrderFee     string `bun:"order_fee,type:numeric(20,2)" json:"order_fee"`

	// TotalServiceCharge (migration 337, 2026-11-18) -- GANTI dari ServiceCharge/service_charge
	// (nama lama, ambigu bisa disalahartikan tax_id service charge). POS Laravin (posv1-laravel)
	// rename tr_order.service_charge->total_service_charge di tanggal yang sama, push JSON
	// key-nya sekarang "total_service_charge", BUKAN "service_charge" lagi -- field lama
	// DIHAPUS dari struct ini (bukan cuma rename tag) biar gak ada insert yang masih nulis ke
	// kolom lama. WAJIB selaras sama pos_model.go sudocore2 (tabel pos_order yang SAMA).
	TotalServiceCharge string `bun:"total_service_charge,type:numeric(20,2)" json:"total_service_charge"`

	// PlatformFee DIHAPUS (2026-11-18) -- kolom tr_order.platform_fee sudah dihapus total di
	// POS Laravel, gak pernah dikirim lagi. Kolom DB pos_order.platform_fee TETAP ADA (histori),
	// cuma struct ini gak nulis ke situ lagi.

	TotalItem *int64 `bun:"total_item" json:"total_item"`

	SubTotal      string `bun:"sub_total,type:numeric(20,2)" json:"sub_total"`
	TotalDiscount string `bun:"total_discount,type:numeric(20,2)" json:"total_discount"`
	TotalTax      string `bun:"total_tax,type:numeric(20,2)" json:"total_tax"`
	TotalBilling  string `bun:"total_billing,type:numeric(20,2)" json:"total_billing"`

	// RoundingAmount (migration 230 sudocore2, 2026-09-30) -- WAJIB selaras sama pos_model.go
	// sudocore2 (tabel pos_order yang SAMA) -- kalau field ketinggalan di salah satu sisi,
	// data ke-drop diam-diam pas ShouldBindJSON, sama kasus lama chasier_name/
	// customer_phone_number (lihat documentation/sudopos/posv1-laravel/DOKUMENTASI API/SYNC (lama)/SYNC PUSH.md posv1-laravel).
	RoundingAmount string `bun:"rounding_amount,type:numeric(20,2)" json:"rounding_amount"`

	// GrandTotal (migration 349 sudocore2, 2026-11-20) -- SUSULAN RoundingAmount di atas (kolom
	// baru di tr_order/pos_order, lihat migration 349) -- sama alasan/resiko WAJIB selaras sama
	// pos_model.go sudocore2, gap ini sempat kejadian beneran (grand_total ke-drop diam-diam
	// sampai ditemukan & diperbaiki, 2026-11-20).
	GrandTotal string `bun:"grand_total,type:numeric(20,2)" json:"grand_total"`

	FlagInclusiveTax *bool `bun:"flag_inclusive_tax" json:"flag_inclusive_tax"`

	CancelNotes *string    `bun:"cancel_notes" json:"cancel_notes"`
	CancelAt    *time.Time `bun:"cancel_at" json:"cancel_at"`
	CancelBy    *int32     `bun:"cancel_by" json:"cancel_by"`

	CancelPrintKe *int32 `bun:"cancel_print_ke" json:"cancel_print_ke"`

	VoidNotes *string    `bun:"void_notes" json:"void_notes"`
	VoidAt    *time.Time `bun:"void_at" json:"void_at"`
	VoidBy    *int32     `bun:"void_by" json:"void_by"`

	VoidPrintKe *int32 `bun:"void_print_ke" json:"void_print_ke"`

	PaymentAt *time.Time `bun:"payment_at" json:"payment_at"`
	PaymentBy *int32     `bun:"payment_by" json:"payment_by"`

	PrintKe *int32 `bun:"print_ke" json:"print_ke"`

	PaymentNotes *string `bun:"payment_notes" json:"payment_notes"`

	MovedAt *time.Time `bun:"moved_at" json:"moved_at"`
	MovedBy *int32     `bun:"moved_by" json:"moved_by"`

	CreatedAt *time.Time `bun:"created_at" json:"created_at"`
	CreatedBy *int32     `bun:"created_by" json:"created_by"`

	UpdatedAt *time.Time `bun:"updated_at" json:"updated_at"`
	UpdatedBy *int32     `bun:"updated_by" json:"updated_by"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`

	DayshiftULID *string `bun:"dayshift_ulid" json:"dayshift_ulid"`

	EndDayAt *time.Time `bun:"endday_at"`
	// company_id TIDAK disimpan lagi di pos_order (2026-11-29, rencana company_id -> branch): company diturunkan dari branch_id
	// (master_branch.company_id) saat dibaca.
}

type PosOrderDetailModel struct {
	bun.BaseModel `bun:"table:pos_order_detail"`

	ULID string `bun:"ulid,pk" json:"ulid"`

	OrderNumber string `bun:"order_number" json:"order_number"`

	PricelistDetailID int64 `bun:"pricelist_detail_id" json:"pricelist_detail_id"`
	MenuID            int64 `bun:"menu_id" json:"menu_id"`

	CategoryID    *int64 `bun:"category_id" json:"category_id"`
	SubcategoryID *int64 `bun:"subcategory_id" json:"subcategory_id"`

	Qty int64 `bun:"qty" json:"qty"`

	FlagInclusiveTax bool `bun:"flag_inclusive_tax" json:"flag_inclusive_tax"`

	PricePos string `bun:"price_pos,type:numeric(20,2)" json:"price_pos"`

	TaxID   *int64  `bun:"tax_id" json:"tax_id"`
	TaxType *string `bun:"tax_type" json:"tax_type"`

	TaxRate   string `bun:"tax_rate,type:numeric(20,2)" json:"tax_rate"`
	TaxAmount string `bun:"tax_amount,type:numeric(20,2)" json:"tax_amount"`

	PromoID         *int64 `bun:"promo_id" json:"promo_id"`
	IsFreeItemPromo bool   `bun:"is_free_item_promo" json:"is_free_item_promo"`

	DiscountPercent string `bun:"discount_percent,type:numeric(20,2)" json:"discount_percent"`
	DiscountAmount  string `bun:"discount_amount,type:numeric(20,2)" json:"discount_amount"`

	// NetPrice/Dpp (migration 338, 2026-11-18, net_dpp JADI MATI) -- POS Laravel nge-SWAP
	// makna 2 kolom dpp/net_dpp lama DI TANGGAL YANG SAMA: dpp LAMA = net price SEBELUM diskon
	// (sekarang kolom net_price BARU di sini), net_dpp LAMA = DPP SETELAH diskon (sekarang
	// yang dibaca dari kolom dpp EXISTING -- nama kolom SAMA, makna BERUBAH). net_dpp jadi
	// mati sejak migration ini (gak dikirim POS lagi, dibiarkan NULL buat baris baru) --
	// field Go NetDpp DIHAPUS dari struct biar gak ada insert yang masih nulis ke situ.
	// BREAKING POINT bertanggal -- lihat migration 338_*.sql buat detail lengkap. WAJIB
	// selaras sama pos_model.go sudocore2 (tabel pos_order_detail yang SAMA).
	NetPrice string `bun:"net_price,type:numeric(20,2)" json:"net_price"`
	Dpp      string `bun:"dpp,type:numeric(20,2)" json:"dpp"`

	// ServiceChargeId/ServiceChargeRate/ServiceChargeAmount (migration 338, 2026-11-18, BARU)
	// -- kolom baru tr_order_detail POS Laravel, formula CalculateLineItem() server-side.
	// ServiceChargeId nullable (item tanpa service charge, valid). JSON key snake_case --
	// POS Laravel serialize langsung dari nama kolom Eloquent apa adanya (tr_order_detail),
	// BUKAN camelCase (beda dari request body SaveOrder() yang emang camelCase). WAJIB
	// selaras sama pos_model.go sudocore2.
	ServiceChargeId     *int64 `bun:"service_charge_id" json:"service_charge_id"`
	ServiceChargeRate   string `bun:"service_charge_rate,type:numeric(20,2)" json:"service_charge_rate"`
	ServiceChargeAmount string `bun:"service_charge_amount,type:numeric(20,2)" json:"service_charge_amount"`

	Total string `bun:"total,type:numeric(20,2)" json:"total"`

	Notes *string `bun:"notes" json:"notes"`

	Batch int32 `bun:"batch" json:"batch"`

	DonePrint bool `bun:"done_print" json:"done_print"`

	PrintKe int32 `bun:"print_ke" json:"print_ke"`

	CancelNotes *string    `bun:"cancel_notes" json:"cancel_notes"`
	CancelAt    *time.Time `bun:"cancel_at" json:"cancel_at"`

	CreatedAt *time.Time `bun:"created_at" json:"created_at"`
	UpdatedAt *time.Time `bun:"updated_at" json:"updated_at"`

	CreatedBy *int64 `bun:"created_by" json:"created_by"`
	UpdatedBy *int64 `bun:"updated_by" json:"updated_by"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`
}

type PosOrderDetailPackageModel struct {
	bun.BaseModel `bun:"table:pos_order_detail_package"`

	ULID string `bun:"ulid,pk" json:"ulid"`

	TrOrderDetailULID string `bun:"tr_order_detail_ulid" json:"tr_order_detail_ulid"`

	MenuPackageID int64 `bun:"menu_package_id" json:"menu_package_id"`

	MenuID int64 `bun:"menu_id" json:"menu_id"`

	CategoryID    *int64 `bun:"category_id" json:"category_id"`
	SubcategoryID *int64 `bun:"subcategory_id" json:"subcategory_id"`

	Qty int64 `bun:"qty" json:"qty"`

	FlagInclusiveTax bool `bun:"flag_inclusive_tax" json:"flag_inclusive_tax"`

	PricePos string `bun:"price_pos,type:numeric(20,2)" json:"price_pos"`

	TaxID   *int64  `bun:"tax_id" json:"tax_id"`
	TaxType *string `bun:"tax_type" json:"tax_type"`

	TaxRate   string `bun:"tax_rate,type:numeric(20,2)" json:"tax_rate"`
	TaxAmount string `bun:"tax_amount,type:numeric(20,2)" json:"tax_amount"`

	PromoID *int64 `bun:"promo_id" json:"promo_id"`

	DiscountPercent string `bun:"discount_percent,type:numeric(20,2)" json:"discount_percent"`
	DiscountAmount  string `bun:"discount_amount,type:numeric(20,2)" json:"discount_amount"`

	// NetPrice/Dpp (migration 339, 2026-11-18, net_dpp JADI MATI) -- sama pola & alasan
	// persis PosOrderDetailModel di atas, lihat komentarnya.
	NetPrice string `bun:"net_price,type:numeric(20,2)" json:"net_price"`
	Dpp      string `bun:"dpp,type:numeric(20,2)" json:"dpp"`

	// ServiceChargeId/ServiceChargeRate/ServiceChargeAmount (migration 339, 2026-11-18, BARU)
	// -- sama pola & alasan persis PosOrderDetailModel di atas.
	ServiceChargeId     *int64 `bun:"service_charge_id" json:"service_charge_id"`
	ServiceChargeRate   string `bun:"service_charge_rate,type:numeric(20,2)" json:"service_charge_rate"`
	ServiceChargeAmount string `bun:"service_charge_amount,type:numeric(20,2)" json:"service_charge_amount"`

	Total string `bun:"total,type:numeric(20,2)" json:"total"`

	Notes string `bun:"notes" json:"notes"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`
}

type PosOrderPaymentModel struct {
	bun.BaseModel `bun:"table:pos_order_payment"`

	ULID string `bun:"ulid,pk" json:"ulid"`

	PaymentNumber string `bun:"payment_number" json:"payment_number"`

	PaymentMethodID int64 `bun:"payment_method_id" json:"payment_method_id"`

	PaymentAmount string `bun:"payment_amount,type:numeric(20,2)" json:"payment_amount"`

	// ChangeAmount: kembalian tunai (uang diterima - payment_amount), SELALU 0 buat method
	// non-cash. Disepakati 2026-08-31, lihat cmd/migration/137_*.sql (sudocore2) -- WAJIB
	// selaras sama pos_model.go di situ, dua-duanya nge-map ke tabel pos_order_payment yang
	// SAMA. Kalau field ini ketinggalan di sini, data-nya ke-drop diam-diam pas ShouldBindJSON
	// (ngabaikan field JSON yang gak dikenal struct-nya) -- sama kasus yang udah kejadian ke
	// chasier_name/customer_phone_number, lihat documentation/sudopos/posv1-laravel/DOKUMENTASI API/SYNC (lama)/SYNC PUSH.md di posv1-laravel.
	ChangeAmount string `bun:"change_amount,type:numeric(20,2)" json:"change_amount"`

	VoucherCode *string `bun:"voucher_code" json:"voucher_code"`

	// Info (migration 229 sudocore2, 2026-09-30) -- GANTI 4 kolom terpisah (card_number/
	// bank_name/account_name/verification_code) yang sebelumnya di sini, WAJIB selaras sama
	// pos_model.go sudocore2 (tabel pos_order_payment yang SAMA) -- kalau field ketinggalan
	// di salah satu sisi, data ke-drop diam-diam pas ShouldBindJSON, sama kasus lama
	// chasier_name/customer_phone_number (lihat documentation/sudopos/posv1-laravel/DOKUMENTASI API/SYNC (lama)/SYNC PUSH.md posv1-laravel).
	Info *string `bun:"info" json:"info"`

	// DeductMemberId (migration sudocore2 240 + POS Laravel 2026_10_01_000000, 2026-10-01) --
	// SNAPSHOT id member yang saldonya kepotong buat baris payment ini (method "Bayar pakai
	// Saldo"/wallet), NULL buat payment method lain. WAJIB selaras sama pos_model.go sudocore2
	// (tabel pos_order_payment yang SAMA) -- kalau field ketinggalan di salah satu sisi, data
	// ke-drop diam-diam pas ShouldBindJSON, sama kasus lama chasier_name/shift_number.
	DeductMemberId *int64 `bun:"deduct_member_id" json:"deduct_member_id"`

	// MdrAmount (migration sudocore2 242 + POS Laravel 2026_10_01_010000, 2026-10-01) --
	// SNAPSHOT nominal biaya MDR, dihitung di POS (PaymentServices::calculateMdrAmount()) saat
	// payment dibuat, CUMA informasi -- TIDAK ada jurnal/posting akuntansi yang nyentuh nilai
	// ini. WAJIB selaras sama pos_model.go sudocore2 (tabel pos_order_payment yang SAMA).
	MdrAmount string `bun:"mdr_amount,type:numeric(20,2)" json:"mdr_amount"`

	CreatedAt *time.Time `bun:"created_at" json:"created_at"`
	UpdatedAt *time.Time `bun:"updated_at" json:"updated_at"`

	CreatedBy *int64 `bun:"created_by" json:"created_by"`
	UpdatedBy *int64 `bun:"updated_by" json:"updated_by"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`
}

// dayshift
type PosDayShiftModel struct {
	bun.BaseModel `bun:"table:pos_dayshift"`

	ULID string `bun:"ulid,pk" json:"ulid"`

	BranchID int64 `bun:"branch_id" json:"branch_id"`

	DayinTime   *time.Time `bun:"dayin_time" json:"dayin_time"`
	DayinTotal  string     `bun:"dayin_total,type:numeric(20,2)" json:"dayin_total"`
	DayinUserID *int64     `bun:"dayin_user_id" json:"dayin_user_id"`

	SystemCashReceived *string `bun:"system_cash_received,type:numeric(20,2)" json:"system_cash_received"`

	DayoutTime   *time.Time `bun:"dayout_time" json:"dayout_time"`
	DayoutTotal  *string    `bun:"dayout_total,type:numeric(20,2)" json:"dayout_total"`
	DayoutUserID *int64     `bun:"dayout_user_id" json:"dayout_user_id"`

	DayoutNotes *string `bun:"dayout_notes" json:"dayout_notes"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`
}

type PosDayShiftDetailModel struct {
	bun.BaseModel `bun:"table:pos_dayshift_detail"`

	ULID         string     `bun:"ulid,pk" json:"ulid"`
	DayShiftULID string     `bun:"dayshift_ulid" json:"dayshift_ulid"`
	ShiftTime    time.Time  `bun:"shift_time" json:"shift_time"`
	ShiftNumber  int64      `bun:"shift_number" json:"shift_number"`
	ShiftUserID  int64      `bun:"shift_user_id" json:"shift_user_id"`
	SyncAt       *time.Time `bun:"sync_at" json:"sync_at"`
}

// PosRemoveItemBeforeSaveModel: audit trail item yang dihapus kasir dari cart lokal SEBELUM
// order pernah tersimpan (counterpart ERP dari tr_remove_item_before_save di POS, sudocore2
// migration 213/214). company_id TIDAK disimpan lagi (2026-11-29) -- company diturunkan dari
// BranchID (master_branch.company_id) saat dibaca.
type PosRemoveItemBeforeSaveModel struct {
	bun.BaseModel `bun:"table:pos_remove_item_before_save"`

	ULID string `bun:"ulid,pk" json:"ulid"`

	BranchID int64 `bun:"branch_id" json:"branch_id"`

	OrderNumber  *string `bun:"order_number" json:"order_number"`
	DayshiftULID *string `bun:"dayshift_ulid" json:"dayshift_ulid"`
	ItemConvID   *int64  `bun:"item_conv_id" json:"item_conv_id"`

	Qty int64 `bun:"qty" json:"qty"`

	CreatedAt *time.Time `bun:"created_at" json:"created_at"`
	CreatedBy *int64     `bun:"created_by" json:"created_by"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`
}

// PosRemoveItemBeforeSavePackageModel: sub-item package yang ikut lenyap bareng item HEAD-nya
// (counterpart ERP dari tr_remove_item_before_save_package). Gak punya company_id sendiri --
// sama pola kayak PosOrderDetailPackageModel, ikut header lewat TrRemoveItemBeforeSaveULID.
type PosRemoveItemBeforeSavePackageModel struct {
	bun.BaseModel `bun:"table:pos_remove_item_before_save_package"`

	ULID string `bun:"ulid,pk" json:"ulid"`

	TrRemoveItemBeforeSaveULID string `bun:"tr_remove_item_before_save_ulid" json:"tr_remove_item_before_save_ulid"`

	ItemConvID *int64 `bun:"item_conv_id" json:"item_conv_id"`
	Qty        int64  `bun:"qty" json:"qty"`

	SyncAt *time.Time `bun:"sync_at" json:"sync_at"`
}
