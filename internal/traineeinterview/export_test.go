package traineeinterview

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"net/url"
	"strings"
	"testing"
)

func TestExportFiltersAndOrder(t *testing.T) {
	items := []Interview{
		{EmployeeID: 1, Number: "001", Name: "Adi", Store: "MK-1", EndDate: "30-01-2027"},
		{ID: 2, EmployeeID: 2, Name: "Budi", Store: "MK-1", Result: "passed", Date: "2026-12-21", EndDate: "01-02-2027"},
		{ID: 3, EmployeeID: 3, Name: "Budi 2", Store: "MK-2", Result: "failed", Date: "2026-12-20"},
		{ID: 4, EmployeeID: 4, Name: "Budi 3", Store: "MK-1", Result: "passed_with_evaluation", Date: "2026-12-19"},
	}
	for _, tc := range []struct {
		query string
		ids   []uint64
	}{
		{"store=MK-1&status=done&result=Lolos&search=BUDI", []uint64{2}},
		{"result=Belum+diinput&search=001", []uint64{1}},
		{"status=pending&result=Lolos", nil},
		{"sort=traineeEndDate&direction=asc", []uint64{1, 2, 3, 4}},
		{"sort=traineeEndDate&direction=desc", []uint64{2, 1, 3, 4}},
		{"sort=interviewDate&direction=asc", []uint64{4, 3, 2, 1}},
		{"sort=interviewDate&direction=desc", []uint64{2, 3, 4, 1}},
	} {
		query, _ := url.ParseQuery(tc.query)
		got := exportRows(items, query)
		if len(got) != len(tc.ids) {
			t.Fatalf("%s: got %d rows", tc.query, len(got))
		}
		for i, id := range tc.ids {
			if got[i].EmployeeID != id {
				t.Fatalf("%s: row %d got %d want %d", tc.query, i, got[i].EmployeeID, id)
			}
		}
	}
}

func TestInterviewWorkbook(t *testing.T) {
	data, err := interviewWorkbook([]Interview{{ID: 1, Name: "=1+1 & <Trainee>", Number: "0001", Result: "passed", Store: "MK-1", Notes: "Perlu evaluasi & pendampingan\nCatatan lengkap"}})
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var sheet string
	for _, file := range z.File {
		r, e := file.Open()
		if e != nil {
			t.Fatal(e)
		}
		content, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		decoder := xml.NewDecoder(bytes.NewReader(content))
		for {
			_, e = decoder.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatalf("invalid XLSX XML %s: %v", file.Name, e)
			}
		}
		if file.Name == "xl/worksheets/sheet1.xml" {
			sheet = string(content)
		}
	}
	for _, value := range []string{"No.", "Staf trainee", "Tanggal akhir trainee", "Tanggal wawancara", "Hasil wawancara", "0001", "=1+1 &amp; &lt;Trainee&gt;", "A1:H2", "Catatan", "Perlu evaluasi &amp; pendampingan", "Catatan lengkap"} {
		if !strings.Contains(sheet, value) {
			t.Fatalf("missing workbook value %q", value)
		}
	}
	if strings.Contains(sheet, "<f>") || strings.Contains(sheet, "Aksi") {
		t.Fatal("export includes formula or action column")
	}
}
