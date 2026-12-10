package saas

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"erp/internal/security"
)

type ProvisionReq struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Plan           string `json:"plan"`
	OwnerLogin     string `json:"owner_login"`
	OwnerPassword  string `json:"owner_password"`
	OwnerName      string `json:"owner_name"`
	SeedDemo       bool   `json:"seed_demo"`
	Remark         string `json:"remark"`
	SeatLimit      int    `json:"seat_limit"`
	BillingCycle   string `json:"billing_cycle"`
	ExpiresAt      string `json:"expires_at"` // empty = no expiry
}

type ProvisionResult struct {
	Tenant     Tenant `json:"tenant"`
	OwnerUserID int64 `json:"owner_user_id"`
}

// ProvisionTenant creates a tenant, owner admin user, and default lean role bindings.
func ProvisionTenant(db *sql.DB, req ProvisionReq) (*ProvisionResult, error) {
	code := strings.ToLower(strings.TrimSpace(req.Code))
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		return nil, fmt.Errorf("INVALID_REQUEST")
	}
	plan := NormalizePlan(req.Plan)
	ownerLogin := strings.TrimSpace(req.OwnerLogin)
	if ownerLogin == "" {
		ownerLogin = "admin"
	}
	ownerPass := req.OwnerPassword
	if ownerPass == "" {
		ownerPass = "admin123"
	}
	ownerName := strings.TrimSpace(req.OwnerName)
	if ownerName == "" {
		ownerName = "业主管理员"
	}
	hash, err := security.HashPassword(ownerPass)
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	seats := req.SeatLimit
	if seats <= 0 {
		seats = 50
	}
	cycle := NormalizeBillingCycle(req.BillingCycle)
	subAt := nowTS()
	expires := strings.TrimSpace(req.ExpiresAt)

	var tenantID int64
	err = tx.QueryRow(`
		INSERT INTO saas_tenant (code, name, plan, status, remark, seat_limit, billing_cycle, subscribed_at, expires_at, auto_suspend, created_at, updated_at)
		VALUES (?, ?, ?, 'active', ?, ?, ?, ?, NULLIF(?, ''), 1, ?, ?)
		RETURNING id`,
		code, name, plan, req.Remark, seats, cycle, subAt, expires, nowTS(), nowTS()).Scan(&tenantID)
	if err != nil {
		res, err2 := tx.Exec(`
			INSERT INTO saas_tenant (code, name, plan, status, remark, seat_limit, billing_cycle, subscribed_at, expires_at, auto_suspend, created_at, updated_at)
			VALUES (?, ?, ?, 'active', ?, ?, ?, ?, NULLIF(?, ''), 1, ?, ?)`,
			code, name, plan, req.Remark, seats, cycle, subAt, expires, nowTS(), nowTS())
		if err2 != nil {
			return nil, fmt.Errorf("TENANT_CREATE_FAILED")
		}
		tenantID, _ = res.LastInsertId()
		if tenantID <= 0 {
			_ = tx.QueryRow(`SELECT id FROM saas_tenant WHERE code = ?`, code).Scan(&tenantID)
		}
	}
	if tenantID <= 0 {
		return nil, fmt.Errorf("TENANT_CREATE_FAILED")
	}

	var orgID int64
	_ = tx.QueryRow(`SELECT id FROM sys_organization WHERE tenant_id = ? AND is_deleted = 0 ORDER BY id LIMIT 1`, tenantID).Scan(&orgID)
	if orgID <= 0 {
		err = tx.QueryRow(`
			INSERT INTO sys_organization (code, name, status, tenant_id, created_at, updated_at, is_deleted, version)
			VALUES (?, ?, 'active', ?, ?, ?, 0, 0)
			RETURNING id`,
			"ORG-"+code, name, tenantID, nowTS(), nowTS()).Scan(&orgID)
		if err != nil {
			res, err2 := tx.Exec(`
				INSERT INTO sys_organization (code, name, status, tenant_id, created_at, updated_at, is_deleted, version)
				VALUES (?, ?, 'active', ?, ?, ?, 0, 0)`,
				"ORG-"+code, name, tenantID, nowTS(), nowTS())
			if err2 == nil {
				orgID, _ = res.LastInsertId()
			}
		}
	}
	if orgID <= 0 {
		_ = tx.QueryRow(`SELECT id FROM sys_organization WHERE is_deleted = 0 ORDER BY id LIMIT 1`).Scan(&orgID)
	}
	if orgID <= 0 {
		orgID = 1
	}

	var empID int64
	err = tx.QueryRow(`
		INSERT INTO hr_employee (emp_no, name, org_id, status, tenant_id, created_at, updated_at, is_deleted, version)
		VALUES (?, ?, ?, 'active', ?, ?, ?, 0, 0)
		RETURNING id`,
		"001", ownerName, orgID, tenantID, nowTS(), nowTS()).Scan(&empID)
	if err != nil {
		res, err2 := tx.Exec(`
			INSERT INTO hr_employee (emp_no, name, org_id, status, tenant_id, created_at, updated_at, is_deleted, version)
			VALUES (?, ?, ?, 'active', ?, ?, ?, 0, 0)`,
			"001", ownerName, orgID, tenantID, nowTS(), nowTS())
		if err2 != nil {
			return nil, fmt.Errorf("OWNER_EMP_FAILED")
		}
		empID, _ = res.LastInsertId()
	}

	var userID int64
	err = tx.QueryRow(`
		INSERT INTO iam_user (login_name, password_hash, employee_id, user_type, status, tenant_id, created_at, updated_at, is_deleted, version)
		VALUES (?, ?, ?, 'biz', 'active', ?, ?, ?, 0, 0)
		RETURNING id`,
		ownerLogin, hash, empID, tenantID, nowTS(), nowTS()).Scan(&userID)
	if err != nil {
		res, err2 := tx.Exec(`
			INSERT INTO iam_user (login_name, password_hash, employee_id, user_type, status, tenant_id, created_at, updated_at, is_deleted, version)
			VALUES (?, ?, ?, 'biz', 'active', ?, ?, ?, 0, 0)`,
			ownerLogin, hash, empID, tenantID, nowTS(), nowTS())
		if err2 != nil {
			return nil, fmt.Errorf("OWNER_USER_FAILED")
		}
		userID, _ = res.LastInsertId()
	}

	var roleID int64
	err = tx.QueryRow(`
		INSERT INTO iam_role (code, name, status, tenant_id, created_at, updated_at, is_deleted, version)
		VALUES (?, ?, 'active', ?, ?, ?, 0, 0)
		RETURNING id`,
		"owner_admin", "业主管理员", tenantID, nowTS(), nowTS()).Scan(&roleID)
	if err != nil {
		res, err2 := tx.Exec(`
			INSERT INTO iam_role (code, name, status, tenant_id, created_at, updated_at, is_deleted, version)
			VALUES (?, ?, 'active', ?, ?, ?, 0, 0)`,
			"owner_admin", "业主管理员", tenantID, nowTS(), nowTS())
		if err2 == nil {
			roleID, _ = res.LastInsertId()
		}
	}
	if roleID > 0 && userID > 0 {
		_, _ = tx.Exec(`INSERT INTO iam_user_role (user_id, role_id, tenant_id) VALUES (?, ?, ?)`, userID, roleID, tenantID)
		// grant wildcard if permission table supports it
		var permID int64
		_ = tx.QueryRow(`SELECT id FROM iam_permission WHERE code = '*:*:*' LIMIT 1`).Scan(&permID)
		if permID > 0 {
			_, _ = tx.Exec(`INSERT INTO iam_role_permission (role_id, permission_id, tenant_id) VALUES (?, ?, ?)`, roleID, permID, tenantID)
		}
	}

	_, _ = tx.Exec(`UPDATE saas_tenant SET owner_user_id = ?, updated_at = ? WHERE id = ?`, userID, nowTS(), tenantID)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if req.SeedDemo {
		seedMinimalDemo(db, tenantID)
	}

	return &ProvisionResult{
		Tenant: Tenant{
			ID:     tenantID,
			Code:   code,
			Name:   name,
			Plan:   plan,
			Status: "active",
		},
		OwnerUserID: userID,
	}, nil
}

