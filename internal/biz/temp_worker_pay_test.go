package biz

import (
	"testing"
)

func TestNormalizePayType(t *testing.T) {
	if normalizePayType(" Daily ") != "daily" {
		t.Fatalf("daily")
	}
	if normalizePayType("piece") != "piece" {
		t.Fatalf("piece")
	}
	if normalizePayType("unknown") != "" {
		t.Fatalf("unknown")
	}
	if payTypeFromEmpType("temp") != "piece" {
		t.Fatalf("temp default piece")
	}
	if payTypeFromEmpType("fixed") != "fixed" {
		t.Fatalf("fixed")
	}
}

func TestTempWorkerYieldEligible(t *testing.T) {
	s := openIssueDB(t)
	setupTempPayTables(t, s)
	if !s.workerYieldEligible(21) {
		t.Fatal("piece temp should be yield eligible")
	}
	if s.workerYieldEligible(22) {
		t.Fatal("daily temp should not lock piece wage")
	}
	if !s.workerYieldEligible(7) {
		t.Fatal("piece worker stays eligible")
	}
}

func TestTempPieceDaySettleAndDailyExcluded(t *testing.T) {
	s := openIssueDB(t)
	setupTempPayTables(t, s)
	_, err := s.DB.Exec(`INSERT INTO pd_process_issue(id, board_id, board_code, trace_code, process_id, step_id, worker_id,
		issue_kg, returned_kg, completed_kg, wage_settled_kg, status, biz_status)
		VALUES
		(901,1,'BX-SMOKE','T-ISSUE',1,10,21,10,0,10,0,'closed','work_done'),
		(902,1,'BX-SMOKE','T-ISSUE',1,10,22,8,0,8,0,'closed','work_done')`)
	if err != nil {
		t.Fatalf("seed issues: %v", err)
	}
	bumpTempSerials(t, s.DB, "pd_process_issue")

	rows, err := s.DB.Query(`SELECT i.worker_id
		FROM pd_process_issue i
		INNER JOIN hr_employee e ON e.id=i.worker_id
		LEFT JOIN pay_worker_profile pw ON pw.employee_id=e.id
		INNER JOIN pd_process p ON p.id=i.process_id
		WHERE COALESCE(i.worker_id,0)>0
		  AND COALESCE(i.biz_status,'open')='work_done'
		  AND (i.issue_kg - i.returned_kg - COALESCE(i.completed_kg,0)) <= 0.0005
		  AND (i.issue_kg - i.returned_kg - COALESCE(i.wage_settled_kg,0)) > 0
		  AND (COALESCE(NULLIF(p.pay_mode,''),'') IN ('weight','piece') OR (COALESCE(NULLIF(p.pay_mode,''),'')='' AND COALESCE(p.is_piecework,0)=1))
		  AND (
			COALESCE(e.emp_type,'')='piece'
			OR (
				COALESCE(e.emp_type,'')='temp'
				AND COALESCE(NULLIF(pw.pay_type,''),'piece') IN ('piece','mixed')
			)
		  )
		  AND i.id IN (901,902)`)
	if err != nil {
		t.Fatalf("day settle select: %v", err)
	}
	defer rows.Close()
	got := map[int64]bool{}
	for rows.Next() {
		var wid int64
		_ = rows.Scan(&wid)
		got[wid] = true
	}
	if !got[21] {
		t.Fatal("piece temp should be included in day settle")
	}
	if got[22] {
		t.Fatal("daily temp must not enter piece day settle")
	}
}

func TestDailyWagePayrollSheet(t *testing.T) {
	s := openIssueDB(t)
	setupTempPayTables(t, s)
	_, _ = s.DB.Exec(`INSERT INTO hr_attendance_record(employee_id, biz_date, check_in_at) VALUES(22,'2099-01-02','08:00')`)
	_, _ = s.DB.Exec(`INSERT INTO pd_process_issue(id, board_id, board_code, process_id, worker_id, issue_kg, created_at)
		VALUES(903,1,'BX-SMOKE',1,22,5,'2099-01-03 09:00:00')`)
	bumpTempSerials(t, s.DB, "pd_process_issue")

	sheetID, _, n, errMsg := s.generatePayrollSheet(2099, 1, 2, 0, 1, true)
	if errMsg != "" {
		t.Fatalf("day sheet: %s", errMsg)
	}
	if n < 1 {
		t.Fatalf("day sheet lines=%d id=%d", n, sheetID)
	}
	var att float64
	if err := s.DB.QueryRow(`SELECT attendance_amount FROM pay_payroll_sheet_line WHERE sheet_id=? AND employee_id=22`, sheetID).Scan(&att); err != nil {
		t.Fatalf("daily line: %v", err)
	}
	if att != 80 {
		t.Fatalf("day wage want 80 got %v", att)
	}

	monthID, _, _, errMsg := s.generatePayrollSheet(2099, 1, 0, 0, 1, true)
	if errMsg != "" {
		t.Fatalf("month sheet: %s", errMsg)
	}
	var monthAtt float64
	if err := s.DB.QueryRow(`SELECT attendance_amount FROM pay_payroll_sheet_line WHERE sheet_id=? AND employee_id=22`, monthID).Scan(&monthAtt); err != nil {
		t.Fatalf("month line: %v", err)
	}
	if monthAtt != 160 {
		t.Fatalf("month wage want 160 (2 days) got %v", monthAtt)
	}
}

