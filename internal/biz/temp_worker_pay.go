package biz

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// EnsurePayWorkerDailyRate adds daily_rate on existing DBs (init_schema may be off).
func EnsurePayWorkerDailyRate(db *sql.DB) {
	if db == nil {
		return
	}
	_, _ = db.Exec(`ALTER TABLE pay_worker_profile ADD COLUMN IF NOT EXISTS daily_rate DOUBLE PRECISION NOT NULL DEFAULT 0`)
}

func normalizePayType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "fixed", "mixed", "commission", "daily", "piece":
		return strings.ToLower(strings.TrimSpace(v))
	default:
		return ""
	}
}

func (s *Services) workerPayType(workerID int64) string {
	if workerID <= 0 {
		return ""
	}
	var payType, empType string
	_ = s.DB.QueryRow(`SELECT COALESCE(p.pay_type,''), COALESCE(e.emp_type,'')
		FROM hr_employee e LEFT JOIN pay_worker_profile p ON p.employee_id=e.id WHERE e.id=?`, workerID).
		Scan(&payType, &empType)
	if t := normalizePayType(payType); t != "" {
		return t
	}
	return payTypeFromEmpType(empType)
}

func (s *Services) workerDailyRate(workerID int64) float64 {
	if workerID <= 0 {
		return 0
	}
	var rate float64
	_ = s.DB.QueryRow(`SELECT COALESCE(daily_rate,0) FROM pay_worker_profile WHERE employee_id=?`, workerID).Scan(&rate)
	return rate
}

// workerYieldEligible: 计件工，或计件临时工。按天临时工不锁计件工钱。
func (s *Services) workerYieldEligible(workerID int64) bool {
	empType := s.workerEmpType(workerID)
	if empType == "piece" {
		return true
	}
	if empType == "temp" {
		payType := s.workerPayType(workerID)
		return payType == "" || payType == "piece" || payType == "mixed"
	}
	return false
}

func (s *Services) workerAttendedOn(workerID int64, bizDate string) bool {
	if workerID <= 0 || strings.TrimSpace(bizDate) == "" {
		return false
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM hr_attendance_record
		WHERE employee_id=? AND biz_date=? AND COALESCE(check_in_at,'')<>''`, workerID, bizDate).Scan(&n)
	if n > 0 {
		return true
	}
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_process_issue
		WHERE worker_id=? AND to_char(created_at, 'YYYY-MM-DD')=?`, workerID, bizDate).Scan(&n)
	return n > 0
}

func (s *Services) workerAttendDaysInMonth(workerID int64, year, month int) float64 {
	if workerID <= 0 || year <= 0 || month <= 0 {
		return 0
	}
	prefix := fmt.Sprintf("%04d-%02d", year, month)
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM (
			SELECT biz_date AS d FROM hr_attendance_record
			WHERE employee_id=? AND biz_date LIKE ? AND COALESCE(check_in_at,'')<>''
			UNION
			SELECT to_char(created_at, 'YYYY-MM-DD') FROM pd_process_issue
			WHERE worker_id=? AND to_char(created_at, 'YYYY-MM-DD') LIKE ?
		) t`, workerID, prefix+"%", workerID, prefix+"%").Scan(&n)
	return float64(n)
}

func (s *Services) attachDailyWagePreview(dst gin.H, workerID int64, bizDate string) {
	if dst == nil || workerID <= 0 {
		return
	}
	payType := s.workerPayType(workerID)
	dst["emp_type"] = s.workerEmpType(workerID)
	dst["pay_type"] = payType
	dst["yield_eligible"] = s.workerYieldEligible(workerID)
	if payType != "daily" {
		return
	}
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	rate := s.workerDailyRate(workerID)
	attended := s.workerAttendedOn(workerID, bizDate)
	year, month := 0, 0
	if t, err := time.Parse("2006-01-02", bizDate); err == nil {
		year, month = t.Year(), int(t.Month())
	}
	days := s.workerAttendDaysInMonth(workerID, year, month)
	today := 0.0
	if attended {
		today = rate
	}
	dst["daily_rate"] = rate
	dst["attended_today"] = attended
	dst["attend_days_month"] = days
	dst["daily_wage_today"] = today
	dst["daily_wage_month"] = roundMoney(days * rate)
}
