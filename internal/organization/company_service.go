package organization

import (
	"context"
	"strings"
)

func (s *Service) Companies(ctx context.Context) ([]Company, error) {
	return s.repository.Companies(ctx)
}
func (s *Service) CreateCompany(ctx context.Context, input CompanyInput) error {
	input.Code, input.Name = normalizeText(input.Code, strings.Join(strings.Fields(input.Name), " "))
	if invalidCodeName(input.Code, input.Name) {
		return ErrInvalid
	}
	input.Code = strings.ToUpper(input.Code)
	return dbError(s.repository.CreateCompany(ctx, input))
}
func (s *Service) UpdateCompany(ctx context.Context, id uint64, input CompanyInput) error {
	if _, err := s.repository.Company(ctx, id); err != nil {
		return err
	}
	input.Code, input.Name = normalizeText(input.Code, strings.Join(strings.Fields(input.Name), " "))
	if invalidCodeName(input.Code, input.Name) {
		return ErrInvalid
	}
	input.Code = strings.ToUpper(input.Code)
	return dbError(s.repository.UpdateCompany(ctx, id, input))
}
func (s *Service) DeleteCompany(ctx context.Context, id uint64) error {
	item, err := s.repository.Company(ctx, id)
	if err != nil {
		return err
	}
	if item.EmployeeCount > 0 {
		return ErrInUse
	}
	return dbError(s.repository.DeleteCompany(ctx, id))
}
