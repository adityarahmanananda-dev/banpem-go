package store

import "testing"

func TestValidTaxJenis(t *testing.T) {
	valid := []string{"PPN", "PPh 21", "PPh 22", "PPh 23", "PPh 4 Ayat 2"}
	for _, j := range valid {
		if !ValidTaxJenis(j) {
			t.Errorf("ValidTaxJenis(%q) = false, want true", j)
		}
	}
	for _, j := range []string{"", "PPh", "PPh 4", "PPh 25", "pajak"} {
		if ValidTaxJenis(j) {
			t.Errorf("ValidTaxJenis(%q) = true, want false", j)
		}
	}
}

func TestHitungPajakRekap(t *testing.T) {
	pph21 := "PPh 21"
	pph42 := "PPh 4 Ayat 2"
	invoices := []Invoice{
		{NilaiPPN: 12000},
		{JenisPPH: &pph21, NilaiPPH: 5000},
		{JenisPPH: &pph42, NilaiPPH: 10000},
	}
	setoran := []pajakSetorRow{
		{Jenis: "PPN", Invoice: invoices[0]},
		{Jenis: "", Uraian: "Penyetoran PPh 21", Invoice: invoices[1]},
	}
	got := hitungPajakRekap(invoices, setoran)
	if got.HarusSetor != 27000 || got.SudahSetor != 17000 || got.BelumSetor != 10000 {
		t.Fatalf("total = (%d,%d,%d), want (27000,17000,10000)",
			got.HarusSetor, got.SudahSetor, got.BelumSetor)
	}
	byJenis := map[string]PajakRingkas{}
	for _, r := range got.Rows {
		byJenis[r.Jenis] = r
	}
	if r := byJenis["PPN"]; r.HarusSetor != 12000 || r.SudahSetor != 12000 || r.BelumSetor != 0 {
		t.Errorf("PPN = %+v", r)
	}
	if r := byJenis["PPh 21"]; r.HarusSetor != 5000 || r.SudahSetor != 5000 || r.BelumSetor != 0 {
		t.Errorf("PPh 21 = %+v", r)
	}
	if r := byJenis["PPh 4 Ayat 2"]; r.HarusSetor != 10000 || r.SudahSetor != 0 || r.BelumSetor != 10000 {
		t.Errorf("PPh 4 Ayat 2 = %+v", r)
	}
}

func TestNomorBuktiSetor(t *testing.T) {
	cases := []struct {
		ntbn, ntpn, want string
	}{
		{"", "8DF495BNDM2SG676", "NTPN\n=8DF495BNDM2SG676"},
		{"NTB001", "8DF495BNDM2SG676", "NTPN\n=8DF495BNDM2SG676"},
		{"NTB001", "", "NTB\n=NTB001"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := nomorBuktiSetor(c.ntbn, c.ntpn); got != c.want {
			t.Errorf("nomorBuktiSetor(%q,%q) = %q, want %q", c.ntbn, c.ntpn, got, c.want)
		}
	}
}
