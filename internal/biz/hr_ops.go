package biz

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/middleware"
)

// EnsureHROpsSchema is a no-op: schema owned by migrations/erp.
func EnsureHROpsSchema(db *sql.DB) {
	_ = db
}

func ensureHROpsTables(db *sql.DB) {
	_ = db
	return
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS hr_shift (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  start_time TEXT NOT NULL,
  end_time TEXT NOT NULL,
  workshop_dept_id INTEGER,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_attendance_rule (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  shift_id INTEGER,
  late_minutes INTEGER NOT NULL DEFAULT 0,
  early_minutes INTEGER NOT NULL DEFAULT 0,
  rule_json TEXT,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_attendance_record (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  employee_id INTEGER NOT NULL,
  biz_date TEXT NOT NULL,
  check_in_at TEXT,
  check_out_at TEXT,
  shift_id INTEGER,
  source TEXT,
  created_at TEXT NOT NULL DEFAULT (NOW()),
  UNIQUE(employee_id, biz_date)
)`,
		`CREATE TABLE IF NOT EXISTS hr_leave_request (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_no TEXT NOT NULL UNIQUE,
  employee_id INTEGER NOT NULL,
  leave_type TEXT NOT NULL,
  start_at TEXT NOT NULL,
  end_at TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'draft',
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_overtime_patch (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  doc_no TEXT NOT NULL UNIQUE,
  employee_id INTEGER NOT NULL,
  biz_type TEXT NOT NULL,
  biz_date TEXT NOT NULL,
  minutes INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'draft',
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_attendance_month_stat (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  employee_id INTEGER NOT NULL,
  year INTEGER NOT NULL,
  month INTEGER NOT NULL,
  work_days REAL NOT NULL DEFAULT 0,
  late_times INTEGER NOT NULL DEFAULT 0,
  ot_hours REAL NOT NULL DEFAULT 0,
  leave_days REAL NOT NULL DEFAULT 0,
  UNIQUE(employee_id, year, month)
)`,
		`CREATE TABLE IF NOT EXISTS hr_performance_scheme (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  scheme_json TEXT NOT NULL DEFAULT '{}',
  status TEXT NOT NULL DEFAULT 'active',
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_performance_result (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  scheme_id INTEGER NOT NULL,
  employee_id INTEGER NOT NULL,
  period TEXT NOT NULL,
  score REAL,
  amount REAL,
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_attendance_perf_summary (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  employee_id INTEGER NOT NULL,
  period TEXT NOT NULL,
  attendance_score REAL,
  perf_score REAL,
  summary_json TEXT,
  UNIQUE(employee_id, period)
)`,
		`CREATE TABLE IF NOT EXISTS hr_visit_record (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  employee_id INTEGER NOT NULL,
  customer_id INTEGER,
  visit_at TEXT NOT NULL,
  content TEXT,
  location TEXT,
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_memo (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  owner_user_id INTEGER NOT NULL,
  title TEXT NOT NULL,
  content TEXT,
  biz_date TEXT,
  scope_type TEXT NOT NULL DEFAULT 'hr',
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`CREATE TABLE IF NOT EXISTS hr_employee_journal (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  employee_id INTEGER NOT NULL,
  biz_date TEXT NOT NULL,
  content TEXT NOT NULL,
  created_at TEXT NOT NULL DEFAULT (NOW())
)`,
		`ALTER TABLE hr_offboard ADD COLUMN offboard_date TEXT`,
	}
	for _, q := range stmts {
		_, _ = db.Exec(q)
	}
	// seed default shift + rule if empty
	var n int
	_ = db.QueryRow(`SELECT COUNT(1) FROM hr_shift`).Scan(&n)
	if n == 0 {
		_, _ = db.Exec(`INSERT INTO hr_shift(code, name, start_time, end_time, workshop_dept_id, status) VALUES('S1','白班','08:00','17:00',NULL,'active')`)
		_, _ = db.Exec(`INSERT INTO hr_shift(code, name, start_time, end_time, workshop_dept_id, status) VALUES('S2','夜班','20:00','05:00',NULL,'active')`)
	}
	_ = db.QueryRow(`SELECT COUNT(1) FROM hr_attendance_rule`).Scan(&n)
	if n == 0 {
		var sid int64
		_ = db.QueryRow(`SELECT id FROM hr_shift ORDER BY id LIMIT 1`).Scan(&sid)
		_, _ = db.Exec(`INSERT INTO hr_attendance_rule(name, shift_id, late_minutes, early_minutes, status) VALUES('默认考勤规则',?,10,10,'active')`, sid)
	}
}

// handleHROps dispatches remaining HR modules (shifts, attendance, leave, etc.).
func (s *Services) handleHROps(c *gin.Context, method, openapiPath, action string) bool {
	ensureHROpsTables(s.DB)
	switch {
	case strings.HasPrefix(openapiPath, "/api/v1/hr/departments"):
		return s.handleDepartments(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/work-teams"):
		return s.handleWorkTeams(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/shifts"):
		return s.handleShifts(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/attendance/rules"):
		return s.handleAttendanceRules(c, method, action)
	case strings.Contains(openapiPath, "/attendance/geofences"):
		return s.handleAttendanceGeofences(c, method, action)
	case strings.Contains(openapiPath, "/attendance/records"):
		return s.handleAttendanceRecords(c, method, action, openapiPath)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/leave-requests"):
		return s.handleLeaveRequests(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/overtime-patches"):
		return s.handleOvertimePatches(c, method, action, openapiPath)
	case strings.Contains(openapiPath, "/attendance/month-stats"):
		return s.handleMonthStats(c, method, action, openapiPath)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/performance/schemes"):
		return s.handlePerfSchemes(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/performance/results"):
		return s.handlePerfResults(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/attendance-perf-summaries"):
		return s.handleAttPerfSummaries(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/visits"):
		return s.handleVisits(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/memos"):
		return s.handleMemos(c, method, action)
	case strings.HasPrefix(openapiPath, "/api/v1/hr/employee-journals"):
		return s.handleJournals(c, method, action)
	}
	return false
}

func ensureShiftSlotColumns(db *sql.DB) {
	if db == nil {
		return
	}
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS am_start TEXT`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS am_end TEXT`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS rest_start TEXT`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS rest_end TEXT`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS pm_start TEXT`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS pm_end TEXT`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS require_geofence INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS late_minutes INTEGER NOT NULL DEFAULT 10`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS early_minutes INTEGER NOT NULL DEFAULT 10`)
	_, _ = db.Exec(`ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS is_default INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE hr_attendance_month_stat ADD COLUMN IF NOT EXISTS early_times INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`UPDATE hr_shift SET am_start = start_time WHERE COALESCE(am_start, '') = '' AND COALESCE(start_time, '') <> ''`)
	_, _ = db.Exec(`UPDATE hr_shift SET am_end = end_time WHERE COALESCE(am_end, '') = '' AND COALESCE(end_time, '') <> ''`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS hr_shift_geofence (
  shift_id BIGINT NOT NULL,
  geofence_id BIGINT NOT NULL,
  PRIMARY KEY (shift_id, geofence_id)
)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_hr_shift_geofence_fence ON hr_shift_geofence(geofence_id)`)
	// ensure one default punch shift
	var defN int
	_ = db.QueryRow(`SELECT COUNT(1) FROM hr_shift WHERE COALESCE(is_default,0)=1`).Scan(&defN)
	if defN == 0 {
		_, _ = db.Exec(`UPDATE hr_shift SET is_default=1 WHERE id=(SELECT id FROM hr_shift WHERE status='active' ORDER BY id LIMIT 1)`)
	}
}

func parseGeofenceIDs(body map[string]interface{}) []int64 {
	raw, ok := body["geofence_ids"]
	if !ok || raw == nil {
		// also accept single geofence_id
		if id, ok := asInt64(body["geofence_id"]); ok && id > 0 {
			return []int64{id}
		}
		return nil
	}
	out := []int64{}
	switch t := raw.(type) {
	case []interface{}:
		for _, v := range t {
			if id, ok := asInt64(v); ok && id > 0 {
				out = append(out, id)
			}
		}
	case []float64:
		for _, v := range t {
			if v > 0 {
				out = append(out, int64(v))
			}
		}
	}
	return out
}

func (s *Services) loadShiftGeofenceLinks(shiftID int64) (ids []int64, names []string) {
	rows, err := s.DB.Query(`SELECT g.id, g.name FROM hr_shift_geofence sg
		INNER JOIN hr_attendance_geofence g ON g.id=sg.geofence_id
		WHERE sg.shift_id=? ORDER BY g.id`, shiftID)
	if err != nil {
		return nil, nil
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if rows.Scan(&id, &name) == nil {
			ids = append(ids, id)
			names = append(names, name)
		}
	}
	return ids, names
}

func (s *Services) replaceShiftGeofences(shiftID int64, fenceIDs []int64) {
	_, _ = s.DB.Exec(`DELETE FROM hr_shift_geofence WHERE shift_id=?`, shiftID)
	for _, fid := range fenceIDs {
		_, _ = s.DB.Exec(`INSERT INTO hr_shift_geofence(shift_id, geofence_id) VALUES(?,?)
			ON CONFLICT DO NOTHING`, shiftID, fid)
	}
}

func (s *Services) enrichShiftGeofences(row gin.H, shiftID int64) {
	ids, names := s.loadShiftGeofenceLinks(shiftID)
	if ids == nil {
		ids = []int64{}
	}
	if names == nil {
		names = []string{}
	}
	row["geofence_ids"] = ids
	row["geofence_names"] = names
	row["geofence_label"] = strings.Join(names, "、")
}

func normalizeHHMM(v string, def string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	if len(v) >= 5 {
		return v[:5]
	}
	return v
}

// resolveShiftSlots: am required; rest/pm optional; sync legacy start_time/end_time.
func resolveShiftSlots(body map[string]interface{}) (amStart, amEnd, restStart, restEnd, pmStart, pmEnd, startTime, endTime string) {
	amStart = normalizeHHMM(strOr(body["am_start"]), "")
	amEnd = normalizeHHMM(strOr(body["am_end"]), "")
	if amStart == "" {
		amStart = normalizeHHMM(strOr(body["start_time"]), "08:00")
	}
	if amEnd == "" {
		amEnd = normalizeHHMM(strOr(body["end_time"]), "12:00")
	}
	restStart = normalizeHHMM(strOr(body["rest_start"]), "")
	restEnd = normalizeHHMM(strOr(body["rest_end"]), "")
	pmStart = normalizeHHMM(strOr(body["pm_start"]), "")
	pmEnd = normalizeHHMM(strOr(body["pm_end"]), "")
	startTime = amStart
	if pmEnd != "" {
		endTime = pmEnd
	} else {
		endTime = amEnd
	}
	return
}

func shiftRowJSON(id int64, code, name, st, et, amS, amE, restS, restE, pmS, pmE string, wid int64, status string, requireGeofence bool, lateMin, earlyMin int, isDefault bool) gin.H {
	if amS == "" {
		amS = st
	}
	if amE == "" {
		amE = et
	}
	return gin.H{
		"id": id, "code": code, "name": name,
		"start_time": st, "end_time": et,
		"am_start": amS, "am_end": amE,
		"rest_start": restS, "rest_end": restE,
		"pm_start": pmS, "pm_end": pmE,
		"require_geofence": requireGeofence,
		"require_geofence_label": map[bool]string{true: "已开启", false: "未开启"}[requireGeofence],
		"late_minutes": lateMin, "early_minutes": earlyMin,
		"is_default": isDefault,
		"workshop_dept_id": wid, "status": status,
	}
}

func bodyLateEarly(body map[string]interface{}, defLate, defEarly int) (late, early int) {
	late, early = defLate, defEarly
	if v, ok := asInt64(body["late_minutes"]); ok {
		late = int(v)
	}
	if v, ok := asInt64(body["early_minutes"]); ok {
		early = int(v)
	}
	if late < 0 {
		late = 0
	}
	if early < 0 {
		early = 0
	}
	return
}

func (s *Services) setShiftDefault(id int64, wantDefault bool) error {
	if !wantDefault {
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_shift WHERE COALESCE(is_default,0)=1 AND id<>?`, id).Scan(&n)
		var cur int
		_ = s.DB.QueryRow(`SELECT COALESCE(is_default,0) FROM hr_shift WHERE id=?`, id).Scan(&cur)
		if cur == 1 && n == 0 {
			return fmt.Errorf("LAST_DEFAULT_SHIFT")
		}
		_, err := s.DB.Exec(`UPDATE hr_shift SET is_default=0 WHERE id=?`, id)
		return err
	}
	_, _ = s.DB.Exec(`UPDATE hr_shift SET is_default=0 WHERE id<>?`, id)
	_, err := s.DB.Exec(`UPDATE hr_shift SET is_default=1 WHERE id=?`, id)
	return err
}

func bodyRequireGeofence(body map[string]interface{}, def bool) bool {
	if _, ok := body["require_geofence"]; !ok {
		return def
	}
	return asBool(body["require_geofence"])
}

func (s *Services) handleShifts(c *gin.Context, method, action string) bool {
	ensureShiftSlotColumns(s.DB)
	switch action {
	case "list":
		ensureAttendanceGeofenceSchema(s.DB)
		rows, err := s.DB.Query(`SELECT id, code, name, start_time, end_time,
			COALESCE(am_start,''), COALESCE(am_end,''), COALESCE(rest_start,''), COALESCE(rest_end,''),
			COALESCE(pm_start,''), COALESCE(pm_end,''), COALESCE(workshop_dept_id,0), status,
			COALESCE(require_geofence,0), COALESCE(late_minutes,10), COALESCE(early_minutes,10), COALESCE(is_default,0)
			FROM hr_shift ORDER BY id`)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		for rows.Next() {
			var id, wid int64
			var reqFence, lateMin, earlyMin, isDef int
			var code, name, st, et, amS, amE, restS, restE, pmS, pmE, status string
			_ = rows.Scan(&id, &code, &name, &st, &et, &amS, &amE, &restS, &restE, &pmS, &pmE, &wid, &status, &reqFence, &lateMin, &earlyMin, &isDef)
			row := shiftRowJSON(id, code, name, st, et, amS, amE, restS, restE, pmS, pmE, wid, status, reqFence == 1, lateMin, earlyMin, isDef == 1)
			s.enrichShiftGeofences(row, id)
			list = append(list, row)
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		ensureAttendanceGeofenceSchema(s.DB)
		body := bindBody(c)
		code, name := strOr(body["code"]), strOr(body["name"])
		if code == "" || name == "" {
			api.FailJSON(c, "CODE_NAME_REQUIRED")
			return true
		}
		amS, amE, restS, restE, pmS, pmE, st, et := resolveShiftSlots(body)
		wid := s.resolveWorkshopDeptID(body, false)
		reqFence := bodyRequireGeofence(body, false)
		reqInt := 0
		if reqFence {
			reqInt = 1
		}
		lateMin, earlyMin := bodyLateEarly(body, 10, 10)
		wantDef := asBool(body["is_default"])
		var defCount int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_shift WHERE COALESCE(is_default,0)=1`).Scan(&defCount)
		if defCount == 0 {
			wantDef = true
		}
		defInt := 0
		if wantDef {
			defInt = 1
			_, _ = s.DB.Exec(`UPDATE hr_shift SET is_default=0`)
		}
		res, err := s.DB.Exec(`INSERT INTO hr_shift(code, name, start_time, end_time, am_start, am_end, rest_start, rest_end, pm_start, pm_end, require_geofence, late_minutes, early_minutes, is_default, workshop_dept_id, status)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'active')`,
			code, name, st, et, nullStr(amS), nullStr(amE), nullStr(restS), nullStr(restE), nullStr(pmS), nullStr(pmE), reqInt, lateMin, earlyMin, defInt, nullIf0(wid))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		if _, has := body["geofence_ids"]; has {
			s.replaceShiftGeofences(id, parseGeofenceIDs(body))
		} else if _, has := body["geofence_id"]; has {
			s.replaceShiftGeofences(id, parseGeofenceIDs(body))
		}
		row := shiftRowJSON(id, code, name, st, et, amS, amE, restS, restE, pmS, pmE, wid, "active", reqFence, lateMin, earlyMin, wantDef)
		s.enrichShiftGeofences(row, id)
		api.OK(c, row)
		return true
	case "get":
		ensureAttendanceGeofenceSchema(s.DB)
		id := paramID(c)
		var code, name, st, et, amS, amE, restS, restE, pmS, pmE, status string
		var wid int64
		var reqFence, lateMin, earlyMin, isDef int
		err := s.DB.QueryRow(`SELECT code, name, start_time, end_time,
			COALESCE(am_start,''), COALESCE(am_end,''), COALESCE(rest_start,''), COALESCE(rest_end,''),
			COALESCE(pm_start,''), COALESCE(pm_end,''), COALESCE(workshop_dept_id,0), status,
			COALESCE(require_geofence,0), COALESCE(late_minutes,10), COALESCE(early_minutes,10), COALESCE(is_default,0)
			FROM hr_shift WHERE id=?`, id).
			Scan(&code, &name, &st, &et, &amS, &amE, &restS, &restE, &pmS, &pmE, &wid, &status, &reqFence, &lateMin, &earlyMin, &isDef)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		row := shiftRowJSON(id, code, name, st, et, amS, amE, restS, restE, pmS, pmE, wid, status, reqFence == 1, lateMin, earlyMin, isDef == 1)
		s.enrichShiftGeofences(row, id)
		api.OK(c, row)
		return true
	case "update":
		ensureAttendanceGeofenceSchema(s.DB)
		id := paramID(c)
		body := bindBody(c)
		amS, amE, restS, restE, pmS, pmE, st, et := resolveShiftSlots(body)
		hasSlot := body["am_start"] != nil || body["am_end"] != nil || body["rest_start"] != nil || body["rest_end"] != nil ||
			body["pm_start"] != nil || body["pm_end"] != nil || body["start_time"] != nil || body["end_time"] != nil
		hasReq := body["require_geofence"] != nil
		reqInt := 0
		if bodyRequireGeofence(body, false) {
			reqInt = 1
		}
		lateMin, earlyMin := bodyLateEarly(body, 10, 10)
		hasThresh := body["late_minutes"] != nil || body["early_minutes"] != nil
		if hasSlot {
			q := `UPDATE hr_shift SET name=COALESCE(NULLIF(?,''),name),
				start_time=?, end_time=?, am_start=?, am_end=?, rest_start=?, rest_end=?, pm_start=?, pm_end=?,
				workshop_dept_id=COALESCE(?,workshop_dept_id), status=COALESCE(NULLIF(?,''),status)`
			args := []interface{}{strOr(body["name"]), st, et, nullStr(amS), nullStr(amE), nullStr(restS), nullStr(restE), nullStr(pmS), nullStr(pmE),
				nullIf0(hrInt(body["workshop_dept_id"])), strOr(body["status"])}
			if hasReq {
				q += `, require_geofence=?`
				args = append(args, reqInt)
			}
			if hasThresh {
				q += `, late_minutes=?, early_minutes=?`
				args = append(args, lateMin, earlyMin)
			}
			q += ` WHERE id=?`
			args = append(args, id)
			if _, err := s.DB.Exec(q, args...); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		} else {
			q := `UPDATE hr_shift SET name=COALESCE(NULLIF(?,''),name),
				workshop_dept_id=COALESCE(?,workshop_dept_id), status=COALESCE(NULLIF(?,''),status)`
			args := []interface{}{strOr(body["name"]), nullIf0(hrInt(body["workshop_dept_id"])), strOr(body["status"])}
			if hasReq {
				q += `, require_geofence=?`
				args = append(args, reqInt)
			}
			if hasThresh {
				q += `, late_minutes=?, early_minutes=?`
				args = append(args, lateMin, earlyMin)
			}
			q += ` WHERE id=?`
			args = append(args, id)
			if _, err := s.DB.Exec(q, args...); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		if body["is_default"] != nil {
			if err := s.setShiftDefault(id, asBool(body["is_default"])); err != nil {
				api.FailJSON(c, err.Error())
				return true
			}
		}
		if _, has := body["geofence_ids"]; has {
			s.replaceShiftGeofences(id, parseGeofenceIDs(body))
		} else if _, has := body["geofence_id"]; has {
			s.replaceShiftGeofences(id, parseGeofenceIDs(body))
		}
		api.OK(c, gin.H{"id": id})
		return true
	case "delete":
		id := paramID(c)
		_, _ = s.DB.Exec(`UPDATE hr_shift SET status='inactive' WHERE id=?`, id)
		api.OK(c, gin.H{"id": id, "status": "inactive"})
		return true
	}
	return true
}

func hrInt(v interface{}) int64 {
	n, _ := asInt64(v)
	return n
}

func (s *Services) handleAttendanceRules(c *gin.Context, method, action string) bool {
	// 已废弃：阈值与默认班次改在班次管理；保留 list/get 只读兼容
	switch action {
	case "list":
		api.OK(c, gin.H{"list": []gin.H{}, "total": 0, "deprecated": true, "hint": "请在班次管理配置迟到/早退阈值与默认班次"})
		return true
	case "get":
		api.FailJSON(c, "ATTENDANCE_RULE_DEPRECATED:请在班次管理配置")
		return true
	case "create", "update", "delete":
		api.FailJSON(c, "ATTENDANCE_RULE_DEPRECATED:请在班次管理配置迟到/早退阈值与默认班次")
		return true
	}
	return true
}

type shiftAttMeta struct {
	AmStart     string
	PmEnd       string
	LateMinutes int
	EarlyMinutes int
}

func (s *Services) loadShiftAttMeta(shiftID int64) shiftAttMeta {
	ensureShiftSlotColumns(s.DB)
	if shiftID <= 0 {
		shiftID = s.defaultAttendanceShiftID()
	}
	meta := shiftAttMeta{AmStart: "08:00", PmEnd: "18:00", LateMinutes: 10, EarlyMinutes: 10}
	if shiftID <= 0 {
		return meta
	}
	var am, pm, st, et string
	var late, early int
	err := s.DB.QueryRow(`SELECT COALESCE(NULLIF(am_start,''), start_time, '08:00'),
		COALESCE(NULLIF(pm_end,''), NULLIF(end_time,''), NULLIF(am_end,''), '18:00'),
		COALESCE(start_time,''), COALESCE(end_time,''),
		COALESCE(late_minutes,10), COALESCE(early_minutes,10)
		FROM hr_shift WHERE id=?`, shiftID).Scan(&am, &pm, &st, &et, &late, &early)
	if err != nil {
		return meta
	}
	meta.AmStart = normalizeHHMM(am, "08:00")
	meta.PmEnd = normalizeHHMM(pm, "18:00")
	meta.LateMinutes = late
	meta.EarlyMinutes = early
	return meta
}

func enrichAttendanceException(row gin.H, cin, cout, bizDate string, meta shiftAttMeta) {
	missingIn := strings.TrimSpace(cin) == ""
	missingOut := strings.TrimSpace(cout) == ""
	isLate, isEarly := false, false
	if !missingIn {
		cutoff := addMinutesHHMM(meta.AmStart, meta.LateMinutes)
		isLate = cin > (bizDate + " " + cutoff + ":00")
	}
	if !missingOut {
		earlyCutoff := addMinutesHHMM(meta.PmEnd, -meta.EarlyMinutes)
		isEarly = cout < (bizDate + " " + earlyCutoff + ":00")
	}
	labels := []string{}
	if missingIn {
		labels = append(labels, "缺上班")
	}
	if missingOut {
		labels = append(labels, "缺下班")
	}
	if isLate {
		labels = append(labels, "迟到")
	}
	if isEarly {
		labels = append(labels, "早退")
	}
	row["is_late"] = isLate
	row["is_early"] = isEarly
	row["missing_in"] = missingIn
	row["missing_out"] = missingOut
	row["exception_label"] = strings.Join(labels, "、")
}

func leaveCalendarDays(startAt, endAt string) float64 {
	startDay := strings.TrimSpace(startAt)
	endDay := strings.TrimSpace(endAt)
	if len(startDay) >= 10 {
		startDay = startDay[:10]
	}
	if len(endDay) >= 10 {
		endDay = endDay[:10]
	}
	if startDay == "" || endDay == "" {
		return 0
	}
	s, err1 := time.ParseInLocation("2006-01-02", startDay, time.Local)
	e, err2 := time.ParseInLocation("2006-01-02", endDay, time.Local)
	if err1 != nil || err2 != nil {
		return 0
	}
	if e.Before(s) {
		return 0
	}
	return float64(int(e.Sub(s).Hours()/24) + 1)
}

func leaveDaysInMonth(startAt, endAt string, year, month int64) float64 {
	startDay := strings.TrimSpace(startAt)
	endDay := strings.TrimSpace(endAt)
	if len(startDay) >= 10 {
		startDay = startDay[:10]
	}
	if len(endDay) >= 10 {
		endDay = endDay[:10]
	}
	s, err1 := time.ParseInLocation("2006-01-02", startDay, time.Local)
	e, err2 := time.ParseInLocation("2006-01-02", endDay, time.Local)
	if err1 != nil || err2 != nil || e.Before(s) {
		return 0
	}
	monthStart := time.Date(int(year), time.Month(month), 1, 0, 0, 0, 0, time.Local)
	monthEnd := monthStart.AddDate(0, 1, -1)
	if s.Before(monthStart) {
		s = monthStart
	}
	if e.After(monthEnd) {
		e = monthEnd
	}
	if e.Before(s) {
		return 0
	}
	return float64(int(e.Sub(s).Hours()/24) + 1)
}

func (s *Services) handleAttendanceRecords(c *gin.Context, method, action, path string) bool {
	if strings.HasSuffix(path, "/punch") || action == "action:punch" {
		return s.punchAttendance(c, "punch")
	}
	if strings.HasSuffix(path, "/patch") || action == "action:patch" {
		return s.punchAttendance(c, "patch")
	}
	switch action {
	case "list":
		empID := c.Query("employee_id")
		from, to := c.Query("from"), c.Query("to")
		q := `SELECT r.id, r.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''), r.biz_date,
			COALESCE(r.check_in_at,''), COALESCE(r.check_out_at,''), COALESCE(r.shift_id,0), COALESCE(r.source,'')
			FROM hr_attendance_record r LEFT JOIN hr_employee e ON e.id=r.employee_id WHERE 1=1`
		args := []interface{}{}
		if empID != "" {
			q += ` AND r.employee_id=?`
			args = append(args, empID)
		}
		if from != "" {
			q += ` AND r.biz_date>=?`
			args = append(args, from)
		}
		if to != "" {
			q += ` AND r.biz_date<=?`
			args = append(args, to)
		}
		q += ` ORDER BY r.biz_date DESC, r.id DESC`
		rows, err := s.DB.Query(q, args...)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		metaCache := map[int64]shiftAttMeta{}
		for rows.Next() {
			var id, eid, sid int64
			var empNo, name, date, cin, cout, src string
			_ = rows.Scan(&id, &eid, &empNo, &name, &date, &cin, &cout, &sid, &src)
			key := sid
			if key <= 0 {
				key = 0
			}
			meta, ok := metaCache[key]
			if !ok {
				meta = s.loadShiftAttMeta(sid)
				metaCache[key] = meta
			}
			row := gin.H{
				"id": id, "employee_id": eid, "emp_no": empNo, "name": name, "biz_date": date,
				"check_in_at": cin, "check_out_at": cout, "shift_id": sid, "source": src,
			}
			enrichAttendanceException(row, cin, cout, date, meta)
			list = append(list, row)
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		eid, _ := asInt64(body["employee_id"])
		date := strOrDef(body["biz_date"], time.Now().Format("2006-01-02"))
		if eid == 0 {
			api.FailJSON(c, "EMPLOYEE_REQUIRED")
			return true
		}
		sid, _ := asInt64(body["shift_id"])
		cin, cout := strOr(body["check_in_at"]), strOr(body["check_out_at"])
		src := strOrDef(body["source"], "manual")
		res, err := s.DB.Exec(`INSERT INTO hr_attendance_record(employee_id, biz_date, check_in_at, check_out_at, shift_id, source)
			VALUES(?,?,?,?,?,?) ON CONFLICT(employee_id, biz_date) DO UPDATE SET
			check_in_at=COALESCE(NULLIF(excluded.check_in_at,''),hr_attendance_record.check_in_at),
			check_out_at=COALESCE(NULLIF(excluded.check_out_at,''),hr_attendance_record.check_out_at),
			shift_id=COALESCE(excluded.shift_id,hr_attendance_record.shift_id),
			source=excluded.source`,
			eid, date, nullStr(cin), nullStr(cout), nullIf0(sid), src)
		if err != nil {
			// fallback without upsert for older sqlite
			res, err = s.DB.Exec(`INSERT OR REPLACE INTO hr_attendance_record(employee_id, biz_date, check_in_at, check_out_at, shift_id, source) VALUES(?,?,?,?,?,?)`,
				eid, date, nullStr(cin), nullStr(cout), nullIf0(sid), src)
			if err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "employee_id": eid, "biz_date": date, "source": src})
		return true
	}
	return true
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func (s *Services) punchAttendance(c *gin.Context, source string) bool {
	ensureAttendanceGeofenceSchema(s.DB)
	body := bindBody(c)
	eid, _ := asInt64(body["employee_id"])
	if eid == 0 {
		if claims := middleware.Claims(c); claims != nil {
			_ = s.DB.QueryRow(`SELECT COALESCE(employee_id,0) FROM iam_user WHERE id=?`, claims.UserID).Scan(&eid)
		}
	}
	if eid == 0 {
		api.FailJSON(c, "EMPLOYEE_REQUIRED")
		return true
	}
	date := strOrDef(body["biz_date"], time.Now().Format("2006-01-02"))
	now := time.Now().Format("2006-01-02 15:04:05")
	punchType := strOrDef(body["punch_type"], "in") // in/out

	lat, hasLat := bodyFloat(body, "lat")
	lng, hasLng := bodyFloat(body, "lng")
	acc, _ := bodyFloat(body, "accuracy_m")
	var fenceID interface{}
	var fenceName string

	shiftID, _ := asInt64(body["shift_id"])
	if shiftID <= 0 {
		shiftID = s.defaultAttendanceShiftID()
	}
	requireFence := source == "punch" && s.shiftRequireGeofence(shiftID)
	if requireFence {
		fences, err := s.loadEnabledGeofencesForShift(shiftID)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		if len(fences) == 0 {
			// 班次未关联围栏时，再看全局启用围栏
			fences, err = s.loadEnabledGeofences()
			if err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		if len(fences) == 0 {
			api.FailJSON(c, "GEOFENCE_NOT_CONFIGURED")
			return true
		}
		if !hasLat || !hasLng {
			api.FailJSON(c, "LOCATION_REQUIRED")
			return true
		}
		hit, ok := s.matchGeofenceInShift(lng, lat, shiftID)
		if !ok {
			api.FailJSON(c, "OUT_OF_GEOFENCE")
			return true
		}
		fenceID = hit.ID
		fenceName = hit.Name
	} else if hasLat && hasLng {
		if hit, ok := s.matchGeofenceInShift(lng, lat, shiftID); ok {
			fenceID = hit.ID
			fenceName = hit.Name
		}
	}

	var latPtr, lngPtr, accPtr interface{}
	if hasLat && hasLng {
		latPtr, lngPtr = lat, lng
		if acc > 0 {
			accPtr = acc
		}
	}

	var exists int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_attendance_record WHERE employee_id=? AND biz_date=?`, eid, date).Scan(&exists)
	if exists == 0 {
		cin, cout := "", ""
		var inLat, inLng, outLat, outLng interface{}
		if punchType == "out" {
			cout = now
			outLat, outLng = latPtr, lngPtr
		} else {
			cin = now
			inLat, inLng = latPtr, lngPtr
		}
		_, err := s.DB.Exec(`INSERT INTO hr_attendance_record(
			employee_id, biz_date, check_in_at, check_out_at, shift_id, source,
			check_in_lat, check_in_lng, check_out_lat, check_out_lng, punch_accuracy_m, geofence_id)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
			eid, date, nullStr(cin), nullStr(cout), nullIf0(shiftID), source,
			inLat, inLng, outLat, outLng, accPtr, fenceID)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
	} else if punchType == "out" {
		_, _ = s.DB.Exec(`UPDATE hr_attendance_record SET check_out_at=?, source=?,
			shift_id=COALESCE(NULLIF(?,0),shift_id),
			check_out_lat=COALESCE(?,check_out_lat), check_out_lng=COALESCE(?,check_out_lng),
			punch_accuracy_m=COALESCE(?,punch_accuracy_m), geofence_id=COALESCE(?,geofence_id)
			WHERE employee_id=? AND biz_date=?`,
			now, source, shiftID, latPtr, lngPtr, accPtr, fenceID, eid, date)
	} else {
		_, _ = s.DB.Exec(`UPDATE hr_attendance_record SET check_in_at=COALESCE(check_in_at,?), source=?,
			shift_id=COALESCE(NULLIF(?,0),shift_id),
			check_in_lat=COALESCE(check_in_lat,?), check_in_lng=COALESCE(check_in_lng,?),
			punch_accuracy_m=COALESCE(?,punch_accuracy_m), geofence_id=COALESCE(?,geofence_id)
			WHERE employee_id=? AND biz_date=?`,
			now, source, shiftID, latPtr, lngPtr, accPtr, fenceID, eid, date)
	}
	api.OK(c, gin.H{
		"employee_id": eid, "biz_date": date, "punch_type": punchType, "at": now, "source": source,
		"shift_id": nullIf0(shiftID), "lat": latPtr, "lng": lngPtr, "geofence_id": fenceID, "geofence_name": fenceName,
	})
	return true
}

func (s *Services) handleLeaveRequests(c *gin.Context, method, action string) bool {
	switch action {
	case "list":
		rows, _ := s.DB.Query(`SELECT l.id, l.doc_no, l.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''),
			l.leave_type, l.start_at, l.end_at, l.status, COALESCE(l.remark,''), l.created_at
			FROM hr_leave_request l LEFT JOIN hr_employee e ON e.id=l.employee_id ORDER BY l.id DESC`)
		list := []gin.H{}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var id, eid int64
				var no, empNo, name, typ, start, end, st, remark, created string
				_ = rows.Scan(&id, &no, &eid, &empNo, &name, &typ, &start, &end, &st, &remark, &created)
				list = append(list, gin.H{
					"id": id, "doc_no": no, "employee_id": eid, "emp_no": empNo, "name": name,
					"leave_type": typ, "start_at": start, "end_at": end, "status": st, "remark": remark, "created_at": created,
					"days": leaveCalendarDays(start, end),
				})
			}
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		eid, _ := asInt64(body["employee_id"])
		if eid == 0 {
			api.FailJSON(c, "EMPLOYEE_REQUIRED")
			return true
		}
		typ := strOrDef(body["leave_type"], "annual")
		start, end := strOr(body["start_at"]), strOr(body["end_at"])
		if start == "" || end == "" {
			api.FailJSON(c, "TIME_REQUIRED")
			return true
		}
		if leaveCalendarDays(start, end) <= 0 {
			api.FailJSON(c, "INVALID_LEAVE_RANGE")
			return true
		}
		docNo := strOr(body["doc_no"])
		if docNo == "" {
			docNo = fmt.Sprintf("LV%s%d", time.Now().Format("20060102"), time.Now().Unix()%100000)
		}
		res, err := s.DB.Exec(`INSERT INTO hr_leave_request(doc_no, employee_id, leave_type, start_at, end_at, status, remark) VALUES(?,?,?,?,?,'pending',?)`,
			docNo, eid, typ, start, end, strOr(body["remark"]))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "doc_no": docNo, "employee_id": eid, "leave_type": typ, "status": "pending", "days": leaveCalendarDays(start, end)})
		return true
	case "get":
		id := paramID(c)
		var eid int64
		var no, typ, start, end, st, remark, created string
		err := s.DB.QueryRow(`SELECT doc_no, employee_id, leave_type, start_at, end_at, status, COALESCE(remark,''), created_at FROM hr_leave_request WHERE id=?`, id).
			Scan(&no, &eid, &typ, &start, &end, &st, &remark, &created)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, gin.H{"id": id, "doc_no": no, "employee_id": eid, "leave_type": typ, "start_at": start, "end_at": end, "status": st, "remark": remark, "created_at": created, "days": leaveCalendarDays(start, end)})
		return true
	case "update":
		id := paramID(c)
		body := bindBody(c)
		_, _ = s.DB.Exec(`UPDATE hr_leave_request SET leave_type=COALESCE(NULLIF(?,''),leave_type), start_at=COALESCE(NULLIF(?,''),start_at),
			end_at=COALESCE(NULLIF(?,''),end_at), status=COALESCE(NULLIF(?,''),status), remark=COALESCE(?,remark) WHERE id=? AND status IN ('draft','pending')`,
			strOr(body["leave_type"]), strOr(body["start_at"]), strOr(body["end_at"]), strOr(body["status"]), strOr(body["remark"]), id)
		api.OK(c, gin.H{"id": id})
		return true
	case "action:cancel":
		id := paramID(c)
		_, err := s.DB.Exec(`UPDATE hr_leave_request SET status='cancelled' WHERE id=? AND status IN ('draft','pending')`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR")
			return true
		}
		api.OK(c, gin.H{"id": id, "status": "cancelled"})
		return true
	case "action:approve":
		id := paramID(c)
		res, err := s.DB.Exec(`UPDATE hr_leave_request SET status='approved' WHERE id=? AND status IN ('draft','pending')`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR")
			return true
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			api.FailJSON(c, "NOT_PENDING")
			return true
		}
		api.OK(c, gin.H{"id": id, "status": "approved"})
		return true
	case "action:reject":
		id := paramID(c)
		res, err := s.DB.Exec(`UPDATE hr_leave_request SET status='rejected' WHERE id=? AND status IN ('draft','pending')`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR")
			return true
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			api.FailJSON(c, "NOT_PENDING")
			return true
		}
		api.OK(c, gin.H{"id": id, "status": "rejected"})
		return true
	}
	return true
}

func (s *Services) handleOvertimePatches(c *gin.Context, method, action, path string) bool {
	if strings.HasSuffix(path, "/stats") || (action == "list" && strings.Contains(path, "/stats")) || (method == "GET" && strings.Contains(c.Request.URL.Path, "/stats")) {
		return s.overtimeStats(c)
	}
	if strings.Contains(path, "overtime-patches/stats") {
		return s.overtimeStats(c)
	}
	switch action {
	case "list":
		rows, _ := s.DB.Query(`SELECT o.id, o.doc_no, o.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''),
			o.biz_type, o.biz_date, o.minutes, o.status, COALESCE(o.remark,''), o.created_at
			FROM hr_overtime_patch o LEFT JOIN hr_employee e ON e.id=o.employee_id ORDER BY o.id DESC`)
		list := []gin.H{}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var id, eid int64
				var no, empNo, name, typ, date, st, remark, created string
				var minutes int
				_ = rows.Scan(&id, &no, &eid, &empNo, &name, &typ, &date, &minutes, &st, &remark, &created)
				list = append(list, gin.H{
					"id": id, "doc_no": no, "employee_id": eid, "emp_no": empNo, "name": name,
					"biz_type": typ, "biz_date": date, "minutes": minutes, "status": st, "remark": remark, "created_at": created,
				})
			}
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		eid, _ := asInt64(body["employee_id"])
		if eid == 0 {
			api.FailJSON(c, "EMPLOYEE_REQUIRED")
			return true
		}
		bizType := strOrDef(body["biz_type"], "overtime")
		date := strOrDef(body["biz_date"], time.Now().Format("2006-01-02"))
		minutes, _ := asInt64(body["minutes"])
		docNo := strOr(body["doc_no"])
		if docNo == "" {
			docNo = fmt.Sprintf("OT%s%d", time.Now().Format("20060102"), time.Now().Unix()%100000)
		}
		res, err := s.DB.Exec(`INSERT INTO hr_overtime_patch(doc_no, employee_id, biz_type, biz_date, minutes, status, remark) VALUES(?,?,?,?,?,'pending',?)`,
			docNo, eid, bizType, date, minutes, strOr(body["remark"]))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "doc_no": docNo, "employee_id": eid, "biz_type": bizType, "minutes": minutes, "status": "pending"})
		return true
	case "action:approve":
		id := paramID(c)
		res, err := s.DB.Exec(`UPDATE hr_overtime_patch SET status='approved' WHERE id=? AND status IN ('draft','pending')`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR")
			return true
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			api.FailJSON(c, "NOT_PENDING")
			return true
		}
		api.OK(c, gin.H{"id": id, "status": "approved"})
		return true
	case "action:reject":
		id := paramID(c)
		res, err := s.DB.Exec(`UPDATE hr_overtime_patch SET status='rejected' WHERE id=? AND status IN ('draft','pending')`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR")
			return true
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			api.FailJSON(c, "NOT_PENDING")
			return true
		}
		api.OK(c, gin.H{"id": id, "status": "rejected"})
		return true
	case "action:cancel":
		id := paramID(c)
		_, _ = s.DB.Exec(`UPDATE hr_overtime_patch SET status='cancelled' WHERE id=? AND status IN ('draft','pending')`, id)
		api.OK(c, gin.H{"id": id, "status": "cancelled"})
		return true
	}
	return true
}

func (s *Services) overtimeStats(c *gin.Context) bool {
	from, to := c.Query("from"), c.Query("to")
	base := ` FROM hr_overtime_patch WHERE 1=1`
	args := []interface{}{}
	if from != "" {
		base += ` AND biz_date>=?`
		args = append(args, from)
	}
	if to != "" {
		base += ` AND biz_date<=?`
		args = append(args, to)
	}
	sumByStatus := func(status string) (cnt, mins int64) {
		q := `SELECT COUNT(1), COALESCE(SUM(minutes),0)` + base + ` AND status=?`
		a := append([]interface{}{}, args...)
		a = append(a, status)
		_ = s.DB.QueryRow(q, a...).Scan(&cnt, &mins)
		return
	}
	apCnt, apMin := sumByStatus("approved")
	peCnt, peMin := sumByStatus("pending")
	q := `SELECT biz_type, status, COUNT(1), COALESCE(SUM(minutes),0)` + base + ` AND status IN ('approved','pending') GROUP BY biz_type, status`
	rows, err := s.DB.Query(q, args...)
	list := []gin.H{}
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var typ, st string
			var cnt, mins int64
			_ = rows.Scan(&typ, &st, &cnt, &mins)
			list = append(list, gin.H{"biz_type": typ, "status": st, "count": cnt, "minutes": mins, "hours": float64(mins) / 60.0})
		}
	}
	api.OK(c, gin.H{
		"list": list,
		"approved_count": apCnt, "approved_minutes": apMin, "approved_hours": float64(apMin) / 60.0,
		"pending_count": peCnt, "pending_minutes": peMin, "pending_hours": float64(peMin) / 60.0,
		// 兼容旧字段：仅已批准合计（计入月统）
		"total_minutes": apMin, "total_hours": float64(apMin) / 60.0,
	})
	return true
}

func (s *Services) handleMonthStats(c *gin.Context, method, action, path string) bool {
	if strings.Contains(path, "/recalc") || action == "action:recalc" || method == "POST" && (action == "create" && strings.Contains(path, "recalc") || strings.Contains(c.Request.URL.Path, "recalc")) {
		return s.recalcMonthStats(c)
	}
	year := c.Query("year")
	month := c.Query("month")
	ensureShiftSlotColumns(s.DB)
	q := `SELECT s.id, s.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''), s.year, s.month, s.work_days, s.late_times,
		COALESCE(s.early_times,0), s.ot_hours, s.leave_days
		FROM hr_attendance_month_stat s LEFT JOIN hr_employee e ON e.id=s.employee_id WHERE 1=1`
	args := []interface{}{}
	if year != "" {
		q += ` AND s.year=?`
		args = append(args, year)
	}
	if month != "" {
		q += ` AND s.month=?`
		args = append(args, month)
	}
	q += ` ORDER BY s.year DESC, s.month DESC, s.employee_id`
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	var sumWork, sumOt, sumLeave float64
	var sumLate, sumEarly, sumMissing int
	for rows.Next() {
		var id, eid int64
		var y, m, late, early int
		var work, ot, leave float64
		var empNo, name string
		_ = rows.Scan(&id, &eid, &empNo, &name, &y, &m, &work, &late, &early, &ot, &leave)
		list = append(list, gin.H{
			"id": id, "employee_id": eid, "emp_no": empNo, "name": name,
			"year": y, "month": m, "work_days": work, "late_times": late, "early_times": early, "ot_hours": ot, "leave_days": leave,
		})
		sumWork += work
		sumLate += late
		sumEarly += early
		sumOt += ot
		sumLeave += leave
	}
	// missing punch days for filtered month (best-effort when year+month given)
	if year != "" && month != "" {
		y64, _ := asInt64(year)
		m64, _ := asInt64(month)
		prefix := fmt.Sprintf("%04d-%02d", y64, m64)
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_attendance_record WHERE biz_date LIKE ? AND (
			COALESCE(check_in_at,'')='' OR COALESCE(check_out_at,'')='')`, prefix+"%").Scan(&sumMissing)
	}
	api.OK(c, gin.H{
		"list": list, "total": len(list),
		"summary": gin.H{
			"work_days": sumWork, "late_times": sumLate, "early_times": sumEarly,
			"ot_hours": sumOt, "leave_days": sumLeave, "missing_punch_days": sumMissing,
		},
	})
	return true
}

func (s *Services) recalcMonthStats(c *gin.Context) bool {
	body := bindBody(c)
	year, _ := asInt64(body["year"])
	month, _ := asInt64(body["month"])
	if year == 0 || month == 0 {
		now := time.Now()
		year, month = int64(now.Year()), int64(now.Month())
	}
	prefix := fmt.Sprintf("%04d-%02d", year, month)

	ensureShiftSlotColumns(s.DB)
	defMeta := s.loadShiftAttMeta(0)
	metaCache := map[int64]shiftAttMeta{0: defMeta}

	empRows, err := s.DB.Query(`SELECT id FROM hr_employee WHERE COALESCE(is_deleted,0)=0 AND status IN ('active','pending')`)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	eids := []int64{}
	for empRows.Next() {
		var eid int64
		_ = empRows.Scan(&eid)
		eids = append(eids, eid)
	}
	empRows.Close()
	updated := 0
	var sumWork, sumOt, sumLeave float64
	var sumLate, sumEarly, sumMissing int
	for _, eid := range eids {
		recRows, rerr := s.DB.Query(`SELECT biz_date, COALESCE(check_in_at,''), COALESCE(check_out_at,''), COALESCE(shift_id,0)
			FROM hr_attendance_record WHERE employee_id=? AND biz_date LIKE ?`, eid, prefix+"%")
		workDays, lateTimes, earlyTimes, missing := 0, 0, 0, 0
		if rerr == nil && recRows != nil {
			for recRows.Next() {
				var date, cin, cout string
				var sid int64
				_ = recRows.Scan(&date, &cin, &cout, &sid)
				key := sid
				if key <= 0 {
					key = 0
				}
				meta, ok := metaCache[key]
				if !ok {
					meta = s.loadShiftAttMeta(sid)
					metaCache[key] = meta
				}
				if strings.TrimSpace(cin) != "" {
					workDays++
					cutoff := addMinutesHHMM(meta.AmStart, meta.LateMinutes)
					if cin > (date + " " + cutoff + ":00") {
						lateTimes++
					}
				}
				if strings.TrimSpace(cout) != "" {
					earlyCutoff := addMinutesHHMM(meta.PmEnd, -meta.EarlyMinutes)
					if cout < (date + " " + earlyCutoff + ":00") {
						earlyTimes++
					}
				}
				if strings.TrimSpace(cin) == "" || strings.TrimSpace(cout) == "" {
					missing++
				}
			}
			recRows.Close()
		}
		var otHours, leaveDays float64
		var otMin int64
		_ = s.DB.QueryRow(`SELECT COALESCE(SUM(minutes),0) FROM hr_overtime_patch WHERE employee_id=? AND biz_type='overtime' AND biz_date LIKE ? AND status='approved'`,
			eid, prefix+"%").Scan(&otMin)
		otHours = float64(otMin) / 60.0
		lrows, _ := s.DB.Query(`SELECT start_at, end_at FROM hr_leave_request WHERE employee_id=? AND status='approved'`, eid)
		if lrows != nil {
			for lrows.Next() {
				var start, end string
				_ = lrows.Scan(&start, &end)
				leaveDays += leaveDaysInMonth(start, end, year, month)
			}
			lrows.Close()
		}
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_attendance_month_stat WHERE employee_id=? AND year=? AND month=?`, eid, year, month).Scan(&n)
		var execErr error
		if n == 0 {
			_, execErr = s.DB.Exec(`INSERT INTO hr_attendance_month_stat(employee_id, year, month, work_days, late_times, early_times, ot_hours, leave_days) VALUES(?,?,?,?,?,?,?,?)`,
				eid, year, month, workDays, lateTimes, earlyTimes, otHours, leaveDays)
		} else {
			_, execErr = s.DB.Exec(`UPDATE hr_attendance_month_stat SET work_days=?, late_times=?, early_times=?, ot_hours=?, leave_days=? WHERE employee_id=? AND year=? AND month=?`,
				workDays, lateTimes, earlyTimes, otHours, leaveDays, eid, year, month)
		}
		if execErr != nil {
			api.FailJSON(c, "DB_ERROR:"+execErr.Error())
			return true
		}
		updated++
		sumWork += float64(workDays)
		sumLate += lateTimes
		sumEarly += earlyTimes
		sumOt += otHours
		sumLeave += leaveDays
		sumMissing += missing
	}
	api.OK(c, gin.H{
		"year": year, "month": month, "updated": updated,
		"summary": gin.H{
			"work_days": sumWork, "late_times": sumLate, "early_times": sumEarly,
			"ot_hours": sumOt, "leave_days": sumLeave, "missing_punch_days": sumMissing,
		},
	})
	return true
}

func addMinutesHHMM(hhmm string, add int) string {
	parts := strings.Split(hhmm, ":")
	if len(parts) < 2 {
		return "08:10"
	}
	h, m := 8, 0
	fmt.Sscanf(parts[0], "%d", &h)
	fmt.Sscanf(parts[1], "%d", &m)
	total := h*60 + m + add
	for total < 0 {
		total += 24 * 60
	}
	return fmt.Sprintf("%02d:%02d", (total/60)%24, total%60)
}

func (s *Services) handlePerfSchemes(c *gin.Context, method, action string) bool {
	switch action {
	case "list":
		rows, _ := s.DB.Query(`SELECT id, name, COALESCE(scheme_json,'{}'), status, created_at FROM hr_performance_scheme ORDER BY id DESC`)
		list := []gin.H{}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var id int64
				var name, sj, st, created string
				_ = rows.Scan(&id, &name, &sj, &st, &created)
				list = append(list, gin.H{"id": id, "name": name, "scheme_json": sj, "status": st, "created_at": created})
			}
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		name := strOr(body["name"])
		if name == "" {
			api.FailJSON(c, "NAME_REQUIRED")
			return true
		}
		sj := strOrDef(body["scheme_json"], "{}")
		if m, ok := body["scheme_json"].(map[string]interface{}); ok {
			sj = jsonify(m)
		}
		res, err := s.DB.Exec(`INSERT INTO hr_performance_scheme(name, scheme_json, status) VALUES(?,?,'active')`, name, sj)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "name": name, "status": "active"})
		return true
	case "get":
		id := paramID(c)
		var name, sj, st, created string
		err := s.DB.QueryRow(`SELECT name, COALESCE(scheme_json,'{}'), status, created_at FROM hr_performance_scheme WHERE id=?`, id).Scan(&name, &sj, &st, &created)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, gin.H{"id": id, "name": name, "scheme_json": sj, "status": st, "created_at": created})
		return true
	case "update":
		id := paramID(c)
		body := bindBody(c)
		sj := strOr(body["scheme_json"])
		if m, ok := body["scheme_json"].(map[string]interface{}); ok {
			sj = jsonify(m)
		}
		_, _ = s.DB.Exec(`UPDATE hr_performance_scheme SET name=COALESCE(NULLIF(?,''),name), scheme_json=COALESCE(NULLIF(?,''),scheme_json), status=COALESCE(NULLIF(?,''),status) WHERE id=?`,
			strOr(body["name"]), sj, strOr(body["status"]), id)
		api.OK(c, gin.H{"id": id})
		return true
	case "delete":
		id := paramID(c)
		_, _ = s.DB.Exec(`UPDATE hr_performance_scheme SET status='inactive' WHERE id=?`, id)
		api.OK(c, gin.H{"id": id})
		return true
	}
	return true
}

