package biz

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	shiftStatusPlanned = "planned"
	shiftStatusOpen    = "open"
	shiftStatusClosed  = "closed"
)

// EnsureShiftPlanSchema adds planned-shift support on existing DBs (init_schema may be off).
func EnsureShiftPlanSchema(db *sql.DB) {
	if db == nil {
		return
	}
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS pd_shift_auto_plan (
		id BIGSERIAL PRIMARY KEY,
		workshop_dept_id INTEGER NOT NULL UNIQUE,
		enabled INTEGER NOT NULL DEFAULT 0,
		date_from TEXT,
		date_to TEXT,
		dates_json TEXT NOT NULL DEFAULT '[]',
		reuse_members INTEGER NOT NULL DEFAULT 1,
		remark TEXT,
		updated_at TEXT NOT NULL DEFAULT NOW()
	)`)
	mergeDuplicateShifts(db)
	_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS uq_pd_shift_workshop_date
		ON pd_shift ((COALESCE(workshop_dept_id,0)), ((biz_date)::date))`)
	RollShiftLifecycle(db)
}

func mergeDuplicateShifts(db *sql.DB) {
	rows, err := db.Query(`
		SELECT COALESCE(workshop_dept_id,0), (biz_date::date)::text, MAX(id), COUNT(1)
		FROM pd_shift
		GROUP BY COALESCE(workshop_dept_id,0), (biz_date::date)
		HAVING COUNT(1) > 1`)
	if err != nil || rows == nil {
		return
	}
	type dup struct {
		ws, keep int64
		date     string
	}
	var dups []dup
	for rows.Next() {
		var ws, keep, n int64
		var date string
		if rows.Scan(&ws, &date, &keep, &n) != nil {
			continue
		}
		dups = append(dups, dup{ws: ws, keep: keep, date: date})
	}
	_ = rows.Close()
	for _, d := range dups {
		mrows, err := db.Query(`SELECT id FROM pd_shift
			WHERE COALESCE(workshop_dept_id,0)=? AND (biz_date::date)=?::date AND id<>?`, d.ws, d.date, d.keep)
		if err != nil || mrows == nil {
			continue
		}
		var dropIDs []int64
		for mrows.Next() {
			var id int64
			if mrows.Scan(&id) == nil {
				dropIDs = append(dropIDs, id)
			}
		}
		_ = mrows.Close()
		for _, id := range dropIDs {
			_, _ = db.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id)
				SELECT ?, employee_id, process_id FROM pd_shift_member WHERE shift_id=?
				ON CONFLICT DO NOTHING`, d.keep, id)
			_, _ = db.Exec(`DELETE FROM pd_shift_member WHERE shift_id=?`, id)
			_, _ = db.Exec(`DELETE FROM pd_shift WHERE id=?`, id)
		}
	}
}

// RollShiftLifecycle closes past shifts and activates today's planned shifts.
func RollShiftLifecycle(db *sql.DB) {
	if db == nil {
		return
	}
	_, _ = db.Exec(`UPDATE pd_shift SET status=? WHERE (biz_date::date) < CURRENT_DATE AND status IN (?,?)`,
		shiftStatusClosed, shiftStatusOpen, shiftStatusPlanned)
	_, _ = db.Exec(`UPDATE pd_shift SET status=? WHERE (biz_date::date) = CURRENT_DATE AND status=?`,
		shiftStatusOpen, shiftStatusPlanned)
	_, _ = db.Exec(`UPDATE pd_shift SET status=? WHERE (biz_date::date) > CURRENT_DATE AND status=?`,
		shiftStatusPlanned, shiftStatusOpen)
}

func shiftToday() string {
	return time.Now().Format("2006-01-02")
}

func shiftStatusForDate(bizDate, today string) string {
	if bizDate > today {
		return shiftStatusPlanned
	}
	return shiftStatusOpen
}

func (s *Services) prepareShiftRuntime() {
	EnsureShiftPlanSchema(s.DB)
	RollShiftLifecycle(s.DB)
	s.applyShiftAutoPlans()
}

func dateInAutoPlan(today, from, to, datesJSON string) bool {
	today = strings.TrimSpace(today)
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	var dates []string
	_ = json.Unmarshal([]byte(strings.TrimSpace(datesJSON)), &dates)
	if len(dates) > 0 {
		for _, d := range dates {
			if strings.TrimSpace(d) == today {
				return true
			}
		}
		return false
	}
	if from == "" && to == "" {
		return true
	}
	if from != "" && today < from {
		return false
	}
	if to != "" && today > to {
		return false
	}
	return from != "" || to != ""
}

func (s *Services) applyShiftAutoPlans() {
	rows, err := s.DB.Query(`SELECT workshop_dept_id, COALESCE(date_from,''), COALESCE(date_to,''), COALESCE(dates_json,'[]'), COALESCE(reuse_members,1), COALESCE(remark,'')
		FROM pd_shift_auto_plan WHERE COALESCE(enabled,0)=1`)
	if err != nil || rows == nil {
		return
	}
	today := shiftToday()
	type plan struct {
		ws           int64
		from, to, js string
		reuse        int
		remark       string
	}
	var plans []plan
	for rows.Next() {
		var p plan
		if rows.Scan(&p.ws, &p.from, &p.to, &p.js, &p.reuse, &p.remark) != nil {
			continue
		}
		plans = append(plans, p)
	}
	_ = rows.Close()
	for _, p := range plans {
		if p.ws <= 0 || !dateInAutoPlan(today, p.from, p.to, p.js) {
			continue
		}
		var exist int64
		_ = s.DB.QueryRow(`SELECT id FROM pd_shift WHERE COALESCE(workshop_dept_id,0)=? AND (biz_date::date)=CURRENT_DATE LIMIT 1`, p.ws).Scan(&exist)
		if exist > 0 {
			continue
		}
		remark := strings.TrimSpace(p.remark)
		if remark == "" {
			remark = "自动开工"
		}
		_, _, _ = s.createOneShift(p.ws, today, remark, p.reuse == 1, 0, nil)
	}
}

func (s *Services) lastShiftWithMembers(workshopID, beforeID int64, beforeDate string) (int64, string) {
	q := `SELECT s.id, s.biz_date FROM pd_shift s
		WHERE COALESCE(s.workshop_dept_id,0)=?
		  AND EXISTS (SELECT 1 FROM pd_shift_member m WHERE m.shift_id=s.id)`
	args := []interface{}{workshopID}
	if beforeDate != "" {
		q += ` AND (s.biz_date::date) < ?::date`
		args = append(args, beforeDate)
	}
	if beforeID > 0 {
		q += ` AND s.id<>?`
		args = append(args, beforeID)
	}
	q += ` ORDER BY (s.biz_date::date) DESC, s.id DESC LIMIT 1`
	var id int64
	var date string
	_ = s.DB.QueryRow(q, args...).Scan(&id, &date)
	return id, date
}

func (s *Services) loadShiftMemberRows(shiftID int64) []gin.H {
	rows, err := s.DB.Query(`SELECT m.id, m.employee_id, m.process_id,
		COALESCE(e.name,''), COALESCE(e.emp_no,''), COALESCE(e.badge_code,''), COALESCE(e.emp_type,''), COALESCE(e.status,''),
		COALESCE(p.name,'')
		FROM pd_shift_member m
		LEFT JOIN hr_employee e ON e.id=m.employee_id
		LEFT JOIN pd_process p ON p.id=m.process_id
		WHERE m.shift_id=? ORDER BY e.name, m.employee_id, m.process_id`, shiftID)
	if err != nil || rows == nil {
		return []gin.H{}
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var mid, eid, pid int64
		var ename, empNo, badge, empType, empStatus, pname string
		if rows.Scan(&mid, &eid, &pid, &ename, &empNo, &badge, &empType, &empStatus, &pname) != nil {
			continue
		}
		if pid == 0 {
			pname = "全工序"
		}
		out = append(out, gin.H{
			"id": mid, "employee_id": eid, "process_id": pid,
			"employee_name": ename, "emp_no": empNo, "badge_code": badge,
			"emp_type": empType, "emp_status": empStatus, "process_name": pname,
		})
	}
	return out
}

func (s *Services) employeeActive(eid int64) bool {
	return employeeActiveQuery(s.DB, eid)
}

func employeeActiveQuery(q interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}, eid int64) bool {
	if eid <= 0 {
		return false
	}
	var n int
	_ = q.QueryRow(`SELECT COUNT(1) FROM hr_employee WHERE id=? AND COALESCE(is_deleted,0)=0 AND COALESCE(status,'')='active'`, eid).Scan(&n)
	return n > 0
}

func (s *Services) processExistsOrAll(pid int64) bool {
	if pid <= 0 {
		return true
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_process WHERE id=? AND COALESCE(is_deleted,0)=0`, pid).Scan(&n)
	return n > 0
}

