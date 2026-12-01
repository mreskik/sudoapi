package sessiontracker

import "testing"

// id sesi adalah urutan PER TENANT: dua tenant dengan id sesi yang sama TIDAK boleh saling menimpa.
func TestLastUsedIsPerTenant(t *testing.T) {
	TouchLastUsed("tsa1", 3)

	if GetLastUsed("tsa1", 3) == nil {
		t.Fatal("tsa1/3 seharusnya tercatat")
	}
	if GetLastUsed("tsb1", 3) != nil {
		t.Fatal("tsb1/3 TIDAK boleh ikut tercatat (id sama, tenant berbeda)")
	}

	batchA := GetLastUsedBatch("tsa1", []int64{3, 4})
	batchB := GetLastUsedBatch("tsb1", []int64{3, 4})
	if batchA[3] == nil || batchA[4] != nil {
		t.Fatalf("batch tsa1 salah: %v", batchA)
	}
	if batchB[3] != nil || batchB[4] != nil {
		t.Fatalf("batch tsb1 harus kosong: %v", batchB)
	}
}

// Cache metadata: UPDATE satu tenant tidak boleh dilewati hanya karena tenant lain sudah mengirim metadata yang sama untuk id yang sama.
func TestMetadataThrottleIsPerTenant(t *testing.T) {
	m := Metadata{AppVersion: "1.0", OSVersion: "win11", IPAddress: "10.0.0.1"}

	if !ShouldUpdateMetadata("tsc1", 9, m) {
		t.Fatal("pertama kali harus true")
	}
	if ShouldUpdateMetadata("tsc1", 9, m) {
		t.Fatal("metadata sama pada tenant+id yang sama harus false")
	}
	// tenant lain, id sama, metadata sama: HARUS true (bukan dilewati karena cache tenant lain)
	if !ShouldUpdateMetadata("tsd1", 9, m) {
		t.Fatal("tenant lain dengan id sama harus tetap memicu UPDATE (kolisi lintas tenant)")
	}
	// metadata berubah di tenant pertama: true
	m2 := m
	m2.AppVersion = "1.1"
	if !ShouldUpdateMetadata("tsc1", 9, m2) {
		t.Fatal("metadata berubah harus true")
	}
}
