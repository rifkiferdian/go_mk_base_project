package traineeinterview

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

func exportRows(items []Interview, query url.Values) []Interview {
	var out []Interview
	for _, item := range items {
		status, result := "pending", "Belum diinput"
		if item.ID != 0 {
			status = "done"
			result = resultLabel(item.Result)
		}
		if search := strings.ToLower(strings.TrimSpace(query.Get("search"))); search != "" && !strings.Contains(strings.ToLower(item.Number+" "+item.Name), search) {
			continue
		}
		if store := query.Get("store"); store != "" && store != item.Store {
			continue
		}
		if value := query.Get("status"); value != "" && value != status {
			continue
		}
		if value := query.Get("result"); value != "" && value != result {
			continue
		}
		out = append(out, item)
	}
	key := query.Get("sort")
	if key == "traineeEndDate" || key == "interviewDate" {
		date := func(item Interview) string {
			if key == "traineeEndDate" {
				return item.EndDateSort()
			}
			return item.Date
		}
		sort.SliceStable(out, func(i, j int) bool {
			a, b := date(out[i]), date(out[j])
			if a == "" || b == "" {
				return a != "" && b == ""
			}
			if query.Get("direction") == "desc" {
				return a > b
			}
			return a < b
		})
	}
	return out
}

func interviewWorkbook(items []Interview) ([]byte, error) {
	var sheet strings.Builder
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="1" width="8" customWidth="1"/><col min="2" max="2" width="42" customWidth="1"/><col min="3" max="7" width="26" customWidth="1"/><col min="8" max="8" width="65" customWidth="1"/></cols><sheetData>`)
	row := func(n int, values []string) {
		fmt.Fprintf(&sheet, `<row r="%d">`, n)
		for i, value := range values {
			var escaped bytes.Buffer
			if err := xml.EscapeText(&escaped, []byte(value)); err != nil {
				continue
			}
			// Inline strings preserve employee numbers and prevent formula execution.
			fmt.Fprintf(&sheet, `<c r="%c%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, 'A'+i, n, escaped.String())
		}
		sheet.WriteString(`</row>`)
	}
	row(1, []string{"No.", "Staf trainee", "Store", "Tanggal akhir trainee", "Status input", "Tanggal wawancara", "Hasil wawancara", "Catatan"})
	for i, item := range items {
		status, result := "Belum diinput", "-"
		if item.ID != 0 {
			status = "Sudah diinput"
			result = resultLabel(item.Result)
		}
		end, date, store := item.EndDate, item.Date, item.Store
		if end == "" {
			end = "Belum diisi"
		}
		if date == "" {
			date = "-"
		}
		if store == "" {
			store = "-"
		}
		notes := item.Notes
		if notes == "" {
			notes = "-"
		}
		row(i+2, []string{fmt.Sprint(i + 1), item.Name + "\n" + item.Number, store, end, status, date, result, notes})
	}
	fmt.Fprintf(&sheet, `</sheetData><autoFilter ref="A1:H%d"/></worksheet>`, len(items)+1)
	files := []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Wawancara Akhir Trainee" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", sheet.String()},
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, file := range files {
		w, err := z.Create(file.name)
		if err != nil {
			return nil, err
		}
		if _, err = w.Write([]byte(file.body)); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
