package server

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"ebku/internal/store"
)

// ledgerRowsForVersi menyusun baris buku yang ditampilkan untuk versi aktif.
// Pada versi rencana (100%), baris tersimpan dipakai apa adanya sehingga saldo
// awal menampilkan nominal penuh di baris paling atas. Pada versi real, setiap
// pencairan menjadi entri kredit bertanggal (menggantikan baris saldo_awal)
// sehingga saldo berjalan mengikuti tanggal pencairan yang sebenarnya.
func ledgerRowsForVersi(rows []store.Ledger, vi versiInfo) []store.Ledger {
	if vi.Versi != "real" || len(vi.Pencairan) == 0 {
		return rows
	}

	bantuanID := int64(0)
	for _, r := range rows {
		if bantuanID == 0 {
			bantuanID = r.BantuanID
		}
	}
	if bantuanID == 0 {
		bantuanID = vi.Pencairan[0].BantuanID
	}

	// Pisahkan baris saldo_awal; di versi real baris itu diganti oleh rincian
	// pencairan yang bertanggal.
	rest := make([]store.Ledger, 0, len(rows))
	for _, r := range rows {
		if r.JenisTransaksi == "saldo_awal" {
			continue
		}
		rest = append(rest, r)
	}

	// Urutkan pencairan berdasarkan tanggal aktual.
	ps := make([]store.Pencairan, len(vi.Pencairan))
	copy(ps, vi.Pencairan)
	sort.SliceStable(ps, func(i, j int) bool {
		ti, tj := ps[i].Tanggal, ps[j].Tanggal
		if ti == nil || tj == nil {
			return ti != nil && tj == nil
		}
		if !ti.Equal(*tj) {
			return ti.Before(*tj)
		}
		if ps[i].Tahap != ps[j].Tahap {
			return ps[i].Tahap < ps[j].Tahap
		}
		return ps[i].ID < ps[j].ID
	})

	virtual := make([]store.Ledger, 0, len(ps))
	for i, p := range ps {
		uraian := strings.TrimSpace(p.Keterangan)
		if uraian == "" {
			uraian = fmt.Sprintf("Pencairan Tahap %d", i+1)
		}
		var tgl *time.Time
		if p.Tanggal != nil {
			t := *p.Tanggal
			tgl = &t
		}
		virtual = append(virtual, store.Ledger{
			ID:             -int64(i + 1),
			BantuanID:      bantuanID,
			Tanggal:        tgl,
			NomorBukti:     "",
			Uraian:         uraian,
			Debit:          0,
			Kredit:         p.Nominal,
			JenisTransaksi: "pencairan",
		})
	}
	if len(virtual) == 0 {
		return rows
	}

	// Pencairan pertama selalu menjadi baris paling atas (pengganti saldo
	// awal). Pencairan tahap berikutnya disisipkan sebelum transaksi pertama
	// yang tanggalnya >= tanggal pencairan, tanpa mengubah urutan transaksi.
	out := make([]store.Ledger, 0, len(rest)+len(virtual))
	out = append(out, virtual[0])
	others := virtual[1:]
	oi := 0
	for _, r := range rest {
		for oi < len(others) {
			p := others[oi]
			if p.Tanggal == nil {
				break
			}
			if r.Tanggal != nil && !r.Tanggal.Before(*p.Tanggal) {
				out = append(out, p)
				oi++
				continue
			}
			break
		}
		out = append(out, r)
	}
	out = append(out, others[oi:]...)

	for i := range out {
		out[i].Nomor = i + 1
	}
	return out
}
