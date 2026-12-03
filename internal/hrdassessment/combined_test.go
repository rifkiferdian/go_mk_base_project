package hrdassessment

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/xml"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/view"
)

func TestCombinedAmount(t *testing.T) {
	for _, tc := range []struct {
		general, special float64
		want             int64
	}{
		{0, 0, 250000}, {0, 25, 187500}, {25, 25, 125000}, {50, 25, 62500}, {75, 25, 0}, {75, 50, 0}, {100, 25, 0}, {125, 0, 0}, {0, 100, 0},
	} {
		if got := combinedAmount(tc.general, tc.special); got != tc.want {
			t.Errorf("general %v special %v: got %d want %d", tc.general, tc.special, got, tc.want)
		}
	}
	if got := rupiah(187500); got != "187.500" {
		t.Fatal(got)
	}
}

func TestCombinedReportTemplate(t *testing.T) {
	renderer, e := view.New("../../web/templates")
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	data := gin.H{"Period": "2026-12", "Base": "250.000", "Rows": []CombinedRow{
		{Name: "Staff dinilai", GeneralStatus: "final", General: sql.NullFloat64{Valid: true, Float64: 0}, Special: sql.NullFloat64{Valid: true, Float64: 25}, Receive: "187.500", Calculable: true},
		{Name: "Staff belum dinilai", GeneralStatus: "unreviewed", Receive: "250.000", Calculable: true},
		{Name: "Staff sanksi", GeneralStatus: "final", Sanctions: 1},
	}}
	if e = renderer.Instance("hrdassessment/combined.html", data).Render(w); e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"187.500", "250.000", "25%", "Belum diperiksa", "Nominal sementara", "tindak lanjut sanksi", "Export Excel"} {
		if !strings.Contains(w.Body.String(), s) {
			t.Fatalf("missing %s", s)
		}
	}
	for _, header := range []string{"Lembur", "Uang Makan", "ATM"} {
		if strings.Contains(w.Body.String(), ">"+header+"</th>") {
			t.Fatalf("Excel-only header displayed: %s", header)
		}
	}
}

func TestCombinedWorkbook(t *testing.T) {
	data, err := combinedWorkbook([]CombinedRow{{CompanyName: "PT A & B", Number: "00123", Name: "=1+1 & contoh", GeneralStatus: "final", General: sql.NullFloat64{Valid: true}, Special: sql.NullFloat64{Valid: true, Float64: 25}, Calculable: true}})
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
				t.Fatalf("invalid XML %s: %v", f.Name, err)
			}
		}
		if f.Name == "xl/worksheets/sheet1.xml" {
			found = true
			for _, s := range []string{"PT A &amp; B", "Lembur", "Uang Makan", "ATM", "00123", "=1+1 &amp; contoh", `<c r="I2"><v>187500</v></c>`, `<c r="M2"><v>187500</v></c>`} {
				if !bytes.Contains(body, []byte(s)) {
					t.Fatalf("missing %s", s)
				}
			}
			for _, ref := range []string{"J2", "K2", "L2"} {
				if !bytes.Contains(body, []byte(`<c r="`+ref+`" t="inlineStr"><is><t xml:space="preserve"></t></is></c>`)) {
					t.Fatalf("expected blank %s", ref)
				}
			}
		}
	}
	if !found {
		t.Fatal("missing worksheet")
	}
}
