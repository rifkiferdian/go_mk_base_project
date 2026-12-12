package employee

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"mksiaga/internal/auth"
	"mksiaga/internal/storescope"
)

type SwapHistory struct {
	ID                                                               uint64
	Date, DisplayDate, SupervisorA, SupervisorB, FromA, FromB, Actor string
	TeamA, TeamB                                                     int
}

type SwapMember struct {
	Number     string `json:"number"`
	Name       string `json:"name"`
	Position   string `json:"position"`
	Department string `json:"department"`
	Store      string `json:"store"`
	From       string `json:"from"`
	To         string `json:"to"`
}

func (h *Handler) SupervisorSwapMembers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	var swap SwapHistory
	err = h.service.repository.db.QueryRowContext(c, `SELECT DATE_FORMAT(sw.effective_date,'%Y-%m-%d'),sw.supervisor_a_name,sw.supervisor_b_name,sw.team_a_count,sw.team_b_count FROM supervisor_swaps sw WHERE sw.id=? AND `+storescope.EmployeeSQL(c, "sw.supervisor_a_employee_id")+` AND `+storescope.EmployeeSQL(c, "sw.supervisor_b_employee_id"), id).Scan(&swap.Date, &swap.SupervisorA, &swap.SupervisorB, &swap.TeamA, &swap.TeamB)
	if errors.Is(err, sql.ErrNoRows) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if err != nil {
		h.fail(c, err)
		return
	}
	query := `SELECT e.employee_number,e.name,p.name,d.name,s.name,
	CASE WHEN old_sa.employee_id=sw.supervisor_a_employee_id THEN sw.supervisor_a_name ELSE sw.supervisor_b_name END,
	CASE WHEN old_sa.employee_id=sw.supervisor_a_employee_id THEN sw.supervisor_b_name ELSE sw.supervisor_a_name END
	FROM supervisor_swaps sw
	JOIN employee_reporting_lines old_rl ON old_rl.ended_at=DATE_SUB(sw.effective_date,INTERVAL 1 DAY)
	JOIN employee_assignments old_sa ON old_sa.id=old_rl.supervisor_assignment_id
	JOIN employee_reporting_lines new_rl ON new_rl.employee_assignment_id=old_rl.employee_assignment_id AND new_rl.started_at=sw.effective_date
	JOIN employee_assignments new_sa ON new_sa.id=new_rl.supervisor_assignment_id
	JOIN employee_assignments member_a ON member_a.id=old_rl.employee_assignment_id
	JOIN employees e ON e.id=member_a.employee_id
	JOIN positions p ON p.id=member_a.position_id
	JOIN departments d ON d.id=member_a.department_id
	JOIN stores s ON s.id=member_a.store_id
	WHERE sw.id=? AND ((old_sa.employee_id=sw.supervisor_a_employee_id AND new_sa.employee_id=sw.supervisor_b_employee_id) OR (old_sa.employee_id=sw.supervisor_b_employee_id AND new_sa.employee_id=sw.supervisor_a_employee_id)) AND ` + storescope.SQL(c, "member_a.store_id") + ` ORDER BY CASE WHEN old_sa.employee_id=sw.supervisor_a_employee_id THEN sw.supervisor_a_name ELSE sw.supervisor_b_name END ASC,e.name ASC,e.employee_number ASC`
	rows, err := h.service.repository.db.QueryContext(c, query, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	defer rows.Close()
	members := []SwapMember{}
	for rows.Next() {
		var member SwapMember
		if err = rows.Scan(&member.Number, &member.Name, &member.Position, &member.Department, &member.Store, &member.From, &member.To); err != nil {
			h.fail(c, err)
			return
		}
		members = append(members, member)
	}
	if err = rows.Err(); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"date": formatSwapDate(swap.Date), "supervisorA": swap.SupervisorA, "supervisorB": swap.SupervisorB, "expected": swap.TeamA + swap.TeamB, "members": members})
}

