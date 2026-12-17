package server

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"ebku/internal/store"
)

// ledgerRowsForVersi menyusun baris buku yang ditampilkan untuk versi aktif.
// Pada versi rencana (100%), baris saldo_awal tetap di paling atas dan seluruh
// baris lain diurutkan berdasarkan tanggal. Pada versi real, setiap pencairan
// menjadi entri kredit bertanggal (menggantikan baris saldo_awal) dan semua
// baris diurutkan berdasarkan tanggal pencairan/transaksi sebenarnya.
// Tanggal kosong diletakkan di akhir; tanggal yang sama mempertahankan urutan
// input awal.
func ledgerRowsForVersi(rows []store.Ledger, vi versiInfo) []store.Ledger {
	out := make([]store.Ledger, 0, len(rows)+len(vi.Pencairan))
	if vi.Versi == "real" && len(vi.Pencairan) > 0 {
		bantuanID := int64(0)
		for _, r := range rows {
			if r.BantuanID != 0 {
				bantuanID = r.BantuanID
				break
			}
		}
		if bantuanID == 0 {
			bantuanID = vi.Pencairan[0].BantuanID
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
			out = append(out, store.Ledger{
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
		// Baris saldo_awal diganti oleh rincian pencairan bertanggal.
		for _, r := range rows {
			if r.JenisTransaksi == "saldo_awal" {
				continue
			}
			out = append(out, r)
		}
		sort.SliceStable(out, func(i, j int) bool {
			return tanggalSebelum(out[i].Tanggal, out[j].Tanggal)
		})
	} else {
		// Saldo awal tetap di baris pertama; sisanya urut tanggal.
		saldoIdx := -1
		for i, r := range rows {
			if r.JenisTransaksi == "saldo_awal" {
				saldoIdx = i
				break
			}
		}
		if saldoIdx >= 0 {
			out = append(out, rows[saldoIdx])
			rest := make([]store.Ledger, 0, len(rows)-1)
			for i, r := range rows {
				if i != saldoIdx {
					rest = append(rest, r)
				}
			}
			sort.SliceStable(rest, func(i, j int) bool {
				return tanggalSebelum(rest[i].Tanggal, rest[j].Tanggal)
			})
			out = append(out, rest...)
		} else {
			out = append(out, rows...)
			sort.SliceStable(out, func(i, j int) bool {
				return tanggalSebelum(out[i].Tanggal, out[j].Tanggal)
			})
		}
	}

	for i := range out {
		out[i].Nomor = i + 1
	}
	return out
}

// tanggalSebelum membandingkan dua tanggal secara ascending; nil selalu di akhir.
func tanggalSebelum(a, b *time.Time) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	return a.Before(*b)
}