func setupTempPayTables(t *testing.T, s *Services) {
	t.Helper()
	stmts := []string{
		`CREATE TEMP TABLE IF NOT EXISTS pay_worker_profile(
			id BIGSERIAL PRIMARY KEY, employee_id INTEGER NOT NULL UNIQUE, pay_type TEXT NOT NULL DEFAULT 'piece',
			monthly_base DOUBLE PRECISION NOT NULL DEFAULT 0, daily_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
			bank_account TEXT, tax_no TEXT, status TEXT NOT NULL DEFAULT 'active')`,
		`CREATE TEMP TABLE IF NOT EXISTS hr_attendance_record(
			id BIGSERIAL PRIMARY KEY, employee_id INTEGER NOT NULL, biz_date TEXT NOT NULL,
			check_in_at TEXT, UNIQUE(employee_id, biz_date))`,
		`CREATE TEMP TABLE IF NOT EXISTS hr_attendance_month_stat(
			employee_id INTEGER, year INTEGER, month INTEGER, work_days DOUBLE PRECISION DEFAULT 0, late_times DOUBLE PRECISION DEFAULT 0)`,
		`CREATE TEMP TABLE IF NOT EXISTS int_piecework_entry(
			id BIGSERIAL PRIMARY KEY, worker_id INTEGER, biz_date TEXT, amount DOUBLE PRECISION DEFAULT 0)`,
		`CREATE TEMP TABLE IF NOT EXISTS pay_commission_calc(
			id BIGSERIAL PRIMARY KEY, employee_id INTEGER, period TEXT, commission_amount DOUBLE PRECISION DEFAULT 0)`,
		`CREATE TEMP TABLE IF NOT EXISTS pay_payroll_sheet(
			id BIGSERIAL PRIMARY KEY, doc_no TEXT NOT NULL UNIQUE, period_year INTEGER NOT NULL, period_month INTEGER NOT NULL,
			period_day INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'draft', workshop_dept_id INTEGER,
			calc_at TEXT, created_by INTEGER, created_at TEXT DEFAULT NOW())`,
		`CREATE TEMP TABLE IF NOT EXISTS pay_payroll_sheet_line(
			id BIGSERIAL PRIMARY KEY, sheet_id INTEGER NOT NULL, employee_id INTEGER NOT NULL, emp_type TEXT,
			piece_amount DOUBLE PRECISION DEFAULT 0, attendance_amount DOUBLE PRECISION DEFAULT 0,
			commission_amount DOUBLE PRECISION DEFAULT 0, adjust_amount DOUBLE PRECISION DEFAULT 0,
			total_amount DOUBLE PRECISION DEFAULT 0, UNIQUE(sheet_id, employee_id))`,
		`CREATE TEMP TABLE IF NOT EXISTS pay_payroll_adjust(
			id BIGSERIAL PRIMARY KEY, sheet_id INTEGER, employee_id INTEGER, adjust_type TEXT, amount DOUBLE PRECISION, reason TEXT)`,
		`CREATE TEMP TABLE IF NOT EXISTS pay_payroll_calc_log(
			id BIGSERIAL PRIMARY KEY, doc_no TEXT, period_ym TEXT, sheet_id INTEGER, status TEXT, summary_json TEXT)`,
		`CREATE TEMP TABLE IF NOT EXISTS hr_employee_department(employee_id INTEGER, dept_id INTEGER, is_primary INTEGER DEFAULT 1)`,
		`INSERT INTO hr_employee(id, name, badge_code, emp_no, emp_type, status) VALUES
			(21,'临时计件','BADGE-TM','E21','temp','active') ON CONFLICT (id) DO UPDATE SET emp_type='temp'`,
		`INSERT INTO hr_employee(id, name, badge_code, emp_no, emp_type, status) VALUES
			(22,'临时日工','BADGE-TD','E22','temp','active') ON CONFLICT (id) DO UPDATE SET emp_type='temp'`,
		`INSERT INTO pay_worker_profile(employee_id, pay_type, daily_rate, status) VALUES
			(21,'piece',0,'active') ON CONFLICT (employee_id) DO UPDATE SET pay_type='piece', daily_rate=0`,
		`INSERT INTO pay_worker_profile(employee_id, pay_type, daily_rate, status) VALUES
			(22,'daily',80,'active') ON CONFLICT (employee_id) DO UPDATE SET pay_type='daily', daily_rate=80`,
	}
	for _, q := range stmts {
		if _, err := s.DB.Exec(q); err != nil {
			t.Fatalf("temp pay schema: %v\n%s", err, q)
		}
	}
	bumpTempSerials(t, s.DB, "hr_employee", "pay_worker_profile", "hr_attendance_record",
		"int_piecework_entry", "pay_commission_calc", "pay_payroll_sheet", "pay_payroll_sheet_line",
		"pay_payroll_adjust", "pay_payroll_calc_log")
}
