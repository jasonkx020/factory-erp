package biz

import (
	"testing"
	"time"
)

func openShiftPlanTestDB(t *testing.T) *Services {
	t.Helper()
	db := openSmokeDB(t)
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
		`ALTER TABLE hr_employee ADD COLUMN IF NOT EXISTS emp_type TEXT`,
		`ALTER TABLE hr_employee ADD COLUMN IF NOT EXISTS dept_id INTEGER DEFAULT 0`,
		`ALTER TABLE pd_process ADD COLUMN IF NOT EXISTS name TEXT`,
		`ALTER TABLE pd_process ADD COLUMN IF NOT EXISTS is_deleted INTEGER DEFAULT 0`,
		`CREATE TEMP TABLE IF NOT EXISTS sys_department(
			id BIGSERIAL PRIMARY KEY, name TEXT)`,
		`DELETE FROM pd_shift_member`,
		`DELETE FROM pd_shift`,
		`DELETE FROM pd_shift_auto_plan`,
		`DELETE FROM hr_employee`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("schema: %v\n%s", err, stmt)
		}
	}
	return &Services{DB: db, Driver: "postgres"}
}

func TestRollShiftLifecycle(t *testing.T) {
	s := openShiftPlanTestDB(t)
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	today := time.Now().Format("2006-01-02")
	for _, row := range [][]string{
		{"SH-Y", yesterday, "open"},
		{"SH-T", today, "planned"},
		{"SH-F", tomorrow, "open"},
	} {
		if _, err := s.DB.Exec(`INSERT INTO pd_shift(doc_no, workshop_dept_id, biz_date, status) VALUES(?,?,?,?)`, row[0], 9, row[1], row[2]); err != nil {
			t.Fatal(err)
		}
	}
	RollShiftLifecycle(s.DB)
	check := func(doc, want string) {
		t.Helper()
		var st string
		if err := s.DB.QueryRow(`SELECT status FROM pd_shift WHERE doc_no=?`, doc).Scan(&st); err != nil {
			t.Fatal(err)
		}
		if st != want {
			t.Fatalf("%s status=%s want %s", doc, st, want)
		}
	}
	check("SH-Y", "closed")
	check("SH-T", "open")
	check("SH-F", "planned")
}

func TestCreateMultiDayReuseAndSkip(t *testing.T) {
	s := openShiftPlanTestDB(t)
	if _, err := s.DB.Exec(`INSERT INTO hr_employee(id, name, emp_no, badge_code, emp_type, status, is_deleted) VALUES(11,'甲','E11','B11','piece','active',0),(12,'乙','E12','B12','fixed','active',0)`); err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format("2006-01-02")
	d1 := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	d2 := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	var src int64
	if err := s.DB.QueryRow(`INSERT INTO pd_shift(doc_no, workshop_dept_id, biz_date, status) VALUES('SH-SRC',3,?, 'closed') RETURNING id`,
		time.Now().AddDate(0, 0, -1).Format("2006-01-02")).Scan(&src); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,11,0),(?,12,0)`, src, src); err != nil {
		t.Fatal(err)
	}
	id0, msg, _ := s.createOneShift(3, today, "t", true, src, nil)
	if msg != "" {
		t.Fatalf("today: %s", msg)
	}
	id1, msg, _ := s.createOneShift(3, d1, "t", true, src, nil)
	if msg != "" {
		t.Fatalf("d1: %s", msg)
	}
	id2, msg, _ := s.createOneShift(3, d2, "t", true, src, nil)
	if msg != "" {
		t.Fatalf("d2: %s", msg)
	}
	exist, msg, _ := s.createOneShift(3, today, "t", true, src, nil)
	if msg != "SHIFT_EXISTS" || exist != id0 {
		t.Fatalf("skip today exist=%d msg=%s", exist, msg)
	}
	countMembers := func(id int64) int {
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(DISTINCT employee_id) FROM pd_shift_member WHERE shift_id=?`, id).Scan(&n)
		return n
	}
	if countMembers(id0) != 2 || countMembers(id1) != 2 || countMembers(id2) != 2 {
		t.Fatalf("reuse members today=%d d1=%d d2=%d", countMembers(id0), countMembers(id1), countMembers(id2))
	}
	var st0, st1 string
	_ = s.DB.QueryRow(`SELECT status FROM pd_shift WHERE id=?`, id0).Scan(&st0)
	_ = s.DB.QueryRow(`SELECT status FROM pd_shift WHERE id=?`, id1).Scan(&st1)
	if st0 != "open" || st1 != "planned" {
		t.Fatalf("status today=%s future=%s", st0, st1)
	}
}

