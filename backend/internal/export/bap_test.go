package export

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestBapMoneyDisplayZeroIsDash(t *testing.T) {
	if got := bapMoneyDisplay(0); got != "-" {
		t.Fatalf("bapMoneyDisplay(0) = %q, want %q", got, "-")
	}
	if got := bapMoneyDisplay(41600000); got != "Rp 416.000" {
		t.Fatalf("bapMoneyDisplay(41600000) = %q, want %q", got, "Rp 416.000")
	}
	if got := bapMoneyDisplay(-100000); got != "Rp -1.000" {
		t.Fatalf("bapMoneyDisplay(-100000) = %q, want %q", got, "Rp -1.000")
	}
}

func TestBAPWordZeroAmountsUseDashOnly(t *testing.T) {
	d := BAPKasData{
		DateText:       "Pada hari ini Kamis tanggal 30 bulan April tahun 2026 yang bertandatangan di bawah ini",
		ExaminerName:   "Kepala",
		ExaminerTitle:  "Kepala Sekolah",
		BendaharaName:  "Bendahara",
		BendaharaTitle: "Bendahara Sekolah",
	}
	b, err := BAPWordBytes(d)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	var doc string
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			raw, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			doc = string(raw)
			break
		}
	}
	if doc == "" {
		t.Fatal("word/document.xml tidak ditemukan")
	}
	if strings.Contains(doc, "Rp -") || strings.Contains(doc, "Rp 0") {
		t.Fatalf("nilai nol masih diformat dengan Rp/0")
	}
	if strings.Contains(doc, "- +") {
		t.Fatalf("nilai nol Saldo Bank masih memakai tanda +")
	}
	if !strings.Contains(doc, ">-</w:t>") {
		t.Fatalf("nilai nol tidak ditulis sebagai strip")
	}
}
