package server

import (
	"testing"
	"time"

	"ebku/internal/store"
)

func d(y int, m time.Month, day int) *time.Time {
	t := time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	return &t
}

func TestLedgerRowsForVersiReal(t *testing.T) {
	rows := []store.Ledger{
		{ID: 1, BantuanID: 2, Nomor: 1, Tanggal: d(2026, time.April, 20), Uraian: "Saldo Awal", Saldo: 7000, JenisTransaksi: "saldo_awal"},
		{ID: 2, BantuanID: 2, Nomor: 2, Tanggal: d(2026, time.July, 24), Uraian: "Pembayaran A", Debit: 1000, Saldo: 6000, JenisTransaksi: "pembayaran"},
		{ID: 3, BantuanID: 2, Nomor: 3, Tanggal: d(2026, time.December, 7), Uraian: "Pembayaran B", Debit: 5000, Saldo: 1000, JenisTransaksi: "pembayaran"},
	}
	vi := versiInfo{
		Versi: "real",
		Base:  0,
		Pencairan: []store.Pencairan{
			{ID: 1, BantuanID: 2, Tahap: 1, Tanggal: d(2026, time.April, 20), Nominal: 7000, Keterangan: "Pencairan Tahap 1"},
			{ID: 2, BantuanID: 2, Tahap: 2, Tanggal: d(2026, time.November, 30), Nominal: 3000, Keterangan: "Pencairan Tahap 2"},
		},
	}

	got := ledgerRowsForVersi(rows, vi)
	if len(got) != 4 {
		t.Fatalf("jumlah baris = %d, want 4: %+v", len(got), got)
	}
	wantJenis := []string{"pencairan", "pembayaran", "pencairan", "pembayaran"}
	wantNomor := []int{1, 2, 3, 4}
	for i := range wantJenis {
		if got[i].JenisTransaksi != wantJenis[i] || got[i].Nomor != wantNomor[i] {
			t.Fatalf("baris %d = jenis %q nomor %d, want %q nomor %d",
				i, got[i].JenisTransaksi, got[i].Nomor, wantJenis[i], wantNomor[i])
		}
	}
	if got[0].Kredit != 7000 || got[2].Kredit != 3000 {
		t.Fatalf("kredit pencairan = %d, %d; want 7000, 3000", got[0].Kredit, got[2].Kredit)
	}
	if got[2].Tanggal == nil || got[2].Tanggal.Month() != time.November {
		t.Fatalf("tanggal pencairan tahap 2 = %v, want November", got[2].Tanggal)
	}

	views := applyVersion(got, vi.Base)
	wantSaldo := []int64{7000, 6000, 9000, 4000}
	for i, w := range wantSaldo {
		if views[i].SaldoDisp != w {
			t.Fatalf("saldo baris %d = %d, want %d", i, views[i].SaldoDisp, w)
		}
	}
}

func TestLedgerRowsForVersiRencana(t *testing.T) {
	rows := []store.Ledger{
		{ID: 1, BantuanID: 2, Nomor: 1, Tanggal: d(2026, time.April, 20), Uraian: "Saldo Awal", Saldo: 7000, JenisTransaksi: "saldo_awal"},
		{ID: 2, BantuanID: 2, Nomor: 2, Tanggal: d(2026, time.July, 24), Uraian: "Pembayaran A", Debit: 1000, Saldo: 6000, JenisTransaksi: "pembayaran"},
	}
	vi := versiInfo{
		Versi: "rencana",
		Base:  10000,
		Pencairan: []store.Pencairan{
			{ID: 1, BantuanID: 2, Tahap: 1, Tanggal: d(2026, time.April, 20), Nominal: 7000},
			{ID: 2, BantuanID: 2, Tahap: 2, Tanggal: d(2026, time.November, 30), Nominal: 3000},
		},
	}

	got := ledgerRowsForVersi(rows, vi)
	if len(got) != 2 || got[0].JenisTransaksi != "saldo_awal" {
		t.Fatalf("versi rencana harus memakai baris tersimpan: %+v", got)
	}
	views := applyVersion(got, vi.Base)
	if views[0].KreditDisp != 0 || views[0].SaldoDisp != 10000 || views[1].SaldoDisp != 9000 {
		t.Fatalf("saldo rencana salah: %+v", views)
	}
}

