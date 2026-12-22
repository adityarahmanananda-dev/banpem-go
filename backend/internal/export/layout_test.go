package export

import (
	"bytes"
	"math"
	"testing"

	"github.com/xuri/excelize/v2"
)

func rekapPajakSampleReport() Report {
	cols := []Col{
		{Header: "No", Width: 8, ExWidth: 6, Center: true},
		{Header: "Tanggal", Width: 19, ExWidth: 13, Center: true},
		{Header: "Nomor Bukti", Width: 42, ExWidth: 34, Wrap: true, Flex: true, Top: true},
		{Header: "Uraian", Width: 58, ExWidth: 45, Wrap: true, Flex: true},
		{Header: "Nominal (Rp)", Width: 16, ExWidth: 16, Num: true},
		{Header: "DPP", Width: 14, ExWidth: 14, Num: true},
		{Header: "PPN", Width: 13, ExWidth: 12, Num: true},
		{Header: "PPh 21", Width: 14, ExWidth: 13, Num: true},
		{Header: "PPh 22", Width: 14, ExWidth: 13, Num: true},
		{Header: "PPh 23", Width: 14, ExWidth: 13, Num: true},
		{Header: "PPh 4 Ayat 2", Width: 14, ExWidth: 14, Num: true},
		{Header: "Penyetoran", Width: 16, ExWidth: 16, Num: true},
	}
	rows := [][]any{
		{1, "24-07-2026", "NTB PPN\n= 783966842842\nNTB PPh 22\n= 024910169788\n\nNTPN PPN\n= 8DF495BNDM2SG676\nNTPN PPh 22\n= 5D14280VSM2899JL",
			"Pembayaran pengadaan bahan uji kompetensi siswa skema sertifikasi perawatan berkala pada PT Kreasi Utama Bangsa",
			int64(2085000000), int64(1878378400), int64(206621600), int64(0), int64(28175600), int64(0), int64(0), int64(234797200)},
	}
	total := []any{"TOTAL", "", "", "", int64(10248000000), int64(9873378400), int64(206621600), int64(2500000), int64(28175600), int64(159900000), int64(0), int64(397197200)}
	return Report{
		Title:      "REKAP PAJAK",
		Subtitle:   "SD Negeri Contoh",
		Cols:       cols,
		Rows:       rows,
		TotalRow:   total,
		TotalMerge: 4,
		Landscape:  true,
	}
}

func TestPDFRekapPajakNumericFitsAndNomorBuktiWide(t *testing.T) {
	rep := rekapPajakSampleReport()
	r, err := newPDF(true)
	if err != nil {
		t.Fatal(err)
	}
	ws := r.computeWidths(rep, r.usable)
	total := 0.0
	for _, w := range ws {
		total += w
	}
	if math.Abs(total-r.usable) > 0.01 {
		t.Fatalf("total width = %.2f, want %.2f", total, r.usable)
	}
	if ws[2] < 40 {
		t.Fatalf("Nomor Bukti width = %.2f mm, want >= 40 mm", ws[2])
	}
	r.font("", bodySize)
	for i, col := range rep.Cols {
		if !col.Num || i >= len(rep.TotalRow) {
			continue
		}
		s := r.cellText(rep.TotalRow[i], col)
		need := r.maxLineWidth(s) + 2*cellPadX
		if ws[i]+0.001 < need {
			t.Fatalf("kolom angka %q width %.2f < kebutuhan %.2f (nilai %q)", col.Header, ws[i], need, s)
		}
	}
}

func TestWordRekapPajakNumericFitsAndFillsPage(t *testing.T) {
	rep := rekapPajakSampleReport()
	const usable = 277.0
	ws := wordColWidths(rep, usable)
	total := 0.0
	for _, w := range ws {
		total += w
	}
	if math.Abs(total-usable) > 0.5 {
		t.Fatalf("total lebar Word = %.2f, want ~%.2f", total, usable)
	}
	meas, err := newPDF(false)
	if err != nil {
		t.Fatal(err)
	}
	for i, col := range rep.Cols {
		if !col.Num || i >= len(rep.TotalRow) {
			continue
		}
		meas.font("B", wordTableFontSize)
		s := CellText(rep.TotalRow[i])
		need := meas.maxLineWidth(s) + 2*wordCellPadX
		if ws[i]+0.001 < need {
			t.Fatalf("kolom angka %q lebar Word %.2f < kebutuhan %.2f (nilai %q)", col.Header, ws[i], need, s)
		}
	}
}

func TestExcelRekapPajakNumericColumnWideEnough(t *testing.T) {
	rep := rekapPajakSampleReport()
	b, err := ExcelBytes(rep)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	sheet := f.GetSheetList()[0]
	// Nominal (Rp) kolom E: nilai total "10.248.000.000" (14 karakter) + 2.
	w, err := f.GetColWidth(sheet, "E")
	if err != nil {
		t.Fatal(err)
	}
	if w < 16 {
		t.Fatalf("lebar kolom Nominal = %.1f, want >= 16", w)
	}
	nomor, err := f.GetColWidth(sheet, "C")
	if err != nil {
		t.Fatal(err)
	}
	if nomor < 30 {
		t.Fatalf("lebar kolom Nomor Bukti = %.1f, want >= 30", nomor)
	}
}