func TestSyncFutureRosterAndGateIgnoresPlanned(t *testing.T) {
	s := openShiftPlanTestDB(t)
	if _, err := s.DB.Exec(`INSERT INTO hr_employee(id, name, status, is_deleted) VALUES(21,'丙','active',0),(22,'丁','active',0)`); err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format("2006-01-02")
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	var todayID, futID int64
	if err := s.DB.QueryRow(`INSERT INTO pd_shift(doc_no, workshop_dept_id, biz_date, status) VALUES('SH-TD',4,?,'open') RETURNING id`, today).Scan(&todayID); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow(`INSERT INTO pd_shift(doc_no, workshop_dept_id, biz_date, status) VALUES('SH-FU',4,?,'planned') RETURNING id`, tomorrow).Scan(&futID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,21,0),(?,22,0),(?,21,0),(?,22,0)`,
		todayID, todayID, futID, futID); err != nil {
		t.Fatal(err)
	}
	if got := s.workerShiftGate(21, 1); got != "" {
		t.Fatalf("today member should pass: %q", got)
	}
	_, _ = s.DB.Exec(`DELETE FROM pd_shift_member WHERE shift_id=? AND employee_id=?`, todayID, 22)
	src, ok := s.loadShiftRow(todayID)
	if !ok {
		t.Fatal("load today")
	}
	if n := s.syncShiftMembersToFuture(src); n != 1 {
		t.Fatalf("synced=%d", n)
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift_member WHERE shift_id=? AND employee_id=22`, futID).Scan(&n)
	if n != 0 {
		t.Fatal("future roster should drop employee 22")
	}
	_, _ = s.DB.Exec(`UPDATE pd_shift SET status='closed' WHERE id=?`, todayID)
	if got := s.workerShiftGate(21, 1); got != "SHIFT_NOT_OPEN" {
		t.Fatalf("planned future must not open gate: %q", got)
	}
}

func TestAutoPlanCreatesTodayShift(t *testing.T) {
	s := openShiftPlanTestDB(t)
	if _, err := s.DB.Exec(`INSERT INTO hr_employee(id, name, status, is_deleted) VALUES(31,'戊','active',0)`); err != nil {
		t.Fatal(err)
	}
	var src int64
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	if err := s.DB.QueryRow(`INSERT INTO pd_shift(doc_no, workshop_dept_id, biz_date, status) VALUES('SH-PV',5,?,'closed') RETURNING id`, yesterday).Scan(&src); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,31,0)`, src); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO pd_shift_auto_plan(workshop_dept_id, enabled, reuse_members) VALUES(5,1,1)`); err != nil {
		t.Fatal(err)
	}
	s.applyShiftAutoPlans()
	var id int64
	var st string
	if err := s.DB.QueryRow(`SELECT id, status FROM pd_shift WHERE workshop_dept_id=5 AND (biz_date::date)=CURRENT_DATE`).Scan(&id, &st); err != nil {
		t.Fatal(err)
	}
	if st != "open" {
		t.Fatalf("auto today status=%s", st)
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift_member WHERE shift_id=? AND employee_id=31`, id).Scan(&n)
	if n != 1 {
		t.Fatal("auto plan should reuse previous members")
	}
}

func TestDateInAutoPlan(t *testing.T) {
	if !dateInAutoPlan("2026-12-18", "", "", "[]") {
		t.Fatal("empty rule means every day")
	}
	if dateInAutoPlan("2026-12-18", "2026-12-19", "2026-12-31", "[]") {
		t.Fatal("before range")
	}
	if !dateInAutoPlan("2026-12-18", "", "", `["2026-12-18"]`) {
		t.Fatal("specified date")
	}
	if dateInAutoPlan("2026-12-18", "", "", `["2026-12-19"]`) {
		t.Fatal("other specified date")
	}
}
