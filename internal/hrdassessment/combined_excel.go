package hrdassessment

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// Inline strings preserve employee numbers and prevent text becoming formulas.
func combinedWorkbook(rows []CombinedRow) ([]byte, error) {
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="1" width="14" customWidth="1"/><col min="2" max="4" width="28" customWidth="1"/><col min="5" max="13" width="17" customWidth="1"/><col min="14" max="14" width="65" customWidth="1"/></cols><sheetData>`)
	textCell := func(ref, value string) {
		var escaped bytes.Buffer
		_ = xml.EscapeText(&escaped, []byte(value))
		fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, escaped.String())
	}
	headers := []string{"NIK", "NAMA", "PIMPINAN", "JABATAN", "MK", "PT", "Syarat Umum", "Syarat Khusus", "Terima", "Lembur", "Uang Makan", "ATM", "Total", "Keterangan"}
	sheet.WriteString(`<row r="1">`)
	for i, h := range headers {
		textCell(fmt.Sprintf("%c1", 'A'+i), h)
	}
	sheet.WriteString(`</row>`)
	for i, r := range rows {
		n := i + 2
		notes := r.Notes
		if r.Sanctions > 0 {
			notes += fmt.Sprintf("\n%d sanksi: perlu tindak lanjut; nominal belum dihitung.", r.Sanctions)
		} else if r.GeneralStatus != "final" || !r.Special.Valid {
			notes += "\nNominal sementara: penilaian belum lengkap."
		}
		values := []string{r.Number, r.Name, r.Supervisor, r.Position, r.Store, r.CompanyName, fmt.Sprintf("%.0f%%", r.General.Float64), fmt.Sprintf("%.0f%%", r.Special.Float64), "", "", "", "", "", strings.TrimSpace(notes)}
		fmt.Fprintf(&sheet, `<row r="%d">`, n)
		for col, value := range values {
			ref := fmt.Sprintf("%c%d", 'A'+col, n)
			if (col == 8 || col == 12) && r.Calculable {
				fmt.Fprintf(&sheet, `<c r="%s"><v>%d</v></c>`, ref, combinedAmount(r.General.Float64, r.Special.Float64))
			} else {
				textCell(ref, value)
			}
		}
		sheet.WriteString(`</row>`)
	}
	fmt.Fprintf(&sheet, `</sheetData><autoFilter ref="A1:N%d"/></worksheet>`, len(rows)+1)
	files := []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Rekap Apresiasi" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", sheet.String()},
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, f := range files {
		w, e := z.Create(f.name)
		if e != nil {
			return nil, e
		}
		if _, e = io.WriteString(w, f.body); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
