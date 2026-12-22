package store

import (
	"context"
	"strings"
	"time"
)

// SetorSisaDana adalah satu transaksi penyetoran sisa dana hibah.
type SetorSisaDana struct {
	ID           int64
	BantuanID    int64
	Tanggal      *time.Time
	NTBN         string
	NTPN         string
	Uraian       string
	Nominal      int64
	BkuLedgerID  *int64
	BankLedgerID *int64
	CreatedAt    time.Time
}

// SetorSisaDanaInput adalah data form setor sisa dana.
type SetorSisaDanaInput struct {
	BantuanID int64
	Tanggal   time.Time
	NTBN      string
	NTPN      string
	Uraian    string
	Nominal   int64
}

func normalizeSetorSisaDanaInput(in SetorSisaDanaInput) (SetorSisaDanaInput, error) {
	if in.Nominal <= 0 || in.Tanggal.IsZero() {
		return in, ErrInvalidInput
	}
	in.NTBN = strings.TrimSpace(in.NTBN)
	in.NTPN = strings.TrimSpace(in.NTPN)
	in.Uraian = strings.TrimSpace(in.Uraian)
	if in.Uraian == "" {
		in.Uraian = "Setoran Sisa Dana"
	}
	return in, nil
}

// CreateSetorSisaDana membuat entri BKU dan Bank 'setor_sisa_dana' beserta
// data setor sisa dana.
func (s *Store) CreateSetorSisaDana(ctx context.Context, in SetorSisaDanaInput) (int64, error) {
	in, err := normalizeSetorSisaDanaInput(in)
	if err != nil {
		return 0, err
	}
	var sid int64
	err = s.WithBantuanTx(ctx, in.BantuanID, func(tx Tx) error {
		tgl := in.Tanggal
		nomorBukti := nomorBuktiSetor(in.NTBN, in.NTPN)
		bkuID, err := AppendBKULedger(ctx, tx, LedgerEntry{
			BantuanID: in.BantuanID, Tanggal: &tgl, NomorBukti: nomorBukti, Uraian: in.Uraian,
			Debit: in.Nominal, Kredit: 0, JenisTransaksi: "setor_sisa_dana",
		})
		if err != nil {
			return err
		}
		bankID, err := AppendBankLedger(ctx, tx, LedgerEntry{
			BantuanID: in.BantuanID, Tanggal: &tgl, NomorBukti: nomorBukti, Uraian: in.Uraian,
			Debit: in.Nominal, Kredit: 0, JenisTransaksi: "setor_sisa_dana",
		})
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO setor_sisa_dana
			(bantuan_id, tanggal, ntbn, ntpn, uraian, nominal, bku_ledger_id, bank_ledger_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
			in.BantuanID, in.Tanggal, in.NTBN, in.NTPN, in.Uraian, in.Nominal, bkuID, bankID).Scan(&sid)
	})
	return sid, err
}

