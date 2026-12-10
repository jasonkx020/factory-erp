package saas

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/config"
	"erp/internal/security"
)

type PlatformHandler struct {
	DB  *sql.DB
	Cfg *config.Config
}

func RegisterPlatform(r *gin.RouterGroup, h *PlatformHandler) {
	r.POST("/platform/auth/login", h.Login)
	p := r.Group("/platform", RequirePlatform())
	p.GET("/tenants", h.ListTenants)
	p.POST("/tenants", h.CreateTenant)
	p.GET("/tenants/:id", h.GetTenant)
	p.PUT("/tenants/:id", h.UpdateTenant)
	p.POST("/tenants/:id/suspend", h.SuspendTenant)
	p.POST("/tenants/:id/activate", h.ActivateTenant)
	p.POST("/tenants/:id/renew", h.RenewTenant)
	p.POST("/seed/demo", h.SeedDemo)
}

type platformLoginReq struct {
	LoginName string `json:"login_name"`
	Password  string `json:"password"`
}

func (h *PlatformHandler) Login(c *gin.Context) {
	var req platformLoginReq
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.LoginName) == "" {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	var id int64
	var hash, name, status string
	err := h.DB.QueryRow(`
		SELECT id, password_hash, COALESCE(name,''), status
		FROM saas_platform_user
		WHERE login_name = ? AND is_deleted = 0`, strings.TrimSpace(req.LoginName)).
		Scan(&id, &hash, &name, &status)
	if err == sql.ErrNoRows || !security.CheckPassword(hash, req.Password) {
		api.FailJSON(c, "INVALID_CREDENTIAL")
		return
	}
	if err != nil {
		api.FailJSON(c, "DB_ERROR")
		return
	}
	if status != "active" {
		api.FailJSON(c, "USER_FROZEN")
		return
	}
	claims := security.SlimForToken(security.Claims{
		UserID:     id,
		LoginName:  req.LoginName,
		UserType:   security.UserTypePlatform,
		ClientType: "admin",
		Roles:      []string{"platform_admin"},
	})
	access, err := security.IssueToken(h.Cfg.JWT.Secret, h.Cfg.JWT.AccessTTLMin, claims)
	if err != nil {
		api.FailJSON(c, "TOKEN_ERROR")
		return
	}
	refresh, _ := security.IssueToken(h.Cfg.JWT.Secret, h.Cfg.JWT.RefreshTTLMin, claims)
	api.OK(c, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
		"expires_in":    h.Cfg.JWT.AccessTTLMin * 60,
		"user": gin.H{
			"id":         id,
			"login_name": req.LoginName,
			"name":       name,
			"user_type":  security.UserTypePlatform,
		},
		"roles": []string{"platform_admin"},
	})
}

