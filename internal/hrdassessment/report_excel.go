package hrdassessment

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

func hrdReportWorkbook(rows []ReportRow) ([]byte, error) {
	var sheet strings.Builder
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="11" width="24" customWidth="1"/><col min="12" max="12" width="75" customWidth="1"/></cols><sheetData>`)
	text := func(ref, value string) {
		var escaped bytes.Buffer
		_ = xml.EscapeText(&escaped, []byte(value))
		fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, escaped.String())
	}
	sheet.WriteString(`<row r="1">`)
	for i, h := range []string{"No.", "NIP / NIK", "Nama", "Jabatan", "Bagian", "Store", "Status Kerja", "Bulan", "Potongan per Kategori", "Status Pemeriksaan", "Penilai HRD", "Catatan"} {
		text(fmt.Sprintf("%c1", 'A'+i), h)
	}
	sheet.WriteString(`</row>`)
	for i, r := range rows {
		n := i + 2
		status := "Belum diperiksa"
		if r.Status == "final" {
			status = "Sudah diperiksa"
		} else if r.Status == "draft" {
			status = "Draft - belum final"
		}
		var deductions, notes []string
		if strings.TrimSpace(r.Notes) != "" {
			notes = append(notes, r.Notes)
		}
		for _, d := range r.Details {
			pct := fmt.Sprintf("%.0f%%", d.Percentage.Float64)
			if d.Sanction {
				pct = "Sanksi"
			}
			deductions = append(deductions, d.Category+": "+pct+" ("+d.Condition+")")
			if strings.TrimSpace(d.Notes) != "" {
				notes = append(notes, d.Category+": "+d.Notes)
			}
		}
		if len(deductions) == 0 {
			deductions = append(deductions, "0%")
			if r.Status != "final" {
				deductions[0] += " (nilai awal, belum final)"
			}
		}
		values := []string{fmt.Sprint(i + 1), r.Number, r.Name, r.Position, r.Department, r.Store, r.EmploymentStatus, r.Period, strings.Join(deductions, "; "), status, r.Assessor, strings.Join(notes, ", ")}
		fmt.Fprintf(&sheet, `<row r="%d">`, n)
		for j, v := range values {
			text(fmt.Sprintf("%c%d", 'A'+j, n), v)
		}
		sheet.WriteString(`</row>`)
	}
	fmt.Fprintf(&sheet, `</sheetData><autoFilter ref="A1:L%d"/></worksheet>`, len(rows)+1)
	files := []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Laporan Umum HRD" sheetId="1" r:id="rId1"/></sheets></workbook>`},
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
