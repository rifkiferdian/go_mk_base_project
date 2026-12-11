package employee

import (
	"bytes"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"io"
	"mksiaga/internal/auth"
	"mksiaga/internal/storescope"
	"strings"
)

var importHeaders = []string{"NIK", "Nama lengkap", "Email", "Telepon", "Status data", "Status kerja", "Tanggal mulai bekerja", "Tanggal selesai bekerja", "Kode PT", "Kode bagian", "Kode jabatan", "Kode store", "Tanggal mulai penempatan"}

type importRow struct {
	Line   int    `json:"line"`
	Number string `json:"number"`
	Name   string `json:"name"`
	Result string `json:"result"`
	Detail string `json:"detail"`
	input  EmployeeInput
}

func (h *Handler) EmployeeImportTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "Karyawan"
	f.SetSheetName("Sheet1", sheet)
	for i, v := range importHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellStr(sheet, cell, v)
	}
	examples := []string{"00123", "Nama Contoh", "nama@example.com", "08123456789", "active", "trainee", "2026-12-01", "", "", "", "", "", ""}
	for i, v := range examples {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellStr(sheet, cell, v)
	}
	f.SetColWidth(sheet, "A", "A", 18)
	f.SetColWidth(sheet, "B", "B", 28)
	f.SetColWidth(sheet, "C", "M", 22)
	f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft", Selection: []excelize.Selection{{SQRef: "A2", ActiveCell: "A2", Pane: "bottomLeft"}}})
	style, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"EA580C"}, Pattern: 1}})
	f.SetCellStyle(sheet, "A1", "M1", style)
	f.NewSheet("Petunjuk")
	for i, v := range []string{"Isi hanya karyawan baru. NIK yang sudah ada akan dilewati.", "Kolom wajib: NIK, Nama lengkap, Status kerja. Status data kosong = active.", "Status kerja: trainee, probation, contract, permanent, daily_worker, post_retirement_daily_worker.", "Tanggal gunakan YYYY-MM-DD. Kode PT isi sesuai kode di master PT; kosong boleh.", "Penempatan opsional; jika diisi, kode bagian, jabatan, store, dan tanggal mulai penempatan harus lengkap.", "Kode penempatan harus sesuai master. Jabatan harus berada pada bagian yang dipilih.", "NIK dengan nol di depan: format kolom sebagai teks sebelum mengisi."} {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		f.SetCellStr("Petunjuk", cell, v)
	}
	f.SetColWidth("Petunjuk", "A", "A", 110)
	buf, err := f.WriteToBuffer()
	if err != nil {
		c.AbortWithStatus(500)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="template-impor-karyawan.xlsx"`)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}
func (h *Handler) EmployeeImport(c *gin.Context) {
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.JSON(403, gin.H{"error": "Sesi form berakhir. Muat ulang halaman."})
		return
	}
	if c.Request.ContentLength > 5<<20 {
		c.JSON(413, gin.H{"error": "Ukuran file maksimal 5 MB."})
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "Pilih file Excel .xlsx."})
		return
	}
	defer file.Close()
	if !strings.EqualFold(strings.TrimSpace(header.Filename[len(header.Filename)-min(len(header.Filename), 5):]), ".xlsx") || header.Size > 5<<20 {
		c.JSON(400, gin.H{"error": "Gunakan file .xlsx maksimal 5 MB."})
		return
	}
	raw, err := io.ReadAll(io.LimitReader(file, 5<<20+1))
	if err != nil || len(raw) > 5<<20 {
		c.JSON(400, gin.H{"error": "File terlalu besar atau gagal dibaca."})
		return
	}
	rows, err := h.previewEmployeeImport(c, raw)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if c.PostForm("commit") != "yes" {
		c.JSON(200, gin.H{"rows": rows})
		return
	}
	created := 0
	for i := range rows {
		if rows[i].Result != "Siap" {
			continue
		}
		if err := h.service.CreateEmployee(c, rows[i].input); err != nil {
			rows[i].Result = "Gagal"
			rows[i].Detail = "Gagal disimpan; periksa data atau NIK duplikat."
		} else {
			rows[i].Result = "Berhasil"
			rows[i].Detail = "Karyawan baru ditambahkan."
			created++
		}
	}
	c.JSON(200, gin.H{"rows": rows, "created": created})
}
func (h *Handler) previewEmployeeImport(ctx context.Context, data []byte) ([]importRow, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: 20 << 20, UnzipXMLSizeLimit: 8 << 20})
	if err != nil {
		return nil, fmt.Errorf("File Excel tidak dapat dibaca")
	}
	defer f.Close()
	sheet := f.GetSheetList()
	if len(sheet) == 0 {
		return nil, fmt.Errorf("Sheet Karyawan tidak ditemukan")
	}
	name := sheet[0]
	for _, x := range sheet {
		if x == "Karyawan" {
			name = x
			break
		}
	}
	values, err := f.GetRows(name)
	if err != nil {
		return nil, fmt.Errorf("Sheet Karyawan tidak dapat dibaca")
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("File Excel kosong")
	}
	if len(values) > 1001 {
		return nil, fmt.Errorf("Maksimal 1000 baris per impor")
	}
	for i, v := range importHeaders {
		if i >= len(values[0]) || strings.TrimSpace(values[0][i]) != v {
			return nil, fmt.Errorf("Header kolom %d harus %s. Gunakan template unduhan.", i+1, v)
		}
	}
	existing, err := h.service.Employees(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, x := range existing {
		seen[strings.ToUpper(x.EmployeeNumber)] = true
	}
	companyIDs := map[string]uint64{}
	companyRows, err := h.service.repository.db.QueryContext(ctx, "SELECT id,code FROM companies")
	if err != nil {
		return nil, err
	}
	for companyRows.Next() {
		var id uint64
		var code string
		if err = companyRows.Scan(&id, &code); err != nil {
			companyRows.Close()
			return nil, err
		}
		companyIDs[strings.ToUpper(strings.TrimSpace(code))] = id
	}
	err = companyRows.Err()
	companyRows.Close()
	if err != nil {
		return nil, err
	}
	departmentIDs := map[string]uint64{}
	positionIDs := map[string]struct{ id, department uint64 }{}
	storeIDs := map[string]uint64{}
	departmentRows, err := h.service.repository.db.QueryContext(ctx, "SELECT id,code FROM departments")
	if err != nil {
		return nil, err
	}
	for departmentRows.Next() {
		var id uint64
		var code string
		if err = departmentRows.Scan(&id, &code); err != nil {
			departmentRows.Close()
			return nil, err
		}
		departmentIDs[strings.ToUpper(strings.TrimSpace(code))] = id
	}
	err = departmentRows.Err()
	departmentRows.Close()
	if err != nil {
		return nil, err
	}
	positionRows, err := h.service.repository.db.QueryContext(ctx, "SELECT id,code,COALESCE(department_id,0) FROM positions")
	if err != nil {
		return nil, err
	}
	for positionRows.Next() {
		var id, department uint64
		var code string
		if err = positionRows.Scan(&id, &code, &department); err != nil {
			positionRows.Close()
			return nil, err
		}
		positionIDs[strings.ToUpper(strings.TrimSpace(code))] = struct{ id, department uint64 }{id, department}
	}
	err = positionRows.Err()
	positionRows.Close()
	if err != nil {
		return nil, err
	}
	storeRows, err := h.service.repository.db.QueryContext(ctx, "SELECT id,code FROM stores WHERE status='active' AND deleted_at IS NULL")
	if err != nil {
		return nil, err
	}
	for storeRows.Next() {
		var id uint64
		var code string
		if err = storeRows.Scan(&id, &code); err != nil {
			storeRows.Close()
			return nil, err
		}
		storeIDs[strings.ToUpper(strings.TrimSpace(code))] = id
	}
	err = storeRows.Err()
	storeRows.Close()
	if err != nil {
		return nil, err
	}
	out := []importRow{}
	for index, values := range values[1:] {
		get := func(n int) string {
			if n < len(values) {
				return strings.TrimSpace(values[n])
			}
			return ""
		}
		number := strings.ToUpper(get(0))
		if number == "" && get(1) == "" {
			continue
		}
		status := get(4)
		if status == "" {
			status = "active"
		}
		x := EmployeeInput{EmployeeNumber: number, Name: get(1), Email: get(2), Phone: get(3), Status: status, EmploymentStatus: get(5), JoinedDate: get(6), EmploymentEndedAt: get(7)}
		r := importRow{Line: index + 2, Number: number, Name: x.Name, Result: "Siap", input: x}
		if pt := get(8); pt != "" {
			id, ok := companyIDs[strings.ToUpper(pt)]
			if !ok {
				r.Result = "Perbaiki"
				r.Detail = "Kode PT tidak ditemukan di master PT."
			} else {
				x.CompanyID = id
			}
		}
		if get(9) != "" || get(10) != "" || get(11) != "" || get(12) != "" {
			if get(9) == "" || get(10) == "" || get(11) == "" || get(12) == "" {
				r.Result = "Perbaiki"
				r.Detail = "Penempatan harus lengkap: kode bagian, jabatan, store, dan tanggal mulai."
			} else {
				department, departmentOK := departmentIDs[strings.ToUpper(get(9))]
				position, positionOK := positionIDs[strings.ToUpper(get(10))]
				store, storeOK := storeIDs[strings.ToUpper(get(11))]
				if !departmentOK || !positionOK || !storeOK || position.department != department || !validDate(get(12), false) || !storescope.Allows(ctx, store) {
					r.Result = "Perbaiki"
					r.Detail = "Periksa kode bagian, jabatan, store, hubungan jabatan-bagian, dan tanggal mulai penempatan."
				} else {
					x.DepartmentID = department
					x.PositionID = position.id
					x.StoreID = store
					x.AssignmentStartedAt = get(12)
				}
			}
		}
		r.input = x
		if number == "" || x.Name == "" {
			r.Result = "Perbaiki"
			r.Detail = "NIK dan nama wajib diisi."
		} else if seen[number] {
			r.Result = "Lewati"
			r.Detail = "NIK sudah ada di sistem atau baris sebelumnya."
		} else if invalidEmployee(x) {
			r.Result = "Perbaiki"
			r.Detail = "Periksa status kerja, tanggal, email, atau panjang kolom."
		}
		if number != "" && !seen[number] {
			seen[number] = true
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("Tidak ada baris karyawan untuk diimpor")
	}
	return out, nil
}