func (h *Handler) SupervisorSwapHistory(c *gin.Context) {
	date := strings.TrimSpace(c.Query("date"))
	spv := strings.TrimSpace(c.Query("spv"))
	if date != "" && !validDate(date, false) {
		c.Redirect(http.StatusSeeOther, "/master/employee-reporting-lines/swaps")
		return
	}
	query := `SELECT sw.id,DATE_FORMAT(sw.effective_date,'%Y-%m-%d'),sw.supervisor_a_name,sw.supervisor_b_name,sw.from_a,sw.from_b,sw.team_a_count,sw.team_b_count,COALESCE(u.name,'') FROM supervisor_swaps sw LEFT JOIN users u ON u.id=sw.actor_user_id WHERE ` + storescope.EmployeeSQL(c, "sw.supervisor_a_employee_id") + ` AND ` + storescope.EmployeeSQL(c, "sw.supervisor_b_employee_id")
	args := []any{}
	if date != "" {
		query += " AND sw.effective_date=?"
		args = append(args, date)
	}
	if spv != "" {
		query += " AND (sw.supervisor_a_name LIKE ? OR sw.supervisor_b_name LIKE ?)"
		term := "%" + spv + "%"
		args = append(args, term, term)
	}
	query += " ORDER BY sw.effective_date DESC,sw.id DESC"
	rows, err := h.service.repository.db.QueryContext(c, query, args...)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1146 {
			h.render(c, "employee/supervisor_swaps.html", "employee-reporting-lines", gin.H{"Title": "Riwayat Tukar SPV", "Swaps": []SwapHistory{}, "MigrationMissing": true, "FilterDate": date, "FilterSPV": spv})
			return
		}
		h.fail(c, err)
		return
	}
	defer rows.Close()
	items := []SwapHistory{}
	for rows.Next() {
		var x SwapHistory
		if err = rows.Scan(&x.ID, &x.Date, &x.SupervisorA, &x.SupervisorB, &x.FromA, &x.FromB, &x.TeamA, &x.TeamB, &x.Actor); err != nil {
			h.fail(c, err)
			return
		}
		x.DisplayDate = formatSwapDate(x.Date)
		items = append(items, x)
	}
	if err = rows.Err(); err != nil {
		h.fail(c, err)
		return
	}
	affected := 0
	for _, item := range items {
		affected += item.TeamA + item.TeamB
	}
	h.render(c, "employee/supervisor_swaps.html", "employee-reporting-lines", gin.H{"Title": "Riwayat Tukar SPV", "Swaps": items, "SwapCount": len(items), "SPVCount": len(items) * 2, "AffectedCount": affected, "FilterDate": date, "FilterSPV": spv})
}

func (h *Handler) SwapSupervisors(c *gin.Context) {
	if !h.csrf(c, "employee-reporting-lines") {
		return
	}
	a, ea := strconv.ParseUint(c.PostForm("supervisor_a"), 10, 64)
	b, eb := strconv.ParseUint(c.PostForm("supervisor_b"), 10, 64)
	date := c.PostForm("effective_date")
	if ea != nil || eb != nil || a == b || a == 0 || b == 0 || !validDate(date, false) {
		h.redirect(c, "employee-reporting-lines", "error", "invalid")
		return
	}
	actor, _ := auth.CurrentUser(c)
	actorID, _ := strconv.ParseUint(actor.ID, 10, 64)
	if err := h.service.repository.swapSupervisors(c, a, b, date, actorID); err != nil {
		h.result(c, "employee-reporting-lines", dbErr(err), "supervisors-swapped")
		return
	}
	c.Redirect(http.StatusSeeOther, "/master/employee-reporting-lines/swaps?success=swapped")
}

type swapAssignment struct {
	id, employee, position, department, store uint64
	name, departmentName, storeName, start    string
}