type shiftRow struct {
	ID, WorkshopID         int64
	DocNo, BizDate, Status string
}

func (s *Services) loadShiftRow(id int64) (shiftRow, bool) {
	var r shiftRow
	err := s.DB.QueryRow(`SELECT id, COALESCE(workshop_dept_id,0), COALESCE(doc_no,''), COALESCE(biz_date,''), COALESCE(status,'')
		FROM pd_shift WHERE id=?`, id).Scan(&r.ID, &r.WorkshopID, &r.DocNo, &r.BizDate, &r.Status)
	if err != nil {
		return r, false
	}
	if len(r.BizDate) >= 10 {
		r.BizDate = r.BizDate[:10]
	}
	return r, true
}

func (s *Services) shiftEditable(r shiftRow) string {
	today := shiftToday()
	if r.Status == shiftStatusClosed {
		return "SHIFT_CLOSED"
	}
	if r.BizDate < today {
		return "SHIFT_DATE_PASSED"
	}
	if r.BizDate == today && r.Status != shiftStatusOpen {
		return "SHIFT_NOT_OPEN"
	}
	if r.BizDate > today && r.Status != shiftStatusPlanned {
		return "SHIFT_NOT_PLANNED"
	}
	return ""
}

func (s *Services) findShiftByWorkshopDate(workshopID int64, bizDate string) int64 {
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM pd_shift WHERE COALESCE(workshop_dept_id,0)=? AND (biz_date::date)=?::date ORDER BY id DESC LIMIT 1`,
		workshopID, bizDate).Scan(&id)
	return id
}

func (s *Services) createOneShift(workshopID int64, bizDate, remark string, reuse bool, fromID int64, employeeIDs []int64) (int64, string, []int64) {
	today := shiftToday()
	if bizDate < today {
		return 0, "SHIFT_DATE_PAST", nil
	}
	if exist := s.findShiftByWorkshopDate(workshopID, bizDate); exist > 0 {
		return exist, "SHIFT_EXISTS", nil
	}
	status := shiftStatusForDate(bizDate, today)
	docNo := fmt.Sprintf("SH%s%04d", strings.ReplaceAll(bizDate, "-", ""), time.Now().UnixNano()%10000)
	src := fromID
	if reuse && src <= 0 {
		src, _ = s.lastShiftWithMembers(workshopID, 0, bizDate)
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, "DB_ERROR:" + err.Error(), nil
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(`INSERT INTO pd_shift(doc_no, workshop_dept_id, biz_date, status, remark) VALUES(?,?,?,?,?)`,
		docNo, workshopID, bizDate, status, remark)
	if err != nil {
		return 0, "DB_ERROR:" + err.Error(), nil
	}
	id, _ := res.LastInsertId()
	if id <= 0 {
		_ = tx.QueryRow(`SELECT id FROM pd_shift WHERE COALESCE(workshop_dept_id,0)=? AND (biz_date::date)=?::date ORDER BY id DESC LIMIT 1`,
			workshopID, bizDate).Scan(&id)
	}
	if id <= 0 {
		return 0, "DB_ERROR:SHIFT_ID", nil
	}
	skipped := []int64{}
	if reuse && src > 0 {
		skipped = s.copyShiftMembersTx(tx, src, id, employeeIDs, employeeIDs != nil)
	}
	if err := tx.Commit(); err != nil {
		return 0, "DB_ERROR:" + err.Error(), nil
	}
	return id, "", skipped
}

func (s *Services) copyShiftMembersTx(tx *sql.Tx, fromID, toID int64, onlyEmployees []int64, filter bool) []int64 {
	allow := map[int64]bool{}
	for _, id := range onlyEmployees {
		allow[id] = true
	}
	rows, err := tx.Query(`SELECT employee_id, process_id FROM pd_shift_member WHERE shift_id=?`, fromID)
	if err != nil || rows == nil {
		return nil
	}
	type mem struct{ eid, pid int64 }
	src := []mem{}
	for rows.Next() {
		var eid, pid int64
		if rows.Scan(&eid, &pid) != nil {
			continue
		}
		src = append(src, mem{eid, pid})
	}
	_ = rows.Close()
	skipped := []int64{}
	seenSkip := map[int64]bool{}
	active := map[int64]bool{}
	for _, m := range src {
		if filter && !allow[m.eid] {
			continue
		}
		ok, seen := active[m.eid]
		if !seen {
			ok = employeeActiveQuery(tx, m.eid)
			active[m.eid] = ok
		}
		if !ok {
			if !seenSkip[m.eid] {
				skipped = append(skipped, m.eid)
				seenSkip[m.eid] = true
			}
			continue
		}
		_, _ = tx.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,?,?) ON CONFLICT DO NOTHING`, toID, m.eid, m.pid)
	}
	return skipped
}