func TestLedgerRowsSortByTanggalRencana(t *testing.T) {
	rows := []store.Ledger{
		{ID: 1, BantuanID: 2, Nomor: 1, Tanggal: d(2026, time.April, 20), Uraian: "Saldo Awal", JenisTransaksi: "saldo_awal"},
		{ID: 2, BantuanID: 2, Nomor: 2, Tanggal: d(2026, time.December, 7), Uraian: "Pembayaran B", Debit: 5000, JenisTransaksi: "pembayaran"},
		{ID: 3, BantuanID: 2, Nomor: 3, Tanggal: d(2026, time.July, 24), Uraian: "Pembayaran A", Debit: 1000, JenisTransaksi: "pembayaran"},
		{ID: 4, BantuanID: 2, Nomor: 4, Tanggal: d(2026, time.July, 27), Uraian: "Setor Pajak", Debit: 200, JenisTransaksi: "setor_pajak"},
		{ID: 5, BantuanID: 2, Nomor: 5, Tanggal: d(2026, time.July, 24), Uraian: "Pembayaran A2", Debit: 300, JenisTransaksi: "pembayaran"},
	}
	vi := versiInfo{Versi: "rencana", Base: 10000}
	got := ledgerRowsForVersi(rows, vi)
	wantUraian := []string{"Saldo Awal", "Pembayaran A", "Pembayaran A2", "Setor Pajak", "Pembayaran B"}
	if len(got) != len(wantUraian) {
		t.Fatalf("jumlah baris = %d, want %d", len(got), len(wantUraian))
	}
	for i, w := range wantUraian {
		if got[i].Uraian != w || got[i].Nomor != i+1 {
			t.Fatalf("baris %d = %q nomor %d, want %q nomor %d", i, got[i].Uraian, got[i].Nomor, w, i+1)
		}
	}
}

func TestLedgerRowsSortByTanggalReal(t *testing.T) {
	rows := []store.Ledger{
		{ID: 1, BantuanID: 2, Nomor: 1, Tanggal: d(2026, time.April, 20), Uraian: "Saldo Awal", JenisTransaksi: "saldo_awal"},
		{ID: 2, BantuanID: 2, Nomor: 2, Tanggal: d(2026, time.December, 7), Uraian: "Pembayaran B", Debit: 5000, JenisTransaksi: "pembayaran"},
		{ID: 3, BantuanID: 2, Nomor: 3, Tanggal: d(2026, time.July, 24), Uraian: "Pembayaran A", Debit: 1000, JenisTransaksi: "pembayaran"},
		{ID: 4, BantuanID: 2, Nomor: 4, Tanggal: d(2026, time.July, 27), Uraian: "Setor Pajak", Debit: 200, JenisTransaksi: "setor_pajak"},
	}
	vi := versiInfo{
		Versi: "real",
		Base:  0,
		Pencairan: []store.Pencairan{
			{ID: 1, BantuanID: 2, Tahap: 1, Tanggal: d(2026, time.April, 20), Nominal: 7000, Keterangan: "Cair 1"},
			{ID: 2, BantuanID: 2, Tahap: 2, Tanggal: d(2026, time.November, 30), Nominal: 3000, Keterangan: "Cair 2"},
		},
	}
	got := ledgerRowsForVersi(rows, vi)
	wantUraian := []string{"Cair 1", "Pembayaran A", "Setor Pajak", "Cair 2", "Pembayaran B"}
	if len(got) != len(wantUraian) {
		t.Fatalf("jumlah baris = %d, want %d", len(got), len(wantUraian))
	}
	for i, w := range wantUraian {
		if got[i].Uraian != w || got[i].Nomor != i+1 {
			t.Fatalf("baris %d = %q nomor %d, want %q nomor %d", i, got[i].Uraian, got[i].Nomor, w, i+1)
		}
	}
}

func TestLedgerRowsForVersiRealTanpaPencairan(t *testing.T) {
	rows := []store.Ledger{
		{ID: 1, BantuanID: 2, Nomor: 1, Tanggal: d(2026, time.April, 20), Uraian: "Saldo Awal", Saldo: 5000, JenisTransaksi: "saldo_awal"},
	}
	vi := versiInfo{Versi: "real", Base: 5000}
	got := ledgerRowsForVersi(rows, vi)
	if len(got) != 1 || got[0].JenisTransaksi != "saldo_awal" {
		t.Fatalf("tanpa pencairan harus tetap memakai saldo_awal: %+v", got)
	}
	views := applyVersion(got, vi.Base)
	if views[0].SaldoDisp != 5000 {
		t.Fatalf("saldo = %d, want 5000", views[0].SaldoDisp)
	}
}
