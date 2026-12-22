package export

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	headerFill = "4472C4"
	totalFill  = "D9E2F3"
)

// moneyNumFmt adalah format akuntansi Excel: "Rp." menempel di kiri cell dan
// angka menempel di kanan cell (simbol * mengisi ruang di antaranya).
const moneyNumFmt = `_("Rp."* #,##0_);_("Rp."* (#,##0)_);_("Rp."* "-"_)`

func colName(n int) string {
	name, _ := excelize.ColumnNumberToName(n)
	return name
}

func cellAt(col, row int) string {
	return fmt.Sprintf("%s%d", colName(col), row)
}

// titleRowHeight memperkirakan tinggi baris judul (dalam point) agar teks
// panjang yang terbungkus (wrap) tetap tampil utuh. width adalah total lebar
// kolom dalam satuan karakter (satuan lebar kolom Excel).
func titleRowHeight(text string, width float64) float64 {
	perLine := int(width)
	if perLine < 8 {
		perLine = 8
	}
	lines := 1
	for _, seg := range strings.Split(text, "\n") {
		if len(seg) == 0 {
			continue
		}
		n := (len(seg) + perLine - 1) / perLine
		if n > lines {
			lines = n
		}
	}
	h := float64(lines)*20 + 4
	if h < 24 {
		h = 24
	}
	return h
}

func mustStyle(f *excelize.File, s *excelize.Style) (int, error) {
	return f.NewStyle(s)
}

