package biz

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/persistence/sqlutil"
)

func (s *Services) handleProductionShifts(c *gin.Context, method, openapiPath, action string) bool {
	s.prepareShiftRuntime()
	switch {
	case strings.Contains(openapiPath, "/reuse-preview"):
		return s.reusePreviewShift(c)
	case strings.Contains(openapiPath, "/auto-plan"):
		if method == "GET" {
			return s.getShiftAutoPlan(c)
		}
		return s.putShiftAutoPlan(c)
	case strings.Contains(openapiPath, "/members/batch") && method == "POST":
		return s.batchAddShiftMembers(c)
	case strings.Contains(openapiPath, "/members/copy-prev") && method == "POST":
		return s.copyPrevShiftMembers(c)
	case strings.Contains(openapiPath, "/members/set") && method == "POST":
		return s.setShiftMemberProcesses(c)
	case strings.Contains(openapiPath, "/members"):
		return s.handleShiftMembers(c, method, openapiPath)
	case strings.Contains(openapiPath, "/close") && method == "POST":
		return s.closeProductionShift(c)
	}
	switch action {
	case "list":
		return s.listProductionShifts(c)
	case "create":
		return s.createProductionShifts(c)
	case "get":
		return s.getProductionShift(c)
	case "update", "replace":
		return s.updateProductionShift(c)
	}
	_ = method
	return true
}

