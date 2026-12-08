package store

import "testing"

func TestSameInvoiceTax(t *testing.T) {
	pph21 := "PPh 21"
	cases := []struct {
		name     string
		inv      Invoice
		ppn, pph int64
		jenis    string
		want     bool
	}{
		{"sama tanpa jenis pph", Invoice{NilaiPPN: 12000, NilaiPPH: 0}, 12000, 0, "", true},
		{"sama dengan jenis pph", Invoice{NilaiPPN: 0, NilaiPPH: 2500000, JenisPPH: &pph21}, 0, 2500000, "PPh 21", true},
		{"ppn berubah", Invoice{NilaiPPN: 12000, NilaiPPH: 0}, 11000, 0, "", false},
		{"pph berubah", Invoice{NilaiPPN: 0, NilaiPPH: 2500000, JenisPPH: &pph21}, 0, 2000000, "PPh 21", false},
		{"jenis pph berubah", Invoice{NilaiPPN: 0, NilaiPPH: 2500000, JenisPPH: &pph21}, 0, 2500000, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sameInvoiceTax(c.inv, c.ppn, c.pph, c.jenis); got != c.want {
				t.Fatalf("sameInvoiceTax() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestAdminFee(t *testing.T) {
	cases := []struct {
		name         string
		bankBantuan  string
		bankPenerima string
		jenis        string
		want         int64
	}{
		{"bank kosong berarti tunai", "BRI", "", "kliring", 0},
		{"bank bantuan kosong", "", "BNI", "kliring", 0},
		{"bank sama tanpa biaya", "BRI", "bri", "rtgs", 0},
		{"kliring", "BRI", "BNI", "kliring", AdminFeeKliring},
		{"rtgs", "BRI", "BNI", "rtgs", AdminFeeRTGS},
		{"jenis kosong default kliring", "BRI", "BNI", "", AdminFeeKliring},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := AdminFee(c.bankBantuan, c.bankPenerima, c.jenis); got != c.want {
				t.Fatalf("AdminFee(%q, %q, %q) = %d, want %d",
					c.bankBantuan, c.bankPenerima, c.jenis, got, c.want)
			}
		})
	}
}