func (h *PlatformHandler) ListTenants(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT ` + tenantSelectCols + `
		FROM saas_tenant WHERE is_deleted = 0 ORDER BY id`)
	if err != nil {
		api.FailJSON(c, "DB_ERROR")
		return
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		t, err := scanTenant(rows)
		if err != nil {
			continue
		}
		list = append(list, tenantJSON(t))
	}
	api.OK(c, gin.H{"list": list, "total": len(list)})
}

func tenantJSON(t *Tenant) gin.H {
	if t == nil {
		return gin.H{}
	}
	return gin.H{
		"id": t.ID, "code": t.Code, "name": t.Name, "plan": t.Plan,
		"status": t.Status, "owner_user_id": t.OwnerUserID, "remark": t.Remark,
		"seat_limit": t.SeatLimit, "billing_cycle": t.BillingCycle,
		"subscribed_at": t.SubscribedAt, "expires_at": t.ExpiresAt,
		"auto_suspend": t.AutoSuspend,
	}
}

func (h *PlatformHandler) CreateTenant(c *gin.Context) {
	var req ProvisionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	res, err := ProvisionTenant(h.DB, req)
	if err != nil {
		api.FailJSON(c, err.Error())
		return
	}
	if t, err := FindTenantByID(h.DB, res.Tenant.ID); err == nil {
		res.Tenant = *t
	}
	api.OK(c, res)
}

func (h *PlatformHandler) GetTenant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	t, err := FindTenantByID(h.DB, id)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return
	}
	api.OK(c, tenantJSON(t))
}

func (h *PlatformHandler) UpdateTenant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	var req struct {
		Name         string `json:"name"`
		Plan         string `json:"plan"`
		Remark       string `json:"remark"`
		SeatLimit    *int   `json:"seat_limit"`
		BillingCycle string `json:"billing_cycle"`
		ExpiresAt    *string `json:"expires_at"`
		AutoSuspend  *int   `json:"auto_suspend"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	plan := NormalizePlan(req.Plan)
	cycle := NormalizeBillingCycle(req.BillingCycle)
	_, err = h.DB.Exec(`
		UPDATE saas_tenant SET
			name = COALESCE(NULLIF(?, ''), name),
			plan = ?,
			remark = COALESCE(?, remark),
			billing_cycle = ?,
			updated_at = ?
		WHERE id = ? AND is_deleted = 0`,
		req.Name, plan, req.Remark, cycle, nowTS(), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR")
		return
	}
	if req.SeatLimit != nil && *req.SeatLimit > 0 {
		_, _ = h.DB.Exec(`UPDATE saas_tenant SET seat_limit = ? WHERE id = ?`, *req.SeatLimit, id)
	}
	if req.ExpiresAt != nil {
		_, _ = h.DB.Exec(`UPDATE saas_tenant SET expires_at = NULLIF(?, '') WHERE id = ?`, *req.ExpiresAt, id)
	}
	if req.AutoSuspend != nil {
		v := 0
		if *req.AutoSuspend != 0 {
			v = 1
		}
		_, _ = h.DB.Exec(`UPDATE saas_tenant SET auto_suspend = ? WHERE id = ?`, v, id)
	}
	t, _ := FindTenantByID(h.DB, id)
	api.OK(c, tenantJSON(t))
}

func (h *PlatformHandler) SuspendTenant(c *gin.Context) {
	h.setStatus(c, "suspended")
}

func (h *PlatformHandler) ActivateTenant(c *gin.Context) {
	h.setStatus(c, "active")
}

func (h *PlatformHandler) setStatus(c *gin.Context, status string) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	_, err = h.DB.Exec(`UPDATE saas_tenant SET status = ?, updated_at = ? WHERE id = ?`, status, nowTS(), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR")
		return
	}
	t, _ := FindTenantByID(h.DB, id)
	api.OK(c, tenantJSON(t))
}

func (h *PlatformHandler) RenewTenant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		api.FailJSON(c, "INVALID_REQUEST")
		return
	}
	var req struct {
		Days   int `json:"days"`
		Months int `json:"months"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Days <= 0 && req.Months <= 0 {
		req.Months = 1
	}
	t, err := FindTenantByID(h.DB, id)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return
	}
	base := time.Now()
	if strings.TrimSpace(t.ExpiresAt) != "" {
		if exp, err := parseFlexibleTime(t.ExpiresAt); err == nil && exp.After(base) {
			base = exp
		}
	}
	if req.Months > 0 {
		base = base.AddDate(0, req.Months, 0)
	}
	if req.Days > 0 {
		base = base.AddDate(0, 0, req.Days)
	}
	expStr := base.Format("2006-01-02 15:04:05.000")
	subAt := t.SubscribedAt
	if strings.TrimSpace(subAt) == "" {
		subAt = nowTS()
	}
	_, err = h.DB.Exec(`
		UPDATE saas_tenant SET expires_at = ?, subscribed_at = COALESCE(NULLIF(subscribed_at,''), ?),
			status = 'active', updated_at = ?
		WHERE id = ?`, expStr, subAt, nowTS(), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR")
		return
	}
	t, _ = FindTenantByID(h.DB, id)
	api.OK(c, tenantJSON(t))
}

func (h *PlatformHandler) SeedDemo(c *gin.Context) {
	EnsureSchema(h.DB, "postgres")
	EnsurePlatformAdmin(h.DB)
	AttachDemoOwner(h.DB)
	t, err := FindTenantByCode(h.DB, "demo")
	if err != nil {
		res, err2 := ProvisionTenant(h.DB, ProvisionReq{
			Code: "demo", Name: "演示木薯厂", Plan: "lean",
			OwnerLogin: "admin", OwnerPassword: "admin123", SeedDemo: true,
		})
		if err2 != nil {
			api.FailJSON(c, "SEED_FAILED")
			return
		}
		api.OK(c, res)
		return
	}
	api.OK(c, tenantJSON(t))
}