func (r *Repository) swapSupervisors(ctx context.Context, aID, bID uint64, date string, actor uint64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	load := func(id uint64) (swapAssignment, error) {
		var x swapAssignment
		err := tx.QueryRowContext(ctx, `SELECT a.id,a.employee_id,a.position_id,a.department_id,a.store_id,e.name,d.name,s.name,DATE_FORMAT(a.started_at,'%Y-%m-%d') FROM employee_assignments a JOIN employees e ON e.id=a.employee_id JOIN departments d ON d.id=a.department_id JOIN stores s ON s.id=a.store_id JOIN positions p ON p.id=a.position_id JOIN job_levels jl ON jl.id=p.job_level_id AND jl.code='supervisor' WHERE a.id=? AND a.ended_at IS NULL FOR UPDATE`, id).Scan(&x.id, &x.employee, &x.position, &x.department, &x.store, &x.name, &x.departmentName, &x.storeName, &x.start)
		return x, err
	}
	if aID > bID {
		aID, bID = bID, aID
	}
	a, err := load(aID)
	if err != nil {
		return err
	}
	b, err := load(bID)
	if err != nil {
		return err
	}
	if a.employee == b.employee || a.store != b.store || a.start >= date || b.start >= date || !storescope.Allows(ctx, a.store) || !storescope.Allows(ctx, b.store) {
		return ErrInvalid
	}
	effective, _ := time.Parse("2006-01-02", date)
	if effective.After(time.Now().In(time.FixedZone("WIB", 7*3600))) {
		return ErrInvalid
	}
	// Each SPV takes the other SPV's position and location as one placement.
	type member struct {
		id    uint64
		start string
	}
	collect := func(supervisor uint64) ([]member, error) {
		rows, e := tx.QueryContext(ctx, `SELECT rl.employee_assignment_id,DATE_FORMAT(rl.started_at,'%Y-%m-%d') FROM employee_reporting_lines rl JOIN employee_assignments ea ON ea.id=rl.employee_assignment_id WHERE rl.supervisor_assignment_id=? AND rl.ended_at IS NULL AND ea.ended_at IS NULL ORDER BY rl.employee_assignment_id FOR UPDATE`, supervisor)
		if e != nil {
			return nil, e
		}
		defer rows.Close()
		out := []member{}
		for rows.Next() {
			var m member
			if e = rows.Scan(&m.id, &m.start); e != nil {
				return nil, e
			}
			out = append(out, m)
		}
		return out, rows.Err()
	}
	teamA, err := collect(a.id)
	if err != nil {
		return err
	}
	teamB, err := collect(b.id)
	if err != nil {
		return err
	}
	type parentLine struct {
		supervisor uint64
		start      string
	}
	loadParent := func(assignment uint64) (parentLine, error) {
		var p parentLine
		err := tx.QueryRowContext(ctx, `SELECT supervisor_assignment_id,DATE_FORMAT(started_at,'%Y-%m-%d') FROM employee_reporting_lines WHERE employee_assignment_id=? AND ended_at IS NULL FOR UPDATE`, assignment).Scan(&p.supervisor, &p.start)
		if err == sql.ErrNoRows {
			return parentLine{}, nil
		}
		return p, err
	}
	parentA, err := loadParent(a.id)
	if err != nil {
		return err
	}
	parentB, err := loadParent(b.id)
	if err != nil {
		return err
	}
	if (parentA.supervisor > 0 && (parentA.start >= date || parentA.supervisor == a.id || parentA.supervisor == b.id)) || (parentB.supervisor > 0 && (parentB.start >= date || parentB.supervisor == a.id || parentB.supervisor == b.id)) {
		return ErrInvalid
	}
	for _, m := range append(append([]member{}, teamA...), teamB...) {
		if m.start >= date || m.id == a.id || m.id == b.id {
			return ErrInvalid
		}
	}
	// Prevent duplicate reporting start dates for reassigned members.
	for _, m := range append(append([]member{}, teamA...), teamB...) {
		var exists bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM employee_reporting_lines WHERE employee_assignment_id=? AND started_at=?)`, m.id, date).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrDuplicate
		}
	}
	end := effective.AddDate(0, 0, -1).Format("2006-01-02")
	for _, old := range []swapAssignment{a, b} {
		if _, err = tx.ExecContext(ctx, `UPDATE employee_assignments SET ended_at=? WHERE id=?`, end, old.id); err != nil {
			return err
		}
	}
	// Existing supervisor reporting history stays tied to the old assignment.
	for _, old := range []swapAssignment{a, b} {
		if _, err = tx.ExecContext(ctx, `UPDATE employee_reporting_lines SET ended_at=? WHERE supervisor_assignment_id=? AND ended_at IS NULL`, end, old.id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE employee_reporting_lines SET ended_at=? WHERE employee_assignment_id=? AND ended_at IS NULL`, end, old.id); err != nil {
			return err
		}
	}
	create := func(old, dest swapAssignment) (uint64, error) {
		res, e := tx.ExecContext(ctx, `INSERT INTO employee_assignments(employee_id,position_id,department_id,store_id,started_at) VALUES(?,?,?,?,?)`, old.employee, dest.position, dest.department, dest.store, date)
		if e != nil {
			return 0, e
		}
		id, e := res.LastInsertId()
		return uint64(id), e
	}
	newA, err := create(a, b)
	if err != nil {
		return err
	}
	newB, err := create(b, a)
	if err != nil {
		return err
	}
	for _, link := range []struct {
		newID  uint64
		parent parentLine
	}{{newA, parentA}, {newB, parentB}} {
		if link.parent.supervisor > 0 {
			if _, err = tx.ExecContext(ctx, `INSERT INTO employee_reporting_lines(employee_assignment_id,supervisor_assignment_id,started_at) VALUES(?,?,?)`, link.newID, link.parent.supervisor, date); err != nil {
				return err
			}
		}
	}
	for _, team := range []struct {
		members    []member
		supervisor uint64
	}{{teamA, newB}, {teamB, newA}} {
		for _, m := range team.members {
			if _, err = tx.ExecContext(ctx, `INSERT INTO employee_reporting_lines(employee_assignment_id,supervisor_assignment_id,started_at) VALUES(?,?,?)`, m.id, team.supervisor, date); err != nil {
				return err
			}
		}
	}
	var actorValue any
	if actor > 0 {
		actorValue = actor
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO supervisor_swaps(effective_date,supervisor_a_employee_id,supervisor_b_employee_id,supervisor_a_name,supervisor_b_name,from_a,from_b,team_a_count,team_b_count,actor_user_id) VALUES(?,?,?,?,?,?,?,?,?,?)`, date, a.employee, b.employee, a.name, b.name, a.departmentName+" / "+a.storeName, b.departmentName+" / "+b.storeName, len(teamA), len(teamB), actorValue)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func formatSwapDate(value string) string {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	months := [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	return date.Format("02") + " " + months[int(date.Month())-1] + " " + date.Format("2006")
}
