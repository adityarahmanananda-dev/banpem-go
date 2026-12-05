package server

import (
	"context"
	"log"
	"net/http"

	"ebku/internal/store"
)

type dashboardStat struct {
	ID              int64
	Nama            string
	NamaSekolah     string
	NamaRekening    string
	NomorRekening   string
	Bank            string
	Nominal         *int64
	SaldoAwal       int64
	TotalTurun      int64
	TotalDebit      int64
	TotalKredit     int64
	SaldoBKU        int64
	InvoiceCount    int64
	TotalBelanja    int64
	TotalPajak      int64
	TotalSetorPajak int64
	PajakBelumSetor int64
	JasaGiro        int64
	SaldoBank       int64
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bantuanID := int64(atoi0(r.URL.Query().Get("bantuan_id")))
	bantuanList, err := s.Store.ListBantuan(ctx)
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	selectedBantuanName := ""
	if bantuanID > 0 {
		found := false
		for _, b := range bantuanList {
			if b.ID == bantuanID {
				found = true
				selectedBantuanName = b.Nama
				break
			}
		}
		if !found {
			bantuanID = 0
		}
	}
	// Saldo dihitung ulang dari mutasi (bukan kolom saldo tersimpan) agar sama
	// persis dengan Buku Kas Umum / Buku Kas Bank. Basis saldo real adalah total
	// seluruh pencairan (semua tahap), fallback ke saldo awal bila belum ada
	// pencairan.
	rows, err := s.Store.Pool.Query(ctx, `SELECT b.id, b.nama, b.nama_sekolah, b.nama_rekening, b.nomor_rekening, b.bank, b.nominal,
		COALESCE(sa.saldo_awal,0) AS saldo_awal,
		COALESCE(pc.total,0) AS total_turun,
		COALESCE(ls.debit,0) AS total_debit,
		COALESCE(ls.kredit,0) AS total_kredit,
		(CASE WHEN COALESCE(pc.total,0) > 0 THEN COALESCE(pc.total,0) ELSE COALESCE(sa.saldo_awal,0) END)
			- COALESCE(ls.debit,0) + COALESCE(ls.kredit,0) AS saldo_bku,
		COALESCE(i.cnt,0) AS invoice_count,
		COALESCE(i.total,0) AS total_belanja,
		COALESCE(ip.total,0) AS total_pajak,
		COALESCE(sp.total,0) AS total_setor_pajak,
		COALESCE(jg.total,0) AS jasa_giro,
		(CASE WHEN COALESCE(pc.total,0) > 0 THEN COALESCE(pc.total,0) ELSE COALESCE(sa.saldo_awal,0) END)
			- COALESCE(bs.debit,0) + COALESCE(bs.kredit,0)
			- GREATEST(COALESCE(ip.total,0) - COALESCE(sp.total,0), 0) AS saldo_bank
		FROM bantuan b
		LEFT JOIN saldo_awal sa ON sa.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, SUM(nominal) total FROM pencairan_hibah GROUP BY bantuan_id) pc ON pc.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, SUM(debit) debit, SUM(kredit) kredit FROM trx_ledger GROUP BY bantuan_id) ls ON ls.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, SUM(debit) debit, SUM(kredit) kredit FROM trx_bank_ledger GROUP BY bantuan_id) bs ON bs.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, SUM(debit) total FROM trx_ledger WHERE jenis_transaksi='setor_pajak' GROUP BY bantuan_id) sp ON sp.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, COUNT(*) cnt, SUM(bruto) total FROM trx_invoice GROUP BY bantuan_id) i ON i.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, SUM(nilai_ppn)+SUM(nilai_pph) total FROM trx_invoice GROUP BY bantuan_id) ip ON ip.bantuan_id=b.id
		LEFT JOIN (SELECT bantuan_id, SUM(nominal) total FROM jasa_giro GROUP BY bantuan_id) jg ON jg.bantuan_id=b.id
		WHERE ($1 = 0 OR b.id = $1)
		ORDER BY b.id`, bantuanID)
	if err != nil {
		s.fail(w, r, err, "/")
		return
	}
	defer rows.Close()
	var stats []dashboardStat
	for rows.Next() {
		var st dashboardStat
		if err := rows.Scan(&st.ID, &st.Nama, &st.NamaSekolah, &st.NamaRekening, &st.NomorRekening, &st.Bank, &st.Nominal,
			&st.SaldoAwal, &st.TotalTurun, &st.TotalDebit, &st.TotalKredit, &st.SaldoBKU,
			&st.InvoiceCount, &st.TotalBelanja, &st.TotalPajak, &st.TotalSetorPajak, &st.JasaGiro, &st.SaldoBank); err != nil {
			s.fail(w, r, err, "/")
			return
		}
		st.PajakBelumSetor = st.TotalPajak - st.TotalSetorPajak
		if st.PajakBelumSetor < 0 {
			st.PajakBelumSetor = 0
		}
		stats = append(stats, st)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, r, err, "/")
		return
	}
	ft, fm := s.getFlash(w, r)
	var totalNominal, totalTurun, totalRealisasi, totalSaldoBKU, totalSaldoBank int64
	for _, st := range stats {
		if st.Nominal != nil {
			totalNominal += *st.Nominal
		}
		totalTurun += st.TotalTurun
		totalRealisasi += st.TotalBelanja
		totalSaldoBKU += st.SaldoBKU
		totalSaldoBank += st.SaldoBank
	}
	monthly, err := s.Store.MonthlyBelanja(r.Context(), bantuanID, 12)
	if err != nil {
		log.Printf("dashboard monthly: %v", err)
	}
	var maxMonthly int64
	for _, m := range monthly {
		if m.Total > maxMonthly {
			maxMonthly = m.Total
		}
	}
	pajak, err := s.Store.RekapPajakDashboard(ctx, bantuanID)
	if err != nil {
		log.Printf("dashboard pajak: %v", err)
	}
	data := struct {
		baseView
		Stats               []dashboardStat
		Monthly             []store.MonthlyBelanja
		MaxMonthly          int64
		TotalNominal        int64
		TotalTurun          int64
		TotalRealisasi      int64
		TotalSaldoBKU       int64
		TotalSaldoBank      int64
		Pajak               store.PajakRekap
		BantuanOptions      []store.Bantuan
		SelectedBantuanID   int64
		SelectedBantuanName string
	}{
		baseView:            baseView{Title: "Dashboard", Active: "dashboard", FlashType: ft, FlashMsg: fm, Q: map[string]string{}},
		Stats:               stats,
		Monthly:             monthly,
		MaxMonthly:          maxMonthly,
		TotalNominal:        totalNominal,
		TotalTurun:          totalTurun,
		TotalRealisasi:      totalRealisasi,
		TotalSaldoBKU:       totalSaldoBKU,
		TotalSaldoBank:      totalSaldoBank,
		Pajak:               pajak,
		BantuanOptions:      bantuanList,
		SelectedBantuanID:   bantuanID,
		SelectedBantuanName: selectedBantuanName,
	}
	s.render(w, r, "dashboard.html", data)
}

