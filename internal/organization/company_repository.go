package organization

import "context"

type Company struct {
	ID            uint64
	Code, Name    string
	EmployeeCount int
}
type CompanyInput struct{ Code, Name string }

func (r *Repository) Companies(ctx context.Context) ([]Company, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT c.id,c.code,c.name,COUNT(p.employee_id) FROM companies c LEFT JOIN employee_profiles p ON p.company_id=c.id GROUP BY c.id,c.code,c.name ORDER BY c.name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Company
	for rows.Next() {
		var x Company
		if err = rows.Scan(&x.ID, &x.Code, &x.Name, &x.EmployeeCount); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (r *Repository) Company(ctx context.Context, id uint64) (Company, error) {
	var x Company
	err := r.db.QueryRowContext(ctx, "SELECT c.id,c.code,c.name,(SELECT COUNT(*) FROM employee_profiles p WHERE p.company_id=c.id) FROM companies c WHERE c.id=?", id).Scan(&x.ID, &x.Code, &x.Name, &x.EmployeeCount)
	return x, err
}
func (r *Repository) CreateCompany(ctx context.Context, x CompanyInput) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO companies(code,name) VALUES(?,?)", x.Code, x.Name)
	return err
}
func (r *Repository) UpdateCompany(ctx context.Context, id uint64, x CompanyInput) error {
	_, err := r.db.ExecContext(ctx, "UPDATE companies SET code=?,name=? WHERE id=?", x.Code, x.Name, id)
	return err
}
func (r *Repository) DeleteCompany(ctx context.Context, id uint64) error {
	return deleteByID(ctx, r.db, "DELETE FROM companies WHERE id=?", id)
}