func (s *Services) listProductionShifts(c *gin.Context) bool {
	pageNum, pageSize := sqlutil.Page(c)
	if c.Query("page_size") == "" {
		pageSize = 200
	}
	where := []string{"1=1"}
	args := []interface{}{}
	includeHistory := c.Query("include_history") == "1" || strings.EqualFold(c.Query("scope"), "all")
	if !includeHistory {
		where = append(where, "(t.biz_date::date) >= CURRENT_DATE")
	}
	if ws := asInt64Or0(c.Query("workshop_dept_id")); ws > 0 {
		where = append(where, "COALESCE(t.workshop_dept_id,0)=?")
		args = append(args, ws)
	}
	if st := strings.TrimSpace(c.Query("status")); st != "" {
		where = append(where, "t.status=?")
		args = append(args, st)
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		where = append(where, "(t.doc_no LIKE ? OR COALESCE(t.workshop_name,'') LIKE ? OR COALESCE(t.remark,'') LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	base := `SELECT * FROM (
			SELECT s.*, w.name AS workshop_name,
			(SELECT COUNT(DISTINCT m.employee_id) FROM pd_shift_member m WHERE m.shift_id=s.id) AS member_count
			FROM pd_shift s LEFT JOIN sys_department w ON w.id=s.workshop_dept_id
		) t WHERE ` + strings.Join(where, " AND ")
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM (`+base+`) x`, args...).Scan(&total)
	listArgs := append(append([]interface{}{}, args...), pageSize, (pageNum-1)*pageSize)
	rows, err := s.DB.Query(base+` ORDER BY (t.biz_date::date) DESC, t.id DESC LIMIT ? OFFSET ?`, listArgs...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list, _ := rowsToMaps(rows)
	var todayOpen, planned, todayClosed, todayMembers int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift WHERE status=? AND (biz_date::date)=CURRENT_DATE`, shiftStatusOpen).Scan(&todayOpen)
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift WHERE status=? AND (biz_date::date)>CURRENT_DATE`, shiftStatusPlanned).Scan(&planned)
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift WHERE status=? AND (biz_date::date)=CURRENT_DATE`, shiftStatusClosed).Scan(&todayClosed)
	_ = s.DB.QueryRow(`SELECT COUNT(DISTINCT m.employee_id) FROM pd_shift_member m
		INNER JOIN pd_shift sh ON sh.id=m.shift_id
		WHERE sh.status=? AND (sh.biz_date::date)=CURRENT_DATE`, shiftStatusOpen).Scan(&todayMembers)
	api.OK(c, gin.H{
		"list": list, "total": total, "page_num": pageNum, "page_size": pageSize,
		"stats": gin.H{"today_open": todayOpen, "planned": planned, "today_closed": todayClosed, "today_members": todayMembers},
	})
	return true
}

func (s *Services) reusePreviewShift(c *gin.Context) bool {
	workshopID := asInt64Or0(c.Query("workshop_dept_id"))
	if workshopID <= 0 {
		workshopID = s.defaultWorkshopDeptID()
	}
	src, date := s.lastShiftWithMembers(workshopID, 0, shiftToday())
	if src <= 0 {
		src, date = s.lastShiftWithMembers(workshopID, 0, "")
	}
	members := []gin.H{}
	if src > 0 {
		members = s.loadShiftMemberRows(src)
	}
	api.OK(c, gin.H{
		"workshop_dept_id": workshopID,
		"source_shift_id":  src,
		"source_biz_date":  date,
		"members":          members,
		"member_count":     distinctMemberCount(members),
	})
	return true
}

func distinctMemberCount(members []gin.H) int {
	seen := map[int64]bool{}
	for _, m := range members {
		seen[asInt64Or0(m["employee_id"])] = true
	}
	return len(seen)
}

func (s *Services) createProductionShifts(c *gin.Context) bool {
	body := bindBody(c)
	workshopID := asInt64Or0(body["workshop_dept_id"])
	if workshopID <= 0 {
		workshopID = s.defaultWorkshopDeptID()
	}
	if workshopID <= 0 {
		api.FailJSON(c, "WORKSHOP_REQUIRED")
		return true
	}
	dates := parseDateList(body)
	sort.Strings(dates)
	today := shiftToday()
	for _, d := range dates {
		if d < today {
			api.FailJSON(c, "SHIFT_DATE_PAST")
			return true
		}
	}
	reuse := true
	if _, ok := body["reuse_members"]; ok {
		reuse = asBool(body["reuse_members"])
	}
	fromID := asInt64Or0(body["reuse_from_shift_id"])
	empIDs, hasEmp := int64SliceFromBody(body, "reuse_employee_ids")
	if !hasEmp {
		empIDs = nil
	}
	remark := strOr(body["remark"])
	created := []gin.H{}
	skippedDates := []string{}
	skippedMembers := []int64{}
	var firstID int64
	for _, d := range dates {
		id, errMsg, skipped := s.createOneShift(workshopID, d, remark, reuse, fromID, empIDs)
		if errMsg == "SHIFT_EXISTS" {
			skippedDates = append(skippedDates, d)
			if firstID == 0 {
				firstID = id
			}
			continue
		}
		if errMsg != "" {
			api.FailJSON(c, errMsg)
			return true
		}
		created = append(created, gin.H{"id": id, "biz_date": d, "status": shiftStatusForDate(d, today)})
		skippedMembers = append(skippedMembers, skipped...)
		if firstID == 0 {
			firstID = id
		}
	}
	var docNo, status, bizDate string
	_ = s.DB.QueryRow(`SELECT COALESCE(doc_no,''), COALESCE(status,''), COALESCE(biz_date,'') FROM pd_shift WHERE id=?`, firstID).
		Scan(&docNo, &status, &bizDate)
	api.OK(c, gin.H{
		"id": firstID, "doc_no": docNo, "workshop_dept_id": workshopID, "biz_date": bizDate, "status": status,
		"created": created, "skipped_dates": skippedDates, "skipped_members": uniqueInt64(skippedMembers),
	})
	return true
}

func uniqueInt64(in []int64) []int64 {
	seen := map[int64]bool{}
	out := []int64{}
	for _, n := range in {
		if n <= 0 || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

func (s *Services) getProductionShift(c *gin.Context) bool {
	id := paramID(c)
	rows, _ := s.DB.Query(`SELECT s.*, w.name AS workshop_name FROM pd_shift s
			LEFT JOIN sys_department w ON w.id=s.workshop_dept_id WHERE s.id=?`, id)
	if rows == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	defer rows.Close()
	list, _ := rowsToMaps(rows)
	if len(list) == 0 {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	row := list[0]
	members := s.loadShiftMemberRows(id)
	row["members"] = members
	row["member_count"] = distinctMemberCount(members)
	api.OK(c, row)
	return true
}

func (s *Services) updateProductionShift(c *gin.Context) bool {
	id := paramID(c)
	row, ok := s.loadShiftRow(id)
	if !ok {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if row.Status == shiftStatusClosed {
		api.FailJSON(c, "SHIFT_CLOSED")
		return true
	}
	body := bindBody(c)
	_, _ = s.DB.Exec(`UPDATE pd_shift SET remark=COALESCE(NULLIF(?,''),remark) WHERE id=?`, strOr(body["remark"]), id)
	api.OK(c, gin.H{"id": id})
	return true
}

func (s *Services) closeProductionShift(c *gin.Context) bool {
	id := paramID(c)
	row, ok := s.loadShiftRow(id)
	if !ok {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if row.BizDate != shiftToday() || row.Status != shiftStatusOpen {
		api.FailJSON(c, "SHIFT_CLOSE_TODAY_ONLY")
		return true
	}
	_, err := s.DB.Exec(`UPDATE pd_shift SET status=? WHERE id=? AND status=?`, shiftStatusClosed, id, shiftStatusOpen)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	api.OK(c, gin.H{"id": id, "status": shiftStatusClosed})
	return true
}

func (s *Services) requireEditableShift(c *gin.Context) (shiftRow, bool) {
	id := paramID(c)
	row, ok := s.loadShiftRow(id)
	if !ok {
		api.FailJSON(c, "NOT_FOUND")
		return row, false
	}
	if msg := s.shiftEditable(row); msg != "" {
		api.FailJSON(c, msg)
		return row, false
	}
	return row, true
}

func (s *Services) handleShiftMembers(c *gin.Context, method, openapiPath string) bool {
	row, ok := s.requireEditableShift(c)
	if !ok {
		return true
	}
	body := bindBody(c)
	if method == "POST" {
		eid := asInt64Or0(body["employee_id"])
		if eid <= 0 {
			api.FailJSON(c, "EMPLOYEE_REQUIRED")
			return true
		}
		pids := []int64{asInt64Or0(body["process_id"])}
		if ids, ok := int64SliceFromBody(body, "process_ids"); ok {
			pids = ids
		}
		added, skipped, errMsg := s.addMemberProcesses(row.ID, eid, pids)
		if errMsg != "" {
			api.FailJSON(c, errMsg)
			return true
		}
		synced := 0
		if wantSyncFuture(body) {
			synced = s.syncShiftMembersToFuture(row)
		}
		api.OK(c, gin.H{"shift_id": row.ID, "employee_id": eid, "added": added, "skipped": skipped, "synced_shifts": synced})
		return true
	}
	if method == "DELETE" {
		memberID, _ := strconv.ParseInt(c.Param("memberId"), 10, 64)
		if memberID <= 0 {
			api.FailJSON(c, "MEMBER_ID_REQUIRED")
			return true
		}
		var eid int64
		_ = s.DB.QueryRow(`SELECT employee_id FROM pd_shift_member WHERE id=? AND shift_id=?`, memberID, row.ID).Scan(&eid)
		if eid <= 0 {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		_, _ = s.DB.Exec(`DELETE FROM pd_shift_member WHERE shift_id=? AND employee_id=?`, row.ID, eid)
		synced := 0
		if c.Query("sync_future") != "0" {
			synced = s.syncShiftMembersToFuture(row)
		}
		api.OK(c, gin.H{"synced_shifts": synced})
		return true
	}
	_ = openapiPath
	return true
}

func (s *Services) batchAddShiftMembers(c *gin.Context) bool {
	row, ok := s.requireEditableShift(c)
	if !ok {
		return true
	}
	body := bindBody(c)
	empIDs, _ := int64SliceFromBody(body, "employee_ids")
	if len(empIDs) == 0 {
		api.FailJSON(c, "EMPLOYEE_REQUIRED")
		return true
	}
	pids, hasP := int64SliceFromBody(body, "process_ids")
	if !hasP {
		pids = []int64{asInt64Or0(body["process_id"])}
	}
	added, skipped := 0, 0
	for _, eid := range empIDs {
		a, sk, errMsg := s.addMemberProcesses(row.ID, eid, pids)
		if errMsg == "EMPLOYEE_INACTIVE" {
			skipped++
			continue
		}
		if errMsg != "" {
			api.FailJSON(c, errMsg)
			return true
		}
		added += a
		skipped += sk
	}
	synced := 0
	if wantSyncFuture(body) {
		synced = s.syncShiftMembersToFuture(row)
	}
	api.OK(c, gin.H{"added": added, "skipped": skipped, "synced_shifts": synced})
	return true
}

func (s *Services) copyPrevShiftMembers(c *gin.Context) bool {
	row, ok := s.requireEditableShift(c)
	if !ok {
		return true
	}
	src, _ := s.lastShiftWithMembers(row.WorkshopID, row.ID, row.BizDate)
	if src <= 0 {
		api.FailJSON(c, "SHIFT_PREV_NOT_FOUND")
		return true
	}
	body := bindBody(c)
	tx, err := s.DB.Begin()
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	skipped := s.copyShiftMembersTx(tx, src, row.ID, nil, false)
	if err := tx.Commit(); err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	synced := 0
	if wantSyncFuture(body) {
		synced = s.syncShiftMembersToFuture(row)
	}
	api.OK(c, gin.H{"source_shift_id": src, "skipped_members": skipped, "synced_shifts": synced, "members": s.loadShiftMemberRows(row.ID)})
	return true
}

func (s *Services) setShiftMemberProcesses(c *gin.Context) bool {
	row, ok := s.requireEditableShift(c)
	if !ok {
		return true
	}
	body := bindBody(c)
	eid := asInt64Or0(body["employee_id"])
	if eid <= 0 {
		api.FailJSON(c, "EMPLOYEE_REQUIRED")
		return true
	}
	pids, _ := int64SliceFromBody(body, "process_ids")
	if errMsg := s.replaceEmployeeProcesses(row.ID, eid, pids); errMsg != "" {
		api.FailJSON(c, errMsg)
		return true
	}
	synced := 0
	if wantSyncFuture(body) {
		synced = s.syncShiftMembersToFuture(row)
	}
	api.OK(c, gin.H{"employee_id": eid, "synced_shifts": synced})
	return true
}

func (s *Services) getShiftAutoPlan(c *gin.Context) bool {
	workshopID := asInt64Or0(c.Query("workshop_dept_id"))
	if workshopID <= 0 {
		workshopID = s.defaultWorkshopDeptID()
	}
	return s.writeShiftAutoPlan(c, workshopID)
}

func (s *Services) putShiftAutoPlan(c *gin.Context) bool {
	body := bindBody(c)
	workshopID := asInt64Or0(body["workshop_dept_id"])
	if workshopID <= 0 {
		workshopID = s.defaultWorkshopDeptID()
	}
	if workshopID <= 0 {
		api.FailJSON(c, "WORKSHOP_REQUIRED")
		return true
	}
	enabled, reuse := 0, 1
	if asBool(body["enabled"]) {
		enabled = 1
	}
	if _, ok := body["reuse_members"]; ok && !asBool(body["reuse_members"]) {
		reuse = 0
	}
	dates := []string{}
	if raw, ok := body["dates"].([]interface{}); ok {
		for _, x := range raw {
			if d := strings.TrimSpace(strOr(x)); d != "" {
				dates = append(dates, d)
			}
		}
	}
	js, _ := json.Marshal(dates)
	_, err := s.DB.Exec(`INSERT INTO pd_shift_auto_plan(workshop_dept_id, enabled, date_from, date_to, dates_json, reuse_members, remark, updated_at)
		VALUES(?,?,?,?,?,?,?,NOW())
		ON CONFLICT (workshop_dept_id) DO UPDATE SET enabled=EXCLUDED.enabled, date_from=EXCLUDED.date_from, date_to=EXCLUDED.date_to,
			dates_json=EXCLUDED.dates_json, reuse_members=EXCLUDED.reuse_members, remark=EXCLUDED.remark, updated_at=NOW()`,
		workshopID, enabled, strOr(body["date_from"]), strOr(body["date_to"]), string(js), reuse, strOr(body["remark"]))
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	if enabled == 1 {
		s.applyShiftAutoPlans()
	}
	return s.writeShiftAutoPlan(c, workshopID)
}

func (s *Services) writeShiftAutoPlan(c *gin.Context, workshopID int64) bool {
	var enabled, reuse int
	var from, to, dates, remark string
	err := s.DB.QueryRow(`SELECT COALESCE(enabled,0), COALESCE(date_from,''), COALESCE(date_to,''), COALESCE(dates_json,'[]'), COALESCE(reuse_members,1), COALESCE(remark,'')
		FROM pd_shift_auto_plan WHERE workshop_dept_id=?`, workshopID).
		Scan(&enabled, &from, &to, &dates, &reuse, &remark)
	if err != nil {
		api.OK(c, gin.H{"workshop_dept_id": workshopID, "enabled": false, "date_from": "", "date_to": "", "dates": []string{}, "reuse_members": true, "remark": ""})
		return true
	}
	var dateList []string
	_ = json.Unmarshal([]byte(dates), &dateList)
	api.OK(c, gin.H{
		"workshop_dept_id": workshopID, "enabled": enabled == 1, "date_from": from, "date_to": to,
		"dates": dateList, "reuse_members": reuse == 1, "remark": remark,
	})
	return true
}