func (s *Services) handlePerfResults(c *gin.Context, method, action string) bool {
	switch action {
	case "list":
		period := c.Query("period")
		q := `SELECT id, scheme_id, employee_id, period, COALESCE(score,0), COALESCE(amount,0), created_at FROM hr_performance_result WHERE 1=1`
		args := []interface{}{}
		if period != "" {
			q += ` AND period=?`
			args = append(args, period)
		}
		q += ` ORDER BY id DESC`
		rows, err := s.DB.Query(q, args...)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		for rows.Next() {
			var id, sid, eid int64
			var period, created string
			var score, amount float64
			_ = rows.Scan(&id, &sid, &eid, &period, &score, &amount, &created)
			list = append(list, gin.H{"id": id, "scheme_id": sid, "employee_id": eid, "period": period, "score": score, "amount": amount, "created_at": created})
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		sid, _ := asInt64(body["scheme_id"])
		eid, _ := asInt64(body["employee_id"])
		period := strOr(body["period"])
		if sid == 0 || eid == 0 || period == "" {
			api.FailJSON(c, "SCHEME_EMP_PERIOD_REQUIRED")
			return true
		}
		score, _ := body["score"].(float64)
		if score == 0 {
			if v, ok := asInt64(body["score"]); ok {
				score = float64(v)
			}
		}
		amount, _ := body["amount"].(float64)
		res, err := s.DB.Exec(`INSERT INTO hr_performance_result(scheme_id, employee_id, period, score, amount) VALUES(?,?,?,?,?)`,
			sid, eid, period, score, amount)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		// upsert attendance-perf summary
		_, _ = s.DB.Exec(`INSERT INTO hr_attendance_perf_summary(employee_id, period, perf_score, attendance_score, summary_json)
			VALUES(?,?,?,0,'{}') ON CONFLICT(employee_id, period) DO UPDATE SET perf_score=excluded.perf_score`, eid, period, score)
		api.OK(c, gin.H{"id": id, "scheme_id": sid, "employee_id": eid, "period": period, "score": score, "amount": amount})
		return true
	}
	return true
}

func (s *Services) handleAttPerfSummaries(c *gin.Context, method, action string) bool {
	if action == "action:recalc" || (method == "POST" && strings.Contains(c.Request.URL.Path, "recalc")) {
		return s.recalcAttPerfSummaries(c)
	}
	period := c.Query("period")
	q := `SELECT s.id, s.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''), s.period,
		COALESCE(s.attendance_score,0), COALESCE(s.perf_score,0), COALESCE(s.summary_json,'')
		FROM hr_attendance_perf_summary s LEFT JOIN hr_employee e ON e.id=s.employee_id WHERE 1=1`
	args := []interface{}{}
	if period != "" {
		q += ` AND s.period=?`
		args = append(args, period)
	}
	q += ` ORDER BY s.period DESC, s.employee_id`
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var id, eid int64
		var period, empNo, name, sj string
		var ascore, pscore float64
		_ = rows.Scan(&id, &eid, &empNo, &name, &period, &ascore, &pscore, &sj)
		list = append(list, gin.H{
			"id": id, "employee_id": eid, "emp_no": empNo, "name": name, "period": period,
			"attendance_score": ascore, "perf_score": pscore, "summary_json": sj,
		})
	}
	api.OK(c, gin.H{"list": list, "total": len(list)})
	return true
}

