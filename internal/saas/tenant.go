package saas

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	CtxTenantID   = "tenant_id"
	CtxTenantCode = "tenant_code"
	CtxTenantPlan = "tenant_plan"
)

type Tenant struct {
	ID           int64  `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Plan         string `json:"plan"`   // lean | full
	Status       string `json:"status"` // active | suspended
	OwnerUserID  int64  `json:"owner_user_id"`
	Remark       string `json:"remark"`
	SeatLimit    int    `json:"seat_limit"`
	BillingCycle string `json:"billing_cycle"` // monthly|yearly|manual
	SubscribedAt string `json:"subscribed_at"`
	ExpiresAt    string `json:"expires_at"`
	AutoSuspend  int    `json:"auto_suspend"`
}

func NormalizePlan(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "full":
		return "full"
	default:
		return "lean"
	}
}

func NormalizeBillingCycle(c string) string {
	switch strings.ToLower(strings.TrimSpace(c)) {
	case "yearly":
		return "yearly"
	case "manual":
		return "manual"
	default:
		return "monthly"
	}
}

func TenantID(c *gin.Context) int64 {
	if c == nil {
		return 0
	}
	if v, ok := c.Get(CtxTenantID); ok {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}

func TenantCode(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(CtxTenantCode); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func TenantPlan(c *gin.Context) string {
	if c == nil {
		return "lean"
	}
	if v, ok := c.Get(CtxTenantPlan); ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return "lean"
}

func SetTenantContext(c *gin.Context, t Tenant) {
	c.Set(CtxTenantID, t.ID)
	c.Set(CtxTenantCode, t.Code)
	c.Set(CtxTenantPlan, NormalizePlan(t.Plan))
}

const tenantSelectCols = `
	id, code, name, plan, status,
	COALESCE(owner_user_id,0), COALESCE(remark,''),
	COALESCE(seat_limit,50), COALESCE(billing_cycle,'monthly'),
	COALESCE(subscribed_at,''), COALESCE(expires_at,''), COALESCE(auto_suspend,1)`

func scanTenant(scanner interface{ Scan(dest ...any) error }) (*Tenant, error) {
	var t Tenant
	err := scanner.Scan(
		&t.ID, &t.Code, &t.Name, &t.Plan, &t.Status,
		&t.OwnerUserID, &t.Remark,
		&t.SeatLimit, &t.BillingCycle,
		&t.SubscribedAt, &t.ExpiresAt, &t.AutoSuspend,
	)
	if err != nil {
		return nil, err
	}
	t.Plan = NormalizePlan(t.Plan)
	t.BillingCycle = NormalizeBillingCycle(t.BillingCycle)
	return &t, nil
}

func FindTenantByCode(db *sql.DB, code string) (*Tenant, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		return nil, sql.ErrNoRows
	}
	row := db.QueryRow(`
		SELECT `+tenantSelectCols+`
		FROM saas_tenant
		WHERE lower(code) = ? AND is_deleted = 0`, code)
	return scanTenant(row)
}

func FindTenantByID(db *sql.DB, id int64) (*Tenant, error) {
	if id <= 0 {
		return nil, sql.ErrNoRows
	}
	row := db.QueryRow(`
		SELECT `+tenantSelectCols+`
		FROM saas_tenant
		WHERE id = ? AND is_deleted = 0`, id)
	return scanTenant(row)
}

// EnforceSubscription returns TENANT_SUSPENDED if status suspended or expired with auto_suspend.
// May persist status=suspended when expired.
func EnforceSubscription(db *sql.DB, t *Tenant) string {
	if t == nil {
		return "TENANT_NOT_FOUND"
	}
	if t.Status != "active" {
		return "TENANT_SUSPENDED"
	}
	if t.AutoSuspend == 1 && strings.TrimSpace(t.ExpiresAt) != "" {
		exp, err := parseFlexibleTime(t.ExpiresAt)
		if err == nil && time.Now().After(exp) {
			_, _ = db.Exec(`UPDATE saas_tenant SET status = 'suspended', updated_at = ? WHERE id = ?`, nowTS(), t.ID)
			t.Status = "suspended"
			return "TENANT_SUSPENDED"
		}
	}
	return ""
}

func parseFlexibleTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	var last error
	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, s, time.Local)
		if err == nil {
			return t, nil
		}
		last = err
	}
	return time.Time{}, last
}

// ApplyRLS sets Postgres session GUC used by row-level policies.
func ApplyRLS(ctx context.Context, db *sql.DB, driver string, tenantID int64) {
	if tenantID <= 0 || db == nil {
		return
	}
	if !strings.Contains(strings.ToLower(driver), "postgres") {
		return
	}
	_, _ = db.ExecContext(ctx, `SELECT set_config('app.tenant_id', $1, true)`, strconv.FormatInt(tenantID, 10))
}