func parseDateList(body map[string]interface{}) []string {
	today := shiftToday()
	seen := map[string]bool{}
	out := []string{}
	add := func(d string) {
		d = strings.TrimSpace(d)
		if len(d) >= 10 {
			d = d[:10]
		}
		if d == "" || seen[d] {
			return
		}
		seen[d] = true
		out = append(out, d)
	}
	if raw, ok := body["biz_dates"]; ok {
		switch v := raw.(type) {
		case []interface{}:
			for _, x := range v {
				add(strOr(x))
			}
		case []string:
			for _, x := range v {
				add(x)
			}
		}
	}
	from, to := strings.TrimSpace(strOr(body["date_from"])), strings.TrimSpace(strOr(body["date_to"]))
	if from != "" && to != "" {
		t0, err0 := time.Parse("2006-01-02", from[:shiftMin(10, len(from))])
		t1, err1 := time.Parse("2006-01-02", to[:shiftMin(10, len(to))])
		if err0 == nil && err1 == nil {
			if t1.Before(t0) {
				t0, t1 = t1, t0
			}
			for d := t0; !d.After(t1); d = d.AddDate(0, 0, 1) {
				add(d.Format("2006-01-02"))
			}
		}
	}
	if len(out) == 0 {
		add(strOrDef(body["biz_date"], today))
	}
	return out
}

func shiftMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *Services) addMemberProcesses(shiftID, employeeID int64, processIDs []int64) (added, skipped int, errMsg string) {
	if !s.employeeActive(employeeID) {
		return 0, 0, "EMPLOYEE_INACTIVE"
	}
	if len(processIDs) == 0 {
		processIDs = []int64{0}
	}
	all := false
	clean := []int64{}
	seen := map[int64]bool{}
	for _, pid := range processIDs {
		if pid < 0 {
			continue
		}
		if pid == 0 {
			all = true
			continue
		}
		if !s.processExistsOrAll(pid) {
			return 0, 0, "PROCESS_NOT_FOUND"
		}
		if !seen[pid] {
			clean = append(clean, pid)
			seen[pid] = true
		}
	}
	if all {
		_, _ = s.DB.Exec(`DELETE FROM pd_shift_member WHERE shift_id=? AND employee_id=?`, shiftID, employeeID)
		_, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,?,0) ON CONFLICT DO NOTHING`, shiftID, employeeID)
		if err != nil {
			return 0, 0, "DB_ERROR:" + err.Error()
		}
		return 1, 0, ""
	}
	var hasAll int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift_member WHERE shift_id=? AND employee_id=? AND process_id=0`, shiftID, employeeID).Scan(&hasAll)
	if hasAll > 0 {
		return 0, 1, ""
	}
	for _, pid := range clean {
		res, err := s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id) VALUES(?,?,?) ON CONFLICT DO NOTHING`, shiftID, employeeID, pid)
		if err != nil {
			return added, skipped, "DB_ERROR:" + err.Error()
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			added++
		} else {
			skipped++
		}
	}
	return added, skipped, ""
}

func (s *Services) replaceEmployeeProcesses(shiftID, employeeID int64, processIDs []int64) string {
	if !s.employeeActive(employeeID) {
		return "EMPLOYEE_INACTIVE"
	}
	_, _ = s.DB.Exec(`DELETE FROM pd_shift_member WHERE shift_id=? AND employee_id=?`, shiftID, employeeID)
	_, _, errMsg := s.addMemberProcesses(shiftID, employeeID, processIDs)
	return errMsg
}

func (s *Services) syncShiftMembersToFuture(src shiftRow) int {
	rows, err := s.DB.Query(`SELECT id FROM pd_shift
		WHERE COALESCE(workshop_dept_id,0)=? AND status=? AND (biz_date::date) > CURRENT_DATE AND id<>?`,
		src.WorkshopID, shiftStatusPlanned, src.ID)
	if err != nil || rows == nil {
		return 0
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		if rows.Scan(&id) != nil {
			continue
		}
		ids = append(ids, id)
	}
	_ = rows.Close()
	n := 0
	for _, id := range ids {
		_, _ = s.DB.Exec(`DELETE FROM pd_shift_member WHERE shift_id=?`, id)
		_, _ = s.DB.Exec(`INSERT INTO pd_shift_member(shift_id, employee_id, process_id)
			SELECT ?, employee_id, process_id FROM pd_shift_member WHERE shift_id=?`, id, src.ID)
		n++
	}
	return n
}

func wantSyncFuture(cBody map[string]interface{}) bool {
	if _, ok := cBody["sync_future"]; !ok {
		return true
	}
	return asBool(cBody["sync_future"])
}
