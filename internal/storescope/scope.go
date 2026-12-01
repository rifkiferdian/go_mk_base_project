package storescope

import (
	"context"
	"strconv"
	"strings"
)

const Key = "mksiaga.authorized-store-scope"

type Scope struct {
	All bool
	IDs []uint64
}

func With(ctx context.Context, scope Scope) context.Context {
	return context.WithValue(ctx, Key, scope)
}

func All(ctx context.Context) bool { s, _ := ctx.Value(Key).(Scope); return s.All }
func Allows(ctx context.Context, id uint64) bool {
	s, ok := ctx.Value(Key).(Scope)
	if !ok {
		return false
	}
	if s.All {
		return true
	}
	for _, v := range s.IDs {
		if v == id && id > 0 {
			return true
		}
	}
	return false
}
func EmployeeSQL(ctx context.Context, employeeColumn string) string {
	if All(ctx) {
		return "1=1"
	}
	return "EXISTS(SELECT 1 FROM employee_assignments scope_assignment WHERE scope_assignment.employee_id=" + employeeColumn + " AND scope_assignment.ended_at IS NULL AND " + SQL(ctx, "scope_assignment.store_id") + ")"
}

// SQL accepts only trusted column expressions supplied by the application.
// Missing scope fails closed; store IDs come from authenticated DB memberships.
func SQL(ctx context.Context, column string) string {
	s, ok := ctx.Value(Key).(Scope)
	if !ok {
		return "1=0"
	}
	if s.All {
		return "1=1"
	}
	var ids []string
	for _, id := range s.IDs {
		if id > 0 {
			ids = append(ids, strconv.FormatUint(id, 10))
		}
	}
	if len(ids) == 0 {
		return "1=0"
	}
	return column + " IN (" + strings.Join(ids, ",") + ")"
}