// summary menghitung angka ringkas untuk sidebar sebuah bantuan.
func (s *Server) summary(ctx context.Context, id int64, b *store.Bantuan) *bantuanSummary {
	sm := &bantuanSummary{Bantuan: b}
	if b == nil {
		return sm
	}
	st, _ := s.Store.GetSaldoAwal(ctx, id)
	if st != nil {
		sm.SaldoAwal = st.Saldo
	}
	sm.TotalTurun = s.Store.TotalTurun(ctx, id)
	sm.JasaGiro = s.Store.TotalJasaGiro(ctx, id)
	var bankDebit, bankKredit, setorPajak int64
	_ = s.Store.Pool.QueryRow(ctx, `SELECT
		(SELECT COALESCE(SUM(debit),0) FROM trx_ledger WHERE bantuan_id=$1),
		(SELECT COALESCE(SUM(kredit),0) FROM trx_ledger WHERE bantuan_id=$1),
		(SELECT COALESCE(SUM(debit),0) FROM trx_bank_ledger WHERE bantuan_id=$1),
		(SELECT COALESCE(SUM(kredit),0) FROM trx_bank_ledger WHERE bantuan_id=$1),
		(SELECT COUNT(*) FROM trx_invoice WHERE bantuan_id=$1),
		(SELECT COALESCE(SUM(bruto),0) FROM trx_invoice WHERE bantuan_id=$1),
		(SELECT COALESCE(SUM(nilai_ppn),0)+COALESCE(SUM(nilai_pph),0) FROM trx_invoice WHERE bantuan_id=$1),
		(SELECT COALESCE(SUM(debit),0) FROM trx_ledger WHERE bantuan_id=$1 AND jenis_transaksi='setor_pajak')`,
		id).Scan(&sm.TotalDebit, &sm.TotalKredit, &bankDebit, &bankKredit, &sm.InvoiceCount, &sm.TotalBelanja, &sm.TotalPajak, &setorPajak)
	// Saldo real dihitung ulang dari mutasi, sama seperti halaman BKU/Bank.
	base := sm.TotalTurun
	if base <= 0 {
		base = sm.SaldoAwal
	}
	pajakBelum := sm.TotalPajak - setorPajak
	if pajakBelum < 0 {
		pajakBelum = 0
	}
	sm.SaldoBKU = base - sm.TotalDebit + sm.TotalKredit
	sm.SaldoBank = base - bankDebit + bankKredit - pajakBelum
	_ = s.Store.Pool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM kegiatan WHERE bantuan_id=$1),
		(SELECT COUNT(*) FROM sub_kegiatan sk JOIN kegiatan k ON k.id=sk.kegiatan_id WHERE k.bantuan_id=$1),
		(SELECT COUNT(*) FROM komponen ko JOIN sub_kegiatan sk ON sk.id=ko.sub_kegiatan_id JOIN kegiatan k ON k.id=sk.kegiatan_id WHERE k.bantuan_id=$1)`,
		id).Scan(&sm.KegiatanCount, &sm.SubKegiatanCount, &sm.KomponenCount)
	return sm
}
