package hrdassessment

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/xml"
	"io"
	"testing"
)

func TestHRDExportNotesAndFilters(t *testing.T) {
	rows := []ReportRow{{Assessment: Assessment{Number: "00123", Name: "Contoh", Store: "MK1", Position: "Kasir", Status: "final", Period: "2026-12", Notes: "Catatan umum & HRD", Violations: 1, Details: []Detail{{Category: "Seragam", Notes: "Catatan pelanggaran", Percentage: sql.NullFloat64{Valid: true, Float64: 25}}}}}, {Assessment: Assessment{Name: "Lain", Store: "MK2", Status: "unreviewed"}}}
	selected := filterHRDExport(rows, "00123", "MK1", "Kasir", "final", "Dengan pelanggaran")
	if len(selected) != 1 {
		t.Fatal("combined filters failed")
	}
	if len(filterHRDExport(rows, "", "MK3", "", "", "")) != 0 {
		t.Fatal("unknown store matched")
	}
	data, err := hrdReportWorkbook(selected)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		dec := xml.NewDecoder(bytes.NewReader(body))
		for {
			_, err = dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if f.Name == "xl/worksheets/sheet1.xml" {
			found = true
			for _, text := range []string{"Catatan umum &amp; HRD", "Seragam: Catatan pelanggaran", "00123", "25%", "Sudah diperiksa"} {
				if !bytes.Contains(body, []byte(text)) {
					t.Fatalf("missing %s", text)
				}
			}
		}
	}
	if !found {
		t.Fatal("missing sheet")
	}
}
