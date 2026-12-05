package store

import (
	"context"
	"strings"
	"time"
)

// TaxValueForJenis mengambil nilai pajak suatu invoice untuk jenis pajak
// tertentu: PPN -> nilai_ppn; PPh 21 -> nilai_pph jika jenis_pph mengandung
// '21'; PPh 22 -> '22'; PPh 23 -> '23'.
func TaxValueForJenis(inv Invoice, jenis string) int64 {
	switch jenis {
	case "PPN":
		return inv.NilaiPPN
	case "PPh 21":
		if inv.JenisPPH != nil && strings.Contains(*inv.JenisPPH, "21") {
			return inv.NilaiPPH
		}
	case "PPh 22":
		if inv.JenisPPH != nil && strings.Contains(*inv.JenisPPH, "22") {
			return inv.NilaiPPH
		}
	case "PPh 23":
		if inv.JenisPPH != nil && strings.Contains(*inv.JenisPPH, "23") {
			return inv.NilaiPPH
		}
	case "PPh 4 Ayat 2":
		if inv.JenisPPH != nil && (strings.Contains(*inv.JenisPPH, "4 Ayat 2") || strings.Contains(*inv.JenisPPH, "4(2)")) {
			return inv.NilaiPPH
		}
	}
	return 0
}

// nomorBuktiSetor merangkai nomor bukti setor dari NTB dan NTPN. Nomor bukti
// ditampilkan dalam dua baris: "NTPN" lalu "=<nilai>" pada baris berikutnya
// (SVP NTPN di baris baru). NTB hanya dipakai bila NTPN kosong. Nilai NTB/NTPN
// tetap tersimpan di tabel REKAP_PAJAK sehingga tidak hilang saat diedit ulang.
func nomorBuktiSetor(ntbn, ntpn string) string {
	if ntpn != "" {
		return "NTPN\n=" + ntpn
	}
	if ntbn != "" {
		return "NTB\n=" + ntbn
	}
	return ""
}

// InferJenisPajak menyimpulkan jenis pajak dari uraian entri setor.
func InferJenisPajak(uraian string) string {
	u := strings.ToUpper(uraian)
	switch {
	case strings.Contains(u, "PPN"):
		return "PPN"
	case strings.Contains(u, "4 AYAT 2") || strings.Contains(u, "4(2)"):
		return "PPh 4 Ayat 2"
	case strings.Contains(u, "21"):
		return "PPh 21"
	case strings.Contains(u, "22"):
		return "PPh 22"
	case strings.Contains(u, "23"):
		return "PPh 23"
	}
	return "Pajak"
}

type SetorInput struct {
	BantuanID  int64
	JenisPajak string
	InvoiceIDs []int64
	Tanggal    time.Time
	NTBN       string
	NTPN       string
	Keterangan string
}

// ValidTaxJenis memastikan jenis pajak yang dipakai pada penyetoran dikenal.
func ValidTaxJenis(j string) bool {
	switch j {
	case "PPN", "PPh 21", "PPh 22", "PPh 23", "PPh 4 Ayat 2":
		return true
	}
	return false
}

// CreateSetorPajak membuat 1 entri BKU 'setor_pajak', N baris REKAP_PAJAK,
// dan 1 entri Bank 'setor_pajak'.