func (s *Services) recalcAttPerfSummaries(c *gin.Context) bool {
	body := bindBody(c)
	period := strOr(body["period"])
	if period == "" {
		period = time.Now().Format("2006-01")
	}
	var y, m int
	_, _ = fmt.Sscanf(period, "%d-%d", &y, &m)
	if y == 0 || m == 0 {
		api.FailJSON(c, "PERIOD_INVALID")
		return true
	}
	srows, err := s.DB.Query(`SELECT employee_id, work_days, late_times, ot_hours, leave_days FROM hr_attendance_month_stat WHERE year=? AND month=?`, y, m)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer srows.Close()
	n := 0
	for srows.Next() {
		var eid int64
		var work, ot, leave float64
		var late int
		_ = srows.Scan(&eid, &work, &late, &ot, &leave)
		attScore := work*2 - float64(late) + ot
		var pscore float64
		_ = s.DB.QueryRow(`SELECT COALESCE(AVG(score),0) FROM hr_performance_result WHERE employee_id=? AND period=?`, eid, period).Scan(&pscore)
		sj := fmt.Sprintf(`{"work_days":%v,"late":%d,"ot":%v,"leave":%v}`, work, late, ot, leave)
		var exists int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_attendance_perf_summary WHERE employee_id=? AND period=?`, eid, period).Scan(&exists)
		if exists == 0 {
			_, _ = s.DB.Exec(`INSERT INTO hr_attendance_perf_summary(employee_id, period, attendance_score, perf_score, summary_json) VALUES(?,?,?,?,?)`,
				eid, period, attScore, pscore, sj)
		} else {
			_, _ = s.DB.Exec(`UPDATE hr_attendance_perf_summary SET attendance_score=?, perf_score=?, summary_json=? WHERE employee_id=? AND period=?`,
				attScore, pscore, sj, eid, period)
		}
		n++
	}
	api.OK(c, gin.H{"period": period, "updated": n})
	return true
}

func (s *Services) handleVisits(c *gin.Context, method, action string) bool {
	switch action {
	case "list":
		rows, _ := s.DB.Query(`SELECT v.id, v.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''), COALESCE(v.customer_id,0),
			v.visit_at, COALESCE(v.content,''), COALESCE(v.location,''), v.created_at
			FROM hr_visit_record v LEFT JOIN hr_employee e ON e.id=v.employee_id ORDER BY v.visit_at DESC`)
		list := []gin.H{}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var id, eid, cid int64
				var empNo, name, at, content, loc, created string
				_ = rows.Scan(&id, &eid, &empNo, &name, &cid, &at, &content, &loc, &created)
				list = append(list, gin.H{
					"id": id, "employee_id": eid, "emp_no": empNo, "name": name, "customer_id": cid,
					"visit_at": at, "content": content, "location": loc, "created_at": created,
				})
			}
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		eid, _ := asInt64(body["employee_id"])
		if eid == 0 {
			api.FailJSON(c, "EMPLOYEE_REQUIRED")
			return true
		}
		cid, _ := asInt64(body["customer_id"])
		at := strOrDef(body["visit_at"], time.Now().Format("2006-01-02 15:04:05"))
		res, err := s.DB.Exec(`INSERT INTO hr_visit_record(employee_id, customer_id, visit_at, content, location) VALUES(?,?,?,?,?)`,
			eid, nullIf0(cid), at, strOr(body["content"]), strOr(body["location"]))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "employee_id": eid, "visit_at": at})
		return true
	case "get":
		id := paramID(c)
		var eid, cid int64
		var at, content, loc, created string
		err := s.DB.QueryRow(`SELECT employee_id, COALESCE(customer_id,0), visit_at, COALESCE(content,''), COALESCE(location,''), created_at FROM hr_visit_record WHERE id=?`, id).
			Scan(&eid, &cid, &at, &content, &loc, &created)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, gin.H{"id": id, "employee_id": eid, "customer_id": cid, "visit_at": at, "content": content, "location": loc, "created_at": created})
		return true
	case "update":
		id := paramID(c)
		body := bindBody(c)
		_, _ = s.DB.Exec(`UPDATE hr_visit_record SET content=COALESCE(?,content), location=COALESCE(?,location), visit_at=COALESCE(NULLIF(?,''),visit_at) WHERE id=?`,
			strOr(body["content"]), strOr(body["location"]), strOr(body["visit_at"]), id)
		api.OK(c, gin.H{"id": id})
		return true
	}
	return true
}

func (s *Services) handleMemos(c *gin.Context, method, action string) bool {
	switch action {
	case "list":
		rows, _ := s.DB.Query(`SELECT id, owner_user_id, title, COALESCE(content,''), COALESCE(biz_date,''), scope_type, created_at FROM hr_memo WHERE scope_type='hr' ORDER BY id DESC`)
		list := []gin.H{}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var id, oid int64
				var title, content, date, scope, created string
				_ = rows.Scan(&id, &oid, &title, &content, &date, &scope, &created)
				list = append(list, gin.H{"id": id, "owner_user_id": oid, "title": title, "content": content, "biz_date": date, "scope_type": scope, "created_at": created})
			}
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		title := strOr(body["title"])
		if title == "" {
			api.FailJSON(c, "TITLE_REQUIRED")
			return true
		}
		oid, _ := asInt64(body["owner_user_id"])
		if oid == 0 {
			if claims := middleware.Claims(c); claims != nil {
				oid = claims.UserID
			}
		}
		res, err := s.DB.Exec(`INSERT INTO hr_memo(owner_user_id, title, content, biz_date, scope_type) VALUES(?,?,?,?,?)`,
			oid, title, strOr(body["content"]), strOr(body["biz_date"]), strOrDef(body["scope_type"], "hr"))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "title": title, "owner_user_id": oid})
		return true
	case "get":
		id := paramID(c)
		var oid int64
		var title, content, date, scope, created string
		err := s.DB.QueryRow(`SELECT owner_user_id, title, COALESCE(content,''), COALESCE(biz_date,''), scope_type, created_at FROM hr_memo WHERE id=?`, id).
			Scan(&oid, &title, &content, &date, &scope, &created)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, gin.H{"id": id, "owner_user_id": oid, "title": title, "content": content, "biz_date": date, "scope_type": scope, "created_at": created})
		return true
	case "update":
		id := paramID(c)
		body := bindBody(c)
		_, _ = s.DB.Exec(`UPDATE hr_memo SET title=COALESCE(NULLIF(?,''),title), content=COALESCE(?,content), biz_date=COALESCE(NULLIF(?,''),biz_date) WHERE id=?`,
			strOr(body["title"]), strOr(body["content"]), strOr(body["biz_date"]), id)
		api.OK(c, gin.H{"id": id})
		return true
	case "delete":
		id := paramID(c)
		_, _ = s.DB.Exec(`DELETE FROM hr_memo WHERE id=?`, id)
		api.OK(c, gin.H{"id": id, "deleted": true})
		return true
	}
	return true
}

func (s *Services) handleJournals(c *gin.Context, method, action string) bool {
	switch action {
	case "list":
		eid := c.Query("employee_id")
		q := `SELECT j.id, j.employee_id, COALESCE(e.emp_no,''), COALESCE(e.name,''), j.biz_date, j.content, j.created_at
			FROM hr_employee_journal j LEFT JOIN hr_employee e ON e.id=j.employee_id WHERE 1=1`
		args := []interface{}{}
		if eid != "" {
			q += ` AND j.employee_id=?`
			args = append(args, eid)
		}
		q += ` ORDER BY j.biz_date DESC, j.id DESC`
		rows, err := s.DB.Query(q, args...)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		for rows.Next() {
			var id, emp int64
			var empNo, name, date, content, created string
			_ = rows.Scan(&id, &emp, &empNo, &name, &date, &content, &created)
			list = append(list, gin.H{"id": id, "employee_id": emp, "emp_no": empNo, "name": name, "biz_date": date, "content": content, "created_at": created})
		}
		api.OK(c, gin.H{"list": list, "total": len(list)})
		return true
	case "create":
		body := bindBody(c)
		eid, _ := asInt64(body["employee_id"])
		content := strOr(body["content"])
		if eid == 0 || content == "" {
			api.FailJSON(c, "EMP_CONTENT_REQUIRED")
			return true
		}
		date := strOrDef(body["biz_date"], time.Now().Format("2006-01-02"))
		res, err := s.DB.Exec(`INSERT INTO hr_employee_journal(employee_id, biz_date, content) VALUES(?,?,?)`, eid, date, content)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "employee_id": eid, "biz_date": date})
		return true
	case "get":
		id := paramID(c)
		var eid int64
		var date, content, created string
		err := s.DB.QueryRow(`SELECT employee_id, biz_date, content, created_at FROM hr_employee_journal WHERE id=?`, id).Scan(&eid, &date, &content, &created)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, gin.H{"id": id, "employee_id": eid, "biz_date": date, "content": content, "created_at": created})
		return true
	}
	return true
}

func ensureOrgMaster(db *sql.DB) {
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS sys_organization (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  is_deleted INTEGER NOT NULL DEFAULT 0
)`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS sys_department (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  org_id INTEGER NOT NULL,
  parent_id INTEGER,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  dept_type TEXT NOT NULL DEFAULT 'normal',
  status TEXT NOT NULL DEFAULT 'active',
  is_deleted INTEGER NOT NULL DEFAULT 0,
  UNIQUE(org_id, code)
)`)
	_, _ = db.Exec(`ALTER TABLE sys_department ADD COLUMN IF NOT EXISTS dept_type TEXT NOT NULL DEFAULT 'normal'`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS pd_work_team (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  dept_id INTEGER NOT NULL,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  is_deleted INTEGER NOT NULL DEFAULT 0,
  UNIQUE(dept_id, code)
)`)
	var orgCnt int
	_ = db.QueryRow(`SELECT COUNT(1) FROM sys_organization`).Scan(&orgCnt)
	if orgCnt == 0 {
		_, _ = db.Exec(`INSERT INTO sys_organization(id, code, name, status) VALUES(1,'ORG001','桂南木薯加工厂','active')`)
	}
	ensureFactoryOrgTree(db)
}

