package assessmentreport

import (
	"context"
	"strconv"
	"strings"

	"mksiaga/internal/auth"
)

type subordinateScopeKey struct{}

func unrestrictedOptionsSQL(ctx context.Context) string {
	if _, restricted := ctx.Value(subordinateScopeKey{}).(uint64); restricted {
		return "1=0"
	}
	return "1=1"
}

func reportContext(ctx context.Context, user auth.SessionUser) context.Context {
	restricted := false
	for _, role := range strings.Split(user.RoleName, ",") {
		switch strings.TrimSpace(role) {
		case "superadmin":
			return ctx
		case "supervisor", "spv":
			restricted = true
		}
	}
	if restricted {
		id, _ := strconv.ParseUint(user.ID, 10, 64)
		return context.WithValue(ctx, subordinateScopeKey{}, id)
	}
	return ctx
}

// Column expressions are internal constants. The only interpolated value is a
// parsed numeric user ID. Missing employee links naturally return no records.
func subordinateSQL(ctx context.Context, employeeColumn string) string {
	id, restricted := ctx.Value(subordinateScopeKey{}).(uint64)
	if !restricted {
		return "1=1"
	}
	return `EXISTS(SELECT 1 FROM users report_user
		JOIN employee_assignments report_supervisor ON report_supervisor.employee_id=report_user.employee_id AND report_supervisor.ended_at IS NULL
		JOIN employee_reporting_lines report_line ON report_line.supervisor_assignment_id=report_supervisor.id AND report_line.ended_at IS NULL
		JOIN employee_assignments report_member ON report_member.id=report_line.employee_assignment_id AND report_member.ended_at IS NULL
		WHERE report_user.id=` + strconv.FormatUint(id, 10) + ` AND report_member.employee_id=` + employeeColumn + `)`
}