func (s *Store) CreateSetorPajak(ctx context.Context, in SetorInput) error {
	if !ValidTaxJenis(in.JenisPajak) {
		return ErrInvalidInput
	}
	return s.WithBantuanTx(ctx, in.BantuanID, func(tx Tx) error {
		var nominal int64
		var validIDs []int64
		seen := map[int64]bool{}
		for _, iid := range in.InvoiceIDs {
			if seen[iid] {
				continue
			}
			seen[iid] = true
			inv, err := getInvoiceQ(ctx, tx, iid)
			if err != nil {
				return err
			}
			if inv.BantuanID != in.BantuanID {
				return ErrInvalidInput
			}
			val := TaxValueForJenis(inv, in.JenisPajak)
			if val <= 0 {
				continue
			}
			var deposited bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(
				SELECT 1 FROM rekap_pajak
				WHERE invoice_id=$1 AND jenis_pajak=$2 AND setor_ledger_id IS NOT NULL)`,
				iid, in.JenisPajak).Scan(&deposited); err != nil {
				return err
			}
			if deposited {
				return ErrTaxAlreadyDeposited
			}
			validIDs = append(validIDs, iid)
			nominal += val
		}
		if nominal <= 0 {
			return ErrNoTaxValue
		}
		uraian := strings.TrimSpace(in.Keterangan)
		if uraian == "" {
			uraian = "Penyetoran " + in.JenisPajak
		}
		nomorBukti := nomorBuktiSetor(in.NTBN, in.NTPN)
		tgl := in.Tanggal
		ledgerID, err := AppendBKULedger(ctx, tx, LedgerEntry{
			BantuanID: in.BantuanID, Tanggal: &tgl, NomorBukti: nomorBukti, Uraian: uraian,
			Debit: nominal, Kredit: 0, JenisTransaksi: "setor_pajak",
		})
		if err != nil {
			return err
		}
		for _, iid := range validIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO rekap_pajak
				(bantuan_id, tanggal_posting, ntbn, ntpn, invoice_id, jasa_giro, setor_ledger_id, jenis_pajak)
				VALUES ($1,$2,$3,$4,$5,0,$6,$7)`,
				in.BantuanID, tgl, in.NTBN, in.NTPN, iid, ledgerID, in.JenisPajak); err != nil {
				return err
			}
		}
		_, err = AppendBankLedger(ctx, tx, LedgerEntry{
			BantuanID: in.BantuanID, Tanggal: &tgl, NomorBukti: nomorBukti, Uraian: uraian,
			Debit: nominal, Kredit: 0, JenisTransaksi: "setor_pajak",
		})
		return err
	})
}

var ErrNoTaxValue = errNoTaxValue()

func errNoTaxValue() error { return &storedError{"tidak ada nilai pajak untuk invoice yang dipilih"} }

type storedError struct{ msg string }

func (e *storedError) Error() string { return e.msg }