// ExcelBytes menghasilkan file .xlsx dari model laporan.
func ExcelBytes(r Report) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Laporan"
	if _, err := f.NewSheet(sheet); err != nil {
		return nil, err
	}
	if err := f.DeleteSheet("Sheet1"); err != nil {
		return nil, err
	}
	idx, _ := f.GetSheetIndex(sheet)
	f.SetActiveSheet(idx)

	if err := f.SetDefaultFont("Arimo"); err != nil {
		return nil, err
	}

	n := len(r.Cols)

	// Lebar kolom: nilai deklarasi ExWidth menjadi dasar, lalu kolom angka
	// dipastikan cukup lebar agar nominal tampil satu baris (tanpa ### / wrap).
	tableFont := 10.0
	colWidths := make([]float64, n)
	for i, c := range r.Cols {
		w := c.ExWidth
		if w <= 0 {
			w = c.Width
		}
		colWidths[i] = w
	}
	for i, c := range r.Cols {
		if !c.Num {
			continue
		}
		maxLen := 0
		consider := func(cell any) {
			if cell == nil {
				return
			}
			var s string
			if v, ok := cell.(int64); ok {
				s = FmtAmount(v)
			} else if v, ok := cell.(int); ok {
				s = FmtAmount(int64(v))
			} else {
				s = CellText(cell)
			}
			if c.Money {
				s = "Rp. " + s
			}
			if len(s) > maxLen {
				maxLen = len(s)
			}
		}
		for _, row := range r.Rows {
			if i < len(row) {
				consider(row[i])
			}
		}
		if r.TotalRow != nil && i >= r.TotalMerge && i < len(r.TotalRow) {
			consider(r.TotalRow[i])
		}
		if need := float64(maxLen) + 2; need > colWidths[i] {
			colWidths[i] = need
		}
	}

	titleStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}
	headerStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: tableFont},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{headerFill}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	numStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		NumFmt:    3, // #,##0 (tanpa desimal)
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	textStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	centerStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	wrapStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "top", WrapText: true},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	totalStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: tableFont},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{totalFill}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	totalNumStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: tableFont},
		NumFmt:    3, // #,##0 (tanpa desimal)
		Fill:      excelize.Fill{Type: "pattern", Color: []string{totalFill}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	subtotalStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: tableFont},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{totalFill}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	subtotalNumStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: tableFont},
		NumFmt:    3, // #,##0 (tanpa desimal)
		Fill:      excelize.Fill{Type: "pattern", Color: []string{totalFill}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:    []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	moneyFmt := moneyNumFmt
	moneyStyle, err := mustStyle(f, &excelize.Style{
		Font:         &excelize.Font{Size: tableFont},
		CustomNumFmt: &moneyFmt,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	moneyBoldStyle, err := mustStyle(f, &excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: tableFont},
		CustomNumFmt: &moneyFmt,
		Fill:         excelize.Fill{Type: "pattern", Color: []string{totalFill}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       []excelize.Border{{Type: "thin", Color: "000000", Style: 1}},
	})
	if err != nil {
		return nil, err
	}
	rightStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	boldStyle, err := mustStyle(f, &excelize.Style{Font: &excelize.Font{Bold: true, Size: tableFont}})
	if err != nil {
		return nil, err
	}
	// Style untuk baris tanpa garis atas/bawah (baris komponen RAB): hanya
	// garis kiri & kanan agar tabel tetap menyambung.
	vBorder := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
	}
	textNoBorderStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    vBorder,
	})
	if err != nil {
		return nil, err
	}
	numNoBorderStyle, err := mustStyle(f, &excelize.Style{
		Font:      &excelize.Font{Size: tableFont},
		NumFmt:    3, // #,##0 (tanpa desimal)
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:    vBorder,
	})
	if err != nil {
		return nil, err
	}
	moneyNoBorderStyle, err := mustStyle(f, &excelize.Style{
		Font:         &excelize.Font{Size: tableFont},
		CustomNumFmt: &moneyFmt,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       vBorder,
	})
	if err != nil {
		return nil, err
	}

	// Judul (baris 1) dan nama bantuan (baris 2). Tinggi baris dihitung agar
	// teks judul yang panjang ikut membungkus dan tidak terpotong.
	totalEx := 0.0
	for _, w := range colWidths {
		totalEx += w
	}
	if err := f.MergeCell(sheet, cellAt(1, 1), cellAt(n, 1)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(1, 1), r.Title); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(1, 1), cellAt(n, 1), titleStyle); err != nil {
		return nil, err
	}
	if err := f.SetRowHeight(sheet, 1, titleRowHeight(r.Title, totalEx)); err != nil {
		return nil, err
	}
	if err := f.MergeCell(sheet, cellAt(1, 2), cellAt(n, 2)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(1, 2), r.Subtitle); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(1, 2), cellAt(n, 2), titleStyle); err != nil {
		return nil, err
	}
	if err := f.SetRowHeight(sheet, 2, titleRowHeight(r.Subtitle, totalEx)); err != nil {
		return nil, err
	}

	// Baris grup header (mis. KUITANSI) + header kolom. Kolom di luar grup
	// digabung vertikal dengan header kolomnya agar tidak ada sel kosong.
	headerRow := 4
	dataRow := 5
	if len(r.HeaderRows) > 0 {
		// Header berjenjang (multi-baris). Latar seluruh sel area header,
		// lalu gabungkan sel sesuai Colspan/Rowspan dan isi teksnya.
		R := len(r.HeaderRows)
		for rr := 4; rr < 4+R; rr++ {
			for i := 1; i <= n; i++ {
				if err := f.SetCellStyle(sheet, cellAt(i, rr), cellAt(i, rr), headerStyle); err != nil {
					return nil, err
				}
			}
		}
		for ri, row := range r.HeaderRows {
			col := 1
			for _, cell := range row {
				cs, rs := cell.Colspan, cell.Rowspan
				if cs < 1 {
					cs = 1
				}
				if rs < 1 {
					rs = 1
				}
				if cell.Rowspan < 0 {
					col += cs
					continue
				}
				if cs > 1 || rs > 1 {
					if err := f.MergeCell(sheet, cellAt(col, 4+ri), cellAt(col+cs-1, 4+ri+rs-1)); err != nil {
						return nil, err
					}
				}
				if err := f.SetCellValue(sheet, cellAt(col, 4+ri), cell.Text); err != nil {
					return nil, err
				}
				col += cs
			}
		}
		for ri, row := range r.HeaderRows {
			h := 20.0
			col := 1
			for _, cell := range row {
				cs := cell.Colspan
				if cs < 1 {
					cs = 1
				}
				if cell.Rowspan < 0 {
					col += cs
					continue
				}
				w := 0.0
				for j := col - 1; j < col-1+cs && j < n; j++ {
					w += colWidths[j]
				}
				if th := titleRowHeight(cell.Text, w); th > h {
					h = th
				}
				col += cs
			}
			if err := f.SetRowHeight(sheet, 4+ri, h); err != nil {
				return nil, err
			}
		}
		headerRow = 4 + R - 1
		dataRow = headerRow + 1
	} else if len(r.ColGroups) > 0 {
		cover := map[int]bool{}
		for _, g := range r.ColGroups {
			for j := g.Start; j < g.Start+g.Span; j++ {
				cover[j] = true
			}
		}
		// latar seluruh sel baris 4 & 5
		for rr := 4; rr <= 5; rr++ {
			for i := 1; i <= n; i++ {
				if err := f.SetCellStyle(sheet, cellAt(i, rr), cellAt(i, rr), headerStyle); err != nil {
					return nil, err
				}
			}
		}
		// grup header horizontal
		for _, g := range r.ColGroups {
			start, end := g.Start+1, g.Start+g.Span
			if err := f.MergeCell(sheet, cellAt(start, 4), cellAt(end, 4)); err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cellAt(start, 4), g.Header); err != nil {
				return nil, err
			}
		}
		// kolom non-grup: gabung vertikal dengan header kolom di bawahnya
		for i := 0; i < n; i++ {
			if cover[i] {
				continue
			}
			if err := f.MergeCell(sheet, cellAt(i+1, 4), cellAt(i+1, 5)); err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cellAt(i+1, 4), r.Cols[i].Header); err != nil {
				return nil, err
			}
		}
		// header kolom dalam grup
		for i, c := range r.Cols {
			if !cover[i] {
				continue
			}
			if err := f.SetCellValue(sheet, cellAt(i+1, 5), c.Header); err != nil {
				return nil, err
			}
		}
		if err := f.SetRowHeight(sheet, 4, 20); err != nil {
			return nil, err
		}
		if err := f.SetRowHeight(sheet, 5, 22); err != nil {
			return nil, err
		}
		headerRow = 5
		dataRow = 6
	} else {
		for i, c := range r.Cols {
			if err := f.SetCellValue(sheet, cellAt(i+1, 4), c.Header); err != nil {
				return nil, err
			}
			if err := f.SetCellStyle(sheet, cellAt(i+1, 4), cellAt(i+1, 4), headerStyle); err != nil {
				return nil, err
			}
		}
		if err := f.SetRowHeight(sheet, 4, 22); err != nil {
			return nil, err
		}
	}

	// Lebar kolom.
	for i := range r.Cols {
		if err := f.SetColWidth(sheet, colName(i+1), colName(i+1), colWidths[i]); err != nil {
			return nil, err
		}
	}

	// Data mulai dataRow.
	row := dataRow
	for ri, dataRow := range r.Rows {
		bold := ri < len(r.RowBold) && r.RowBold[ri]
		noBorder := ri < len(r.RowNoBorder) && r.RowNoBorder[ri]
		for i, cell := range dataRow {
			addr := cellAt(i+1, row)
			col := r.Cols[i]
			if col.Num {
				if n, ok := cell.(int64); ok {
					if err := f.SetCellValue(sheet, addr, float64(n)/100.0); err != nil {
						return nil, err
					}
					st := numStyle
					if bold {
						st = subtotalNumStyle
					}
					if col.Money {
						st = moneyStyle
						if bold {
							st = moneyBoldStyle
						}
					}
					if noBorder {
						if col.Money {
							st = moneyNoBorderStyle
						} else {
							st = numNoBorderStyle
						}
					}
					if err := f.SetCellStyle(sheet, addr, addr, st); err != nil {
						return nil, err
					}
					continue
				}
			}
			if err := f.SetCellValue(sheet, addr, CellText(cell)); err != nil {
				return nil, err
			}
			st := textStyle
			if rich, ok := cell.(Rich); ok {
				runs := make([]excelize.RichTextRun, 0, len(rich.Segments))
				for _, s := range rich.Segments {
					rt := excelize.RichTextRun{Text: s.Text, Font: &excelize.Font{Bold: s.Bold, Size: tableFont}}
					runs = append(runs, rt)
				}
				if err := f.SetCellRichText(sheet, addr, runs); err != nil {
					return nil, err
				}
				if noBorder {
					st = textNoBorderStyle
				}
				if err := f.SetCellStyle(sheet, addr, addr, st); err != nil {
					return nil, err
				}
				continue
			}
			switch {
			case col.Num:
				st = numStyle
			case col.Wrap:
				st = wrapStyle
			case i == 0 && !col.Left:
				st = centerStyle
			}
			if bold {
				if col.Num {
					st = subtotalNumStyle
				} else {
					st = subtotalStyle
				}
			}
			if noBorder {
				st = textNoBorderStyle
			}
			if err := f.SetCellStyle(sheet, addr, addr, st); err != nil {
				return nil, err
			}
		}
		row++
	}

	// Baris TOTAL.
	if r.TotalRow != nil {
		m := r.TotalMerge
		if m < 0 {
			m = 0
		}
		if m > len(r.TotalRow) {
			m = len(r.TotalRow)
		}
		if m > 0 {
			label := ""
			for i := 0; i < m; i++ {
				if s := CellText(r.TotalRow[i]); s != "" {
					label = s
					break
				}
			}
			if err := f.MergeCell(sheet, cellAt(1, row), cellAt(m, row)); err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cellAt(1, row), label); err != nil {
				return nil, err
			}
			if err := f.SetCellStyle(sheet, cellAt(1, row), cellAt(m, row), totalStyle); err != nil {
				return nil, err
			}
		}
		for i := m; i < len(r.TotalRow); i++ {
			cell := r.TotalRow[i]
			addr := cellAt(i+1, row)
			if r.Cols[i].Num {
				if n, ok := cell.(int64); ok {
					if err := f.SetCellValue(sheet, addr, float64(n)/100.0); err != nil {
						return nil, err
					}
					st := totalNumStyle
					if r.Cols[i].Money {
						st = moneyBoldStyle
					}
					if err := f.SetCellStyle(sheet, addr, addr, st); err != nil {
						return nil, err
					}
					continue
				}
			}
			if err := f.SetCellValue(sheet, addr, CellText(cell)); err != nil {
				return nil, err
			}
			if err := f.SetCellStyle(sheet, addr, addr, totalStyle); err != nil {
				return nil, err
			}
		}
		row++
	}

	// Blok tanda tangan.
	row++ // 1 baris kosong
	mid := n/2 + 1

	// Tanggal cetak (kanan atas).
	if err := f.MergeCell(sheet, cellAt(1, row), cellAt(n, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(1, row), r.Sig.DateText); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(1, row), cellAt(n, row), rightStyle); err != nil {
		return nil, err
	}
	row++

	// Kepala | Bendahara
	if err := f.MergeCell(sheet, cellAt(1, row), cellAt(mid-1, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(1, row), r.Sig.HeadLeft); err != nil {
		return nil, err
	}
	if err := f.MergeCell(sheet, cellAt(mid, row), cellAt(n, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(mid, row), r.Sig.HeadRight); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(mid, row), cellAt(n, row), rightStyle); err != nil {
		return nil, err
	}
	row += 3 // 2 baris kosong

	// Nama (tebal)
	if err := f.MergeCell(sheet, cellAt(1, row), cellAt(mid-1, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(1, row), r.Sig.NameLeft); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(1, row), cellAt(mid-1, row), boldStyle); err != nil {
		return nil, err
	}
	if err := f.MergeCell(sheet, cellAt(mid, row), cellAt(n, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(mid, row), r.Sig.NameRight); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(mid, row), cellAt(n, row), rightStyle); err != nil {
		return nil, err
	}
	row++

	// NIP
	if err := f.MergeCell(sheet, cellAt(1, row), cellAt(mid-1, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(1, row), r.Sig.NipLeft); err != nil {
		return nil, err
	}
	if err := f.MergeCell(sheet, cellAt(mid, row), cellAt(n, row)); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, cellAt(mid, row), r.Sig.NipRight); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, cellAt(mid, row), cellAt(n, row), rightStyle); err != nil {
		return nil, err
	}

	// Freeze & print title sampai baris header kolom.
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      headerRow,
		TopLeftCell: cellAt(1, headerRow+1),
		ActivePane:  "bottomLeft",
	}); err != nil {
		return nil, err
	}
	_ = f.SetDefinedName(&excelize.DefinedName{
		Name:     "_xlnm.Print_Titles",
		RefersTo: fmt.Sprintf("%s!$1:$%d", sheet, headerRow),
		Scope:    sheet,
	})
	orientation := "landscape"
	a4 := 9 // ST_SheetPaperType: 9 = A4
	fitW, fitH := 1, 0
	if err := f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size:        &a4,
		Orientation: &orientation,
		FitToWidth:  &fitW,
		FitToHeight: &fitH,
	}); err != nil {
		return nil, err
	}
	fitPage := true
	if err := f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fitPage}); err != nil {
		return nil, err
	}
	margin := 0.3
	topMargin := 0.4
	headerMargin := 0.2
	if err := f.SetPageMargins(sheet, &excelize.PageLayoutMarginsOptions{
		Left: &margin, Right: &margin, Top: &topMargin, Bottom: &topMargin,
		Header: &headerMargin, Footer: &headerMargin,
		Horizontally: &fitPage,
	}); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