func seedMinimalDemo(db *sql.DB, tenantID int64) {
	_, _ = db.Exec(`
		INSERT INTO pd_process (code, name, status, tenant_id, created_at, updated_at, is_deleted)
		SELECT 'PROC-PEEL', '去皮', 'active', ?, ?, ?, 0
		WHERE NOT EXISTS (SELECT 1 FROM pd_process WHERE tenant_id = ? AND code = 'PROC-PEEL')`,
		tenantID, nowTS(), nowTS(), tenantID)
	_, _ = db.Exec(`
		INSERT INTO pd_process (code, name, status, tenant_id, created_at, updated_at, is_deleted)
		SELECT 'PROC-DRY', '烘干', 'active', ?, ?, ?, 0
		WHERE NOT EXISTS (SELECT 1 FROM pd_process WHERE tenant_id = ? AND code = 'PROC-DRY')`,
		tenantID, nowTS(), nowTS(), tenantID)
}

func nowTS() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05.000")
}

// EnsurePlatformAdmin creates default platform superuser if none exists.
func EnsurePlatformAdmin(db *sql.DB) {
	var n int
	_ = db.QueryRow(`SELECT COUNT(1) FROM saas_platform_user WHERE is_deleted = 0`).Scan(&n)
	if n > 0 {
		return
	}
	hash, err := security.HashPassword("platform123")
	if err != nil {
		return
	}
	_, _ = db.Exec(`
		INSERT INTO saas_platform_user (login_name, password_hash, name, status)
		VALUES ('platform', ?, '平台超管', 'active')`, hash)
}

// AttachDemoTenantToLegacyUsers stamps tenant_id=demo on rows still at default without a login scoped user.
func AttachDemoOwner(db *sql.DB) {
	t, err := FindTenantByCode(db, "demo")
	if err != nil || t == nil {
		return
	}
	var ownerID sql.NullInt64
	_ = db.QueryRow(`SELECT owner_user_id FROM saas_tenant WHERE id = ?`, t.ID).Scan(&ownerID)
	if ownerID.Valid && ownerID.Int64 > 0 {
		return
	}
	var uid int64
	_ = db.QueryRow(`SELECT id FROM iam_user WHERE login_name = 'admin' AND is_deleted = 0 ORDER BY id LIMIT 1`).Scan(&uid)
	if uid > 0 {
		_, _ = db.Exec(`UPDATE saas_tenant SET owner_user_id = ? WHERE id = ?`, uid, t.ID)
		_, _ = db.Exec(`UPDATE iam_user SET tenant_id = ? WHERE id = ?`, t.ID, uid)
	}
}