// ListSetorSisaDana menampilkan seluruh setoran sisa dana milik bantuan.
func (s *Store) ListSetorSisaDana(ctx context.Context, bantuanID int64) ([]SetorSisaDana, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, bantuan_id, tanggal, ntbn, ntpn, uraian, nominal,
		bku_ledger_id, bank_ledger_id, created_at
		FROM setor_sisa_dana WHERE bantuan_id=$1 ORDER BY tanggal, id`, bantuanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SetorSisaDana
	for rows.Next() {
		var x SetorSisaDana
		if err := rows.Scan(&x.ID, &x.BantuanID, &x.Tanggal, &x.NTBN, &x.NTPN, &x.Uraian,
			&x.Nominal, &x.BkuLedgerID, &x.BankLedgerID, &x.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// GetSetorSisaDana mengambil satu data setor sisa dana.
func (s *Store) GetSetorSisaDana(ctx context.Context, bantuanID, id int64) (SetorSisaDana, error) {
	var x SetorSisaDana
	err := s.Pool.QueryRow(ctx, `SELECT id, bantuan_id, tanggal, ntbn, ntpn, uraian, nominal,
		bku_ledger_id, bank_ledger_id, created_at
		FROM setor_sisa_dana WHERE id=$1 AND bantuan_id=$2`, id, bantuanID).Scan(
		&x.ID, &x.BantuanID, &x.Tanggal, &x.NTBN, &x.NTPN, &x.Uraian,
		&x.Nominal, &x.BkuLedgerID, &x.BankLedgerID, &x.CreatedAt)
	if err != nil {
		return SetorSisaDana{}, ErrNotFound
	}
	return x, nil
}

// TotalSetorSisaDana menjumlahkan nominal setor sisa dana.
func (s *Store) TotalSetorSisaDana(ctx context.Context, bantuanID int64) int64 {
	var v int64
	err := s.Pool.QueryRow(ctx, `SELECT COALESCE(SUM(nominal),0) FROM setor_sisa_dana WHERE bantuan_id=$1`, bantuanID).Scan(&v)
	if err != nil {
		return 0
	}
	return v
}

// UpdateSetorSisaDana memperbarui data setor sisa dana dan entri BKU/Bank terkait.
func (s *Store) UpdateSetorSisaDana(ctx context.Context, bantuanID, sid int64, in SetorSisaDanaInput) error {
	in, err := normalizeSetorSisaDanaInput(in)
	if err != nil {
		return err
	}
	return s.WithBantuanTx(ctx, bantuanID, func(tx Tx) error {
		var bkuID, bankID *int64
		if err := tx.QueryRow(ctx, `SELECT bku_ledger_id, bank_ledger_id
			FROM setor_sisa_dana WHERE id=$1 AND bantuan_id=$2`, sid, bantuanID).Scan(&bkuID, &bankID); err != nil {
			return ErrNotFound
		}
		tgl := in.Tanggal
		nomorBukti := nomorBuktiSetor(in.NTBN, in.NTPN)

		updateEntry := func(table string, id *int64) (*int64, error) {
			if id != nil {
				tag, err := tx.Exec(ctx, `UPDATE `+table+`
					SET tanggal=$1, nomor_bukti=$2, uraian=$3, debit=$4, kredit=0
					WHERE id=$5 AND bantuan_id=$6 AND jenis_transaksi='setor_sisa_dana'`,
					tgl, nomorBukti, in.Uraian, in.Nominal, *id, bantuanID)
				if err != nil {
					return nil, err
				}
				if tag.RowsAffected() > 0 {
					return id, nil
				}
			}
			e := LedgerEntry{
				BantuanID: bantuanID, Tanggal: &tgl, NomorBukti: nomorBukti, Uraian: in.Uraian,
				Debit: in.Nominal, Kredit: 0, JenisTransaksi: "setor_sisa_dana",
			}
			var newID int64
			var err error
			if table == "trx_bank_ledger" {
				newID, err = AppendBankLedger(ctx, tx, e)
			} else {
				newID, err = AppendBKULedger(ctx, tx, e)
			}
			if err != nil {
				return nil, err
			}
			return &newID, nil
		}

		newBku, err := updateEntry("trx_ledger", bkuID)
		if err != nil {
			return err
		}
		newBank, err := updateEntry("trx_bank_ledger", bankID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE setor_sisa_dana
			SET tanggal=$1, ntbn=$2, ntpn=$3, uraian=$4, nominal=$5, bku_ledger_id=$6, bank_ledger_id=$7
			WHERE id=$8 AND bantuan_id=$9`,
			in.Tanggal, in.NTBN, in.NTPN, in.Uraian, in.Nominal, newBku, newBank, sid, bantuanID); err != nil {
			return err
		}
		if err := RebuildLedger(ctx, tx, bantuanID, "bku"); err != nil {
			return err
		}
		return RebuildLedger(ctx, tx, bantuanID, "bank")
	})
}

// DeleteSetorSisaDana menghapus data setor sisa dana beserta entri BKU/Bank-nya.
func (s *Store) DeleteSetorSisaDana(ctx context.Context, bantuanID, sid int64) error {
	return s.WithBantuanTx(ctx, bantuanID, func(tx Tx) error {
		var bkuID, bankID *int64
		if err := tx.QueryRow(ctx, `SELECT bku_ledger_id, bank_ledger_id
			FROM setor_sisa_dana WHERE id=$1 AND bantuan_id=$2`, sid, bantuanID).Scan(&bkuID, &bankID); err != nil {
			return ErrNotFound
		}
		if bkuID != nil {
			if _, err := tx.Exec(ctx, `DELETE FROM trx_ledger
				WHERE id=$1 AND bantuan_id=$2 AND jenis_transaksi='setor_sisa_dana'`, *bkuID, bantuanID); err != nil {
				return err
			}
		}
		if bankID != nil {
			if _, err := tx.Exec(ctx, `DELETE FROM trx_bank_ledger
				WHERE id=$1 AND bantuan_id=$2 AND jenis_transaksi='setor_sisa_dana'`, *bankID, bantuanID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM setor_sisa_dana WHERE id=$1 AND bantuan_id=$2`, sid, bantuanID); err != nil {
			return err
		}
		if err := RebuildLedger(ctx, tx, bantuanID, "bku"); err != nil {
			return err
		}
		return RebuildLedger(ctx, tx, bantuanID, "bank")
	})
}
