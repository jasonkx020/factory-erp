package biz

import (
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/middleware"
)

// canCreateReportWorkBackfill allows direct report-work create only for sys_admin backfill.
func (s *Services) canCreateReportWorkBackfill(c *gin.Context, body map[string]interface{}) bool {
	cl := middleware.Claims(c)
	if cl == nil {
		return false
	}
	if !ClaimsIsSysAdmin(cl.Roles, cl.Permissions) {
		return false
	}
	reason := strings.TrimSpace(strOr(body["backfill_reason"]))
	if reason == "" {
		reason = strings.TrimSpace(strOr(body["remark"]))
	}
	return len(reason) >= 4
}

func (s *Services) rejectReportWorkCreate(c *gin.Context) bool {
	api.FailJSON(c, "FIELD_INPUT_USE_APP")
	return true
}

const shiftTodaySQL = `(biz_date::date)=CURRENT_DATE`

// workerShiftGate returns "" when authorized; otherwise SHIFT_NOT_OPEN / SHIFT_NOT_AUTHORIZED / SHIFT_CHECK_FAILED.
func (s *Services) workerShiftGate(workerID, processID int64) string {
	if workerID <= 0 {
		return "SHIFT_NOT_AUTHORIZED"
	}
	s.prepareShiftRuntime()
	var openShifts int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift WHERE status='open' AND ` + shiftTodaySQL).Scan(&openShifts); err != nil {
		return "SHIFT_CHECK_FAILED"
	}
	if openShifts == 0 {
		return "SHIFT_NOT_OPEN"
	}
	var ok int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM pd_shift_member m
		INNER JOIN pd_shift sh ON sh.id=m.shift_id
		WHERE sh.status='open' AND (sh.biz_date::date)=CURRENT_DATE
		  AND m.employee_id=? AND (COALESCE(m.process_id,0)=0 OR m.process_id=?)`,
		workerID, processID).Scan(&ok); err != nil {
		return "SHIFT_CHECK_FAILED"
	}
	if ok == 0 {
		return "SHIFT_NOT_AUTHORIZED"
	}
	return ""
}

// workerShiftAuthorized: today's open shift is required; worker must be a member for the process.
func (s *Services) workerShiftAuthorized(workerID, processID int64) bool {
	return s.workerShiftGate(workerID, processID) == ""
}

// advanceBoxToStep updates box routing pointer without spawning dispatch/work-order.
func (s *Services) advanceBoxToStep(boxID int64, step *routingStep) {
	if boxID <= 0 || step == nil {
		return
	}
	_, _ = s.DB.Exec(`UPDATE inv_board_code SET current_process_id=?, current_step_id=?, updated_at=NOW() WHERE id=?`,
		step.ProcessID, step.ID, boxID)
}