// UpdateSetorPajak mengedit entri setor: update ledger, rekap dihapus &
// diinsert ulang, dan entri bank terkait di-update.
func (s *Store) UpdateSetorPajak(ctx context.Context, bantuanID, setorID int64, in SetorInput) error {
	if !ValidTaxJenis(in.JenisPajak) {
		return ErrInvalidInput
	}
	return s.WithBantuanTx(ctx, bantuanID, func(tx Tx) error {
		var oldDebit int64
		var oldTanggal time.Time
		var oldUraian string
		err := tx.QueryRow(ctx, `SELECT tanggal, uraian, debit FROM trx_ledger
			WHERE id=$1 AND bantuan_id=$2 AND jenis_transaksi='setor_pajak'`,
			setorID, bantuanID).Scan(&oldTanggal, &oldUraian, &oldDebit)
		if err != nil {
			return ErrNotFound
		}
		oldJenis := in.JenisPajak
		var nominal int64
		var validIDs []int64
		seen := map[int64]bool{}
		for _, iid := range in.InvoiceIDs {
			if seen[iid] {
				continue
			}
			seen[iid] = true
			inv, err := getInvoiceQ(ctx, tx, iid)
			if err != nil {
				return err
			}
			if inv.BantuanID != bantuanID {
				return ErrInvalidInput
			}
			val := TaxValueForJenis(inv, oldJenis)
			if val <= 0 {
				continue
			}
			var deposited bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(
				SELECT 1 FROM rekap_pajak
				WHERE invoice_id=$1 AND jenis_pajak=$2 AND setor_ledger_id IS NOT NULL AND setor_ledger_id<>$3)`,
				iid, oldJenis, setorID).Scan(&deposited); err != nil {
				return err
			}
			if deposited {
				return ErrTaxAlreadyDeposited
			}
			validIDs = append(validIDs, iid)
			nominal += val
		}
		if nominal <= 0 {
			return ErrNoTaxValue
		}
		uraian := strings.TrimSpace(in.Keterangan)
		if uraian == "" {
			uraian = "Penyetoran " + oldJenis
		}
		nomorBukti := nomorBuktiSetor(in.NTBN, in.NTPN)
		tgl := in.Tanggal
		if _, err := tx.Exec(ctx, `UPDATE trx_ledger SET tanggal=$1, nomor_bukti=$2, uraian=$3, debit=$4, kredit=0 WHERE id=$5`,
			tgl, nomorBukti, uraian, nominal, setorID); err != nil {
			return err
		}
		if err := RebuildLedger(ctx, tx, bantuanID, "bku"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM rekap_pajak WHERE setor_ledger_id=$1`, setorID); err != nil {
			return err
		}
		for _, iid := range validIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO rekap_pajak
				(bantuan_id, tanggal_posting, ntbn, ntpn, invoice_id, jasa_giro, setor_ledger_id, jenis_pajak)
				VALUES ($1,$2,$3,$4,$5,0,$6,$7)`,
				bantuanID, tgl, in.NTBN, in.NTPN, iid, setorID, oldJenis); err != nil {
				return err
			}
		}
		var bankID int64
		err = tx.QueryRow(ctx, `SELECT id FROM trx_bank_ledger
			WHERE bantuan_id=$1 AND jenis_transaksi='setor_pajak' AND tanggal=$2 AND uraian=$3 AND debit=$4
			ORDER BY id LIMIT 1`, bantuanID, oldTanggal, oldUraian, oldDebit).Scan(&bankID)
		if err == nil {
			if _, err := tx.Exec(ctx, `UPDATE trx_bank_ledger SET tanggal=$1, nomor_bukti=$2, uraian=$3, debit=$4, kredit=0 WHERE id=$5`,
				tgl, nomorBukti, uraian, nominal, bankID); err != nil {
				return err
			}
		} else {
			// Pasangan bank tidak ditemukan (mis. data lama) -> buat baru agar
			// entri setor pajak tetap ada di kedua buku.
			if _, err := AppendBankLedger(ctx, tx, LedgerEntry{
				BantuanID: bantuanID, Tanggal: &tgl, NomorBukti: nomorBukti, Uraian: uraian,
				Debit: nominal, Kredit: 0, JenisTransaksi: "setor_pajak",
			}); err != nil {
				return err
			}
		}
		return RebuildLedger(ctx, tx, bantuanID, "bank")
	})
}

// DeleteSetorPajak menghapus entri BKU, rekap pajak, dan entri bank setor.
func (s *Store) DeleteSetorPajak(ctx context.Context, bantuanID, setorID int64) error {
	return s.WithBantuanTx(ctx, bantuanID, func(tx Tx) error {
		var oldTanggal time.Time
		var oldUraian string
		var oldDebit int64
		err := tx.QueryRow(ctx, `SELECT tanggal, uraian, debit FROM trx_ledger
			WHERE id=$1 AND bantuan_id=$2 AND jenis_transaksi='setor_pajak'`,
			setorID, bantuanID).Scan(&oldTanggal, &oldUraian, &oldDebit)
		if err != nil {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx, `DELETE FROM rekap_pajak WHERE setor_ledger_id=$1`, setorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM trx_ledger WHERE id=$1`, setorID); err != nil {
			return err
		}
		if err := RebuildLedger(ctx, tx, bantuanID, "bku"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM trx_bank_ledger
			WHERE bantuan_id=$1 AND jenis_transaksi='setor_pajak' AND tanggal=$2 AND uraian=$3 AND debit=$4`,
			bantuanID, oldTanggal, oldUraian, oldDebit); err != nil {
			return err
		}
		return RebuildLedger(ctx, tx, bantuanID, "bank")
	})
}

// ListSetorJenisPerInvoice mengembalikan peta invoice_id -> daftar jenis pajak
// yang sudah disetor (untuk deteksi "sudah disetor" di form setor). Jika
// excludeSetorID > 0, entri setor tersebut dikecualikan (dipakai saat edit agar
// tagihan milik setor yang sedang diedit tidak ikut di-disable).
func (s *Store) ListSetorJenisPerInvoice(ctx context.Context, bantuanID, excludeSetorID int64) (map[int64][]string, error) {
	rows, err := s.Pool.Query(ctx, `SELECT rp.invoice_id, rp.jenis_pajak, l.uraian
		FROM rekap_pajak rp JOIN trx_ledger l ON l.id = rp.setor_ledger_id
		WHERE rp.bantuan_id=$1 AND rp.invoice_id IS NOT NULL AND rp.setor_ledger_id IS NOT NULL
		  AND ($2 = 0 OR rp.setor_ledger_id <> $2)`, bantuanID, excludeSetorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]string{}
	for rows.Next() {
		var iid int64
		var jenis, uraian string
		if err := rows.Scan(&iid, &jenis, &uraian); err != nil {
			return nil, err
		}
		// Utamakan kolom jenis_pajak (data baru); uraian hanya cadangan untuk
		// baris lama yang kolomnya kosong.
		j := jenis
		if j == "" {
			j = InferJenisPajak(uraian)
		}
		found := false
		for _, x := range out[iid] {
			if x == j {
				found = true
				break
			}
		}
		if !found {
			out[iid] = append(out[iid], j)
		}
	}
	return out, rows.Err()
}

// ListSetorEntries menampilkan entri TRX_LEDGER 'setor_pajak'.
func (s *Store) ListSetorEntries(ctx context.Context, bantuanID int64) ([]Ledger, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, bantuan_id, nomor, tanggal, nomor_bukti, uraian, debit, kredit, saldo, invoice_id, jenis_transaksi, nomor_bupot
		FROM trx_ledger WHERE bantuan_id=$1 AND jenis_transaksi='setor_pajak' ORDER BY nomor, id`, bantuanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Ledger
	for rows.Next() {
		var e Ledger
		if err := rows.Scan(&e.ID, &e.BantuanID, &e.Nomor, &e.Tanggal, &e.NomorBukti, &e.Uraian, &e.Debit, &e.Kredit, &e.Saldo, &e.InvoiceID, &e.JenisTransaksi, &e.NomorBupot); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CreateJasaGiro menyimpan jasa giro + entri BKU 'jasa_giro' (debit = kredit,
// sehingga saldo tidak berubah karena jasa giro hanya numpang lewat).
func (s *Store) CreateJasaGiro(ctx context.Context, bantuanID int64, tanggal time.Time, nominal int64, uraian string) error {
	return s.WithBantuanTx(ctx, bantuanID, func(tx Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO jasa_giro (bantuan_id, tanggal, nominal, uraian) VALUES ($1,$2,$3,$4)`,
			bantuanID, tanggal, nominal, uraian); err != nil {
			return err
		}
		tgl := tanggal
		_, err := AppendBKULedger(ctx, tx, LedgerEntry{
			BantuanID: bantuanID, Tanggal: &tgl, NomorBukti: "", Uraian: uraian,
			Debit: nominal, Kredit: nominal, JenisTransaksi: "jasa_giro",
		})
		return err
	})
}

func (s *Store) ListJasaGiro(ctx context.Context, bantuanID int64) ([]JasaGiro, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, bantuan_id, tanggal, nominal, uraian FROM jasa_giro WHERE bantuan_id=$1 ORDER BY id`, bantuanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JasaGiro
	for rows.Next() {
		var j JasaGiro
		if err := rows.Scan(&j.ID, &j.BantuanID, &j.Tanggal, &j.Nominal, &j.Uraian); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// DeleteJasaGiro menghapus jasa giro beserta entri BKU 'jasa_giro' terkait.
func (s *Store) DeleteJasaGiro(ctx context.Context, bantuanID, jgID int64) error {
	return s.WithBantuanTx(ctx, bantuanID, func(tx Tx) error {
		var tanggal time.Time
		var nominal int64
		var uraian string
		err := tx.QueryRow(ctx, `SELECT tanggal, nominal, uraian FROM jasa_giro WHERE id=$1 AND bantuan_id=$2`,
			jgID, bantuanID).Scan(&tanggal, &nominal, &uraian)
		if err != nil {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx, `DELETE FROM jasa_giro WHERE id=$1`, jgID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `WITH d AS (
				SELECT id FROM trx_ledger
				WHERE bantuan_id=$1 AND jenis_transaksi='jasa_giro' AND tanggal=$2 AND kredit=$3 AND uraian=$4
				ORDER BY id DESC LIMIT 1
			) DELETE FROM trx_ledger WHERE id IN (SELECT id FROM d)`,
			bantuanID, tanggal, nominal, uraian); err != nil {
			return err
		}
		return RebuildLedger(ctx, tx, bantuanID, "bku")
	})
}

// PajakBelumSetorAsOf menghitung pajak yang belum disetor pada tanggal
// tertentu: pemungutan dari tagihan (nilai_ppn+nilai_pph) sampai tanggal itu
// dikurangi penyetoran (entri setor_pajak) sampai tanggal itu.
func (s *Store) PajakBelumSetorAsOf(ctx context.Context, bantuanID int64, tgl time.Time) int64 {
	var pemungutan, setor int64
	err := s.Pool.QueryRow(ctx, `SELECT
		(SELECT COALESCE(SUM(nilai_ppn),0)+COALESCE(SUM(nilai_pph),0) FROM trx_invoice WHERE bantuan_id=$1 AND tanggal<=$2),
		(SELECT COALESCE(SUM(debit),0) FROM trx_ledger WHERE bantuan_id=$1 AND jenis_transaksi='setor_pajak' AND tanggal<=$2)`,
		bantuanID, tgl).Scan(&pemungutan, &setor)
	if err != nil {
		return 0
	}
	return pemungutan - setor
}

// TotalSetorPajak menjumlahkan debit entri setor_pajak.
func (s *Store) TotalSetorPajak(ctx context.Context, bantuanID int64) int64 {
	var v int64
	err := s.Pool.QueryRow(ctx, `SELECT COALESCE(SUM(debit),0) FROM trx_ledger WHERE bantuan_id=$1 AND jenis_transaksi='setor_pajak'`, bantuanID).Scan(&v)
	if err != nil {
		return 0
	}
	return v
}

// TotalJasaGiro menjumlahkan nominal jasa giro.
func (s *Store) TotalJasaGiro(ctx context.Context, bantuanID int64) int64 {
	var v int64
	err := s.Pool.QueryRow(ctx, `SELECT COALESCE(SUM(nominal),0) FROM jasa_giro WHERE bantuan_id=$1`, bantuanID).Scan(&v)
	if err != nil {
		return 0
	}
	return v
}

// TotalPemungutan menjumlahkan total pajak semua tagihan (PPN + PPh).
func (s *Store) TotalPemungutan(ctx context.Context, bantuanID int64) int64 {
	var v int64
	err := s.Pool.QueryRow(ctx, `SELECT COALESCE(SUM(nilai_ppn),0) + COALESCE(SUM(nilai_pph),0) FROM trx_invoice WHERE bantuan_id=$1`, bantuanID).Scan(&v)
	if err != nil {
		return 0
	}
	return v
}

// TaxJenisList adalah urutan jenis pajak pada ringkasan pajak dashboard.
var TaxJenisList = []string{"PPN", "PPh 21", "PPh 22", "PPh 23", "PPh 4 Ayat 2"}

// PajakRingkas adalah ringkasan satu jenis pajak: kewajiban (harus disetor),
// realisasi penyetoran (sudah disetor), dan sisanya (belum disetor).
type PajakRingkas struct {
	Jenis      string
	HarusSetor int64
	SudahSetor int64
	BelumSetor int64
}

// PajakRekap adalah ringkasan pajak per jenis beserta totalnya.
type PajakRekap struct {
	Rows       []PajakRingkas
	HarusSetor int64
	SudahSetor int64
	BelumSetor int64
}

// pajakSetorRow adalah satu baris rekap_pajak yang sudah disetor, dipakai
// untuk menghitung realisasi penyetoran per jenis pajak.
type pajakSetorRow struct {
	Jenis   string
	Uraian  string
	Invoice Invoice
}

// hitungPajakRekap menghitung ringkasan pajak dari daftar tagihan dan baris
// penyetoran. Nilai diambil dari nilai pajak tiap tagihan (bukan nominal
// ledger) agar konsisten dengan Rekap Pajak.
func hitungPajakRekap(invoices []Invoice, setoran []pajakSetorRow) PajakRekap {
	idx := make(map[string]int, len(TaxJenisList))
	out := PajakRekap{Rows: make([]PajakRingkas, len(TaxJenisList))}
	for i, jenis := range TaxJenisList {
		out.Rows[i] = PajakRingkas{Jenis: jenis}
		idx[jenis] = i
	}
	for _, inv := range invoices {
		for i, jenis := range TaxJenisList {
			out.Rows[i].HarusSetor += TaxValueForJenis(inv, jenis)
		}
	}
	for _, s := range setoran {
		jenis := s.Jenis
		if jenis == "" {
			jenis = InferJenisPajak(s.Uraian)
		}
		i, ok := idx[jenis]
		if !ok {
			continue
		}
		out.Rows[i].SudahSetor += TaxValueForJenis(s.Invoice, jenis)
	}
	for i := range out.Rows {
		row := &out.Rows[i]
		row.BelumSetor = row.HarusSetor - row.SudahSetor
		if row.BelumSetor < 0 {
			row.BelumSetor = 0
		}
		out.HarusSetor += row.HarusSetor
		out.SudahSetor += row.SudahSetor
		out.BelumSetor += row.BelumSetor
	}
	return out
}

// RekapPajakDashboard menghitung data pajak yang harus disetor dan sudah
// disetor per jenis untuk dashboard. bantuanID=0 berarti semua bantuan.
func (s *Store) RekapPajakDashboard(ctx context.Context, bantuanID int64) (PajakRekap, error) {
	rows, err := s.Pool.Query(ctx, `SELECT nilai_ppn, nilai_pph, jenis_pph
		FROM trx_invoice WHERE ($1 = 0 OR bantuan_id = $1)`, bantuanID)
	if err != nil {
		return PajakRekap{}, err
	}
	var invoices []Invoice
	for rows.Next() {
		var inv Invoice
		if err := rows.Scan(&inv.NilaiPPN, &inv.NilaiPPH, &inv.JenisPPH); err != nil {
			rows.Close()
			return PajakRekap{}, err
		}
		invoices = append(invoices, inv)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return PajakRekap{}, err
	}
	rows.Close()

	rows, err = s.Pool.Query(ctx, `SELECT rp.jenis_pajak, COALESCE(l.uraian,''),
			COALESCE(i.nilai_ppn,0), COALESCE(i.nilai_pph,0), i.jenis_pph
		FROM rekap_pajak rp
		LEFT JOIN trx_invoice i ON i.id = rp.invoice_id
		LEFT JOIN trx_ledger l ON l.id = rp.setor_ledger_id
		WHERE rp.setor_ledger_id IS NOT NULL AND ($1 = 0 OR rp.bantuan_id = $1)`, bantuanID)
	if err != nil {
		return PajakRekap{}, err
	}
	defer rows.Close()
	var setoran []pajakSetorRow
	for rows.Next() {
		var r pajakSetorRow
		if err := rows.Scan(&r.Jenis, &r.Uraian, &r.Invoice.NilaiPPN, &r.Invoice.NilaiPPH, &r.Invoice.JenisPPH); err != nil {
			return PajakRekap{}, err
		}
		setoran = append(setoran, r)
	}
	if err := rows.Err(); err != nil {
		return PajakRekap{}, err
	}
	return hitungPajakRekap(invoices, setoran), nil
}
