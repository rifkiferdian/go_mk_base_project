package assessmentreport

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func monthlyWorkbook(rows []RecentResult) ([]byte, error) {
	var sheet strings.Builder
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="13" width="24" customWidth="1"/></cols><sheetData>`)
	text := func(ref, value string) {
		var safe bytes.Buffer
		_ = xml.EscapeText(&safe, []byte(value))
		fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, safe.String())
	}
	sheet.WriteString(`<row r="1">`)
	for i, h := range []string{"Nama", "NIP / NIK", "Jabatan", "Bagian", "Store", "Bulan Pelatihan", "Periode Soal", "Tanggal", "Penilai", "Hasil Akhir", "Kategori Hasil", "Status Penilaian", "Alasan Potongan Khusus"} {
		text(fmt.Sprintf("%c1", 'A'+i), h)
	}
	sheet.WriteString(`</row>`)
	for i, r := range rows {
		n := i + 2
		fmt.Fprintf(&sheet, `<row r="%d">`, n)
		status, month := "Sudah dinilai", strconv.Itoa(r.TrainingMonth)
		if r.Pending {
			status, month = "Belum dinilai", ""
			if r.Draft {
				status = "Draft - belum final"
			}
		}
		values := []string{r.EmployeeName, r.EmployeeNumber, r.PositionName, r.DepartmentName, r.StoreName, month, r.PeriodName, r.AssessmentDate, r.AssessorName, "", r.Rating, status, r.SpecialReason}
		for j, v := range values {
			ref := fmt.Sprintf("%c%d", 'A'+j, n)
			if j == 9 && !r.Pending {
				fmt.Fprintf(&sheet, `<c r="%s"><v>%.2f</v></c>`, ref, r.AverageScore)
			} else {
				text(ref, v)
			}
		}
		sheet.WriteString(`</row>`)
	}
	fmt.Fprintf(&sheet, `</sheetData><autoFilter ref="A1:M%d"/></worksheet>`, len(rows)+1)
	files := []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Penilaian Khusus" sheetId="1" r:id="rId1"/></sheets></workbook>`},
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
