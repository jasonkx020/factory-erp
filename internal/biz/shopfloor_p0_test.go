package biz

import (
	"testing"
	"time"
)

func TestWorkerShiftGateRequiresOpenShift(t *testing.T) {
	s := openIssueDB(t)
	for _, stmt := range []string{
		`CREATE TEMP TABLE IF NOT EXISTS pd_shift(
			id BIGSERIAL PRIMARY KEY, doc_no TEXT, workshop_dept_id INTEGER,
			biz_date TEXT, status TEXT DEFAULT 'open', remark TEXT, created_at TIMESTAMPTZ DEFAULT NOW())`,
		`CREATE TEMP TABLE IF NOT EXISTS pd_shift_member(
			id BIGSERIAL PRIMARY KEY, shift_id BIGINT, employee_id BIGINT, process_id BIGINT DEFAULT 0,
			UNIQUE(shift_id, employee_id, process_id))`,
		`CREATE TEMP TABLE IF NOT EXISTS pd_shift_auto_plan(
			id BIGSERIAL PRIMARY KEY, workshop_dept_id INTEGER NOT NULL UNIQUE, enabled INTEGER NOT NULL DEFAULT 0,
			date_from TEXT, date_to TEXT, dates_json TEXT NOT NULL DEFAULT '[]', reuse_members INTEGER NOT NULL DEFAULT 1,
			remark TEXT, updated_at TEXT NOT NULL DEFAULT NOW())`,
		`DELETE FROM pd_shift_member`,
		`DELETE FROM pd_shift`,
		`DELETE FROM pd_shift_auto_plan`,
	} {
		if _, err := s.DB.Exec(stmt); err != nil {
			t.Fatalf("shift schema: %v\n%s", err, stmt)
		}
	}
	if got := s.workerShiftGate(7, 1); got != "SHIFT_NOT_OPEN" {
		t.Fatalf("no open shift: got %q", got)
	}
	if s.workerShiftAuthorized(7, 1) {
		t.Fatal("no open shift must deny issue")
	}

	var sid int64
	if err := s.DB.QueryRow(`INSERT INTO pd_shift(doc_no, biz_date, status) VALUES('SHF-T', CURRENT_DATE, 'open') RETURNING id`).Scan(&sid); err != nil {
		t.Fatal(err)
	}
	if got := s.workerShiftGate(7, 1); got != "SHIFT_NOT_AUTHORIZED" {
		t.Fatalf("open shift without member: got %q", got)
	}
	if _, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,?,0)`, sid, 7); err != nil {
		t.Fatal(err)
	}
	if got := s.workerShiftGate(7, 1); got != "" {
		t.Fatalf("member should pass: got %q", got)
	}
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	var fut int64
	if err := s.DB.QueryRow(`INSERT INTO pd_shift(doc_no, biz_date, status) VALUES('SHF-F', ?, 'planned') RETURNING id`, tomorrow).Scan(&fut); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,?,0)`, fut, 8); err != nil {
		t.Fatal(err)
	}
	if got := s.workerShiftGate(8, 1); got != "SHIFT_NOT_AUTHORIZED" {
		t.Fatalf("planned future member must not issue today: got %q", got)
	}
}

func TestPieceworkDaySettleDateFilter(t *testing.T) {
	s := openIssueDB(t)
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	_, err := s.DB.Exec(`INSERT INTO pd_process_issue(board_id, board_code, trace_code, process_id, step_id, worker_id,
		issue_kg, returned_kg, completed_kg, wage_settled_kg, status, biz_status, work_done_at, created_at)
		VALUES
		(1,'BX-SMOKE','T-ISSUE',1,10,7,10,0,10,0,'closed','work_done', (?::date + TIME '10:00'), (?::date + TIME '09:00')),
		(1,'BX-SMOKE','T-ISSUE',1,10,7,12,0,12,0,'closed','work_done', (?::date + TIME '11:00'), (?::date + TIME '08:00'))`,
		yesterday, yesterday, today, today)
	if err != nil {
		t.Fatalf("insert issues: %v", err)
	}

	countOn := func(bizDate string) int {
		t.Helper()
		var n int
		q := `SELECT COUNT(1) FROM pd_process_issue i
			WHERE COALESCE(i.biz_status,'open')='work_done'
			  AND (i.issue_kg - i.returned_kg - COALESCE(i.completed_kg,0)) <= 0.0005
			  AND (i.issue_kg - i.returned_kg - COALESCE(i.wage_settled_kg,0)) > 0
			  AND ` + pieceworkDaySettleDateSQL
		if err := s.DB.QueryRow(q, bizDate, bizDate).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", bizDate, err)
		}
		return n
	}
	if n := countOn(yesterday); n != 1 {
		t.Fatalf("yesterday settle candidates=%d want 1", n)
	}
	if n := countOn(today); n != 1 {
		t.Fatalf("today settle candidates=%d want 1", n)
	}
}

func TestSeedOpenShiftIncludesTempWorkers(t *testing.T) {
	db := openSmokeDB(t)
	for _, badge := range []string{"EMP-TM", "EMP-TD"} {
		if _, err := db.Exec(`INSERT INTO hr_employee(name, badge_code, emp_no, status) VALUES(?,?,?,'active')`, badge, badge, badge); err != nil {
			t.Fatalf("seed employee %s: %v", badge, err)
		}
	}
	SeedOpenShiftForToday(db)
	var n int
	err := db.QueryRow(`SELECT COUNT(1) FROM pd_shift_member m
		INNER JOIN pd_shift sh ON sh.id=m.shift_id
		INNER JOIN hr_employee e ON e.id=m.employee_id
		WHERE sh.status='open' AND (sh.biz_date::date)=CURRENT_DATE
		  AND e.badge_code IN ('EMP-TM','EMP-TD')`).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("demo shift missing temp workers, got %d", n)
	}
}