func (s *Services) allocDeptCode(orgID int64) string {
	for i := 0; i < 200; i++ {
		code := fmt.Sprintf("D%03d", i+1)
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM sys_department WHERE org_id=? AND code=? AND COALESCE(is_deleted,0)=0`, orgID, code).Scan(&n)
		if n == 0 {
			return code
		}
	}
	return fmt.Sprintf("D%d", time.Now().UnixNano()%1e10)
}

func (s *Services) handleDepartments(c *gin.Context, method, action string) bool {
	_ = method
	ensureOrgMaster(s.DB)
	ensureDeptRoleTable(s.DB)
	switch action {
	case "list":
		flatRows, err := s.loadDeptFlatRows()
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		parentByID := deptParentMap(flatRows)
		nameByID := make(map[int64]string, len(flatRows))
		for _, d := range flatRows {
			nameByID[d.ID] = d.Name
		}
		typeFilter := strings.TrimSpace(c.Query("dept_type"))
		list := make([]gin.H, 0, len(flatRows))
		for _, d := range flatRows {
			if typeFilter != "" && d.DeptType != typeFilter {
				continue
			}
			level := calcDeptLevel(d.ID, parentByID)
			directRoleIDs, _ := s.getDeptRoleIDs(d.ID)
			effectiveRoleIDs, _ := s.getDeptEffectiveRoleIDs(d.ID)
			parentName := ""
			if d.ParentID > 0 {
				parentName = nameByID[d.ParentID]
			}
			childIDs := s.getDeptDescendantIDs(d.ID)
			childCount := len(childIDs)
			list = append(list, gin.H{
				"id": d.ID, "org_id": d.OrgID, "parent_id": d.ParentID, "parent_name": parentName,
				"code": d.Code, "name": d.Name, "status": d.Status, "dept_type": d.DeptType,
				"member_count": d.MemberCount,
				"level":        level, "level_label": deptLevelLabel(level), "path": s.deptPathNames(d.ID),
				"child_count": childCount, "has_children": childCount > 0,
				"role_count": len(directRoleIDs), "effective_role_count": len(effectiveRoleIDs),
			})
		}
		api.OK(c, gin.H{"list": list, "tree": buildDeptTreeNodes(list), "total": len(list), "max_level": maxDeptLevel})
		return true
	case "create":
		body := bindBody(c)
		name := strings.TrimSpace(strOr(body["name"]))
		if name == "" {
			api.FailJSON(c, "NAME_REQUIRED")
			return true
		}
		orgID, _ := asInt64(body["org_id"])
		if orgID == 0 {
			orgID = 1
		}
		parentID, _ := asInt64(body["parent_id"])
		deptType := normalizeDeptType(strOr(body["dept_type"]))
		if err := s.validateDeptParent(0, parentID); err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		if err := s.validateDeptTypeParent(0, parentID, deptType); err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		code := strings.TrimSpace(strOr(body["code"]))
		if code == "" {
			code = s.allocDeptCode(orgID)
		}
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM sys_department WHERE org_id=? AND code=? AND COALESCE(is_deleted,0)=0`, orgID, code).Scan(&n)
		if n > 0 {
			api.FailJSON(c, "CODE_DUPLICATE")
			return true
		}
		status := strOrDef(body["status"], "active")
		res, err := s.DB.Exec(`INSERT INTO sys_department(org_id, parent_id, code, name, dept_type, status) VALUES(?,?,?,?,?,?)`,
			orgID, nullIf0(parentID), code, name, deptType, status)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		if roleIDs, ok := int64SliceFromBody(body, "role_ids"); ok {
			if err := s.setDeptRoleIDs(id, roleIDs); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		if empIDs, ok := int64SliceFromBody(body, "employee_ids"); ok && len(empIDs) > 0 {
			if err := s.applyDeptMembers(id, empIDs); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		} else if roleIDs, _ := s.getDeptRoleIDs(id); len(roleIDs) > 0 {
			s.syncDeptHierarchyRoleImpact(id)
		}
		if teams, ok := body["teams"].([]interface{}); ok && deptType == deptTypeWorkshop {
			if err := s.syncDeptTeams(id, teams); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		detail, err := s.packDeptDetail(id)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, detail)
		return true
	case "get":
		id := paramID(c)
		detail, err := s.packDeptDetail(id)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, detail)
		return true
	case "update", "replace":
		id := paramID(c)
		body := bindBody(c)
		var curName, curStatus, curType string
		var curParentID int64
		if err := s.DB.QueryRow(`SELECT COALESCE(name,''), COALESCE(status,'active'), COALESCE(parent_id,0), COALESCE(dept_type,'normal')
			FROM sys_department WHERE id=? AND COALESCE(is_deleted,0)=0`, id).
			Scan(&curName, &curStatus, &curParentID, &curType); err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		name := strings.TrimSpace(strOrDef(body["name"], curName))
		if name == "" {
			api.FailJSON(c, "NAME_REQUIRED")
			return true
		}
		status := strOrDef(body["status"], curStatus)
		if status == "" {
			status = "active"
		}
		parentID := curParentID
		if v, ok := asInt64(body["parent_id"]); ok {
			parentID = v
		}
		deptType := curType
		if body["dept_type"] != nil {
			deptType = normalizeDeptType(strOr(body["dept_type"]))
		}
		if err := s.validateDeptParent(id, parentID); err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		if err := s.validateDeptTypeParent(id, parentID, deptType); err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		_, err := s.DB.Exec(`UPDATE sys_department SET name=?, status=?, parent_id=?, dept_type=? WHERE id=?`,
			name, status, nullIf0(parentID), deptType, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		oldRoleIDs, _ := s.getDeptRoleIDs(id)
		if roleIDs, ok := int64SliceFromBody(body, "role_ids"); ok {
			if err := s.setDeptRoleIDs(id, roleIDs); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
			s.syncDeptRolesAfterChange(id, oldRoleIDs, roleIDs)
		}
		if empIDs, ok := int64SliceFromBody(body, "employee_ids"); ok {
			if err := s.applyDeptMembers(id, empIDs); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		if teams, ok := body["teams"].([]interface{}); ok && deptType == deptTypeWorkshop {
			if err := s.syncDeptTeams(id, teams); err != nil {
				api.FailJSON(c, "DB_ERROR:"+err.Error())
				return true
			}
		}
		if parentID != curParentID {
			s.syncDeptHierarchyRoleImpact(id, curParentID, parentID)
		}
		detail, err := s.packDeptDetail(id)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, detail)
		return true
	case "delete":
		id := paramID(c)
		var childCnt int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM sys_department WHERE parent_id=? AND COALESCE(is_deleted,0)=0`, id).Scan(&childCnt)
		if childCnt > 0 {
			api.FailJSON(c, "DEPT_HAS_CHILDREN")
			return true
		}
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_employee_department ed
			JOIN hr_employee e ON e.id=ed.employee_id
			WHERE ed.dept_id=? AND COALESCE(e.status,'')<>'left' AND COALESCE(e.is_deleted,0)=0`, id).Scan(&n)
		if n > 0 {
			api.FailJSON(c, "DEPT_IN_USE")
			return true
		}
		_, err := s.DB.Exec(`UPDATE sys_department SET is_deleted=1, status='inactive' WHERE id=?`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		api.OK(c, gin.H{"id": id})
		return true
	}
	api.FailJSON(c, "METHOD_NOT_ALLOWED")
	return true
}

func (s *Services) handleWorkTeams(c *gin.Context, method, action string) bool {
	_ = method
	ensureOrgMaster(s.DB)
	if action != "list" {
		api.FailJSON(c, "METHOD_NOT_ALLOWED")
		return true
	}
	deptID := int64(0)
	if v := strings.TrimSpace(c.Query("dept_id")); v != "" {
		fmt.Sscanf(v, "%d", &deptID)
	}
	list := s.listWorkTeamsByDept(deptID)
	api.OK(c, gin.H{"list": list, "total": len(list)})
	return true
}
