package saas

import (
	"database/sql"
	"log"
	"strings"
)

// EnsureSchema creates platform control-plane tables and tenant_id columns on business tables.
func EnsureSchema(db *sql.DB, driver string) {
	if db == nil {
		return
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS saas_tenant (
			id BIGSERIAL PRIMARY KEY,
			code TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			plan TEXT NOT NULL DEFAULT 'lean',
			status TEXT NOT NULL DEFAULT 'active',
			owner_user_id BIGINT,
			remark TEXT,
			created_at TEXT NOT NULL DEFAULT NOW(),
			updated_at TEXT NOT NULL DEFAULT NOW(),
			is_deleted INTEGER NOT NULL DEFAULT 0,
			version INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS saas_platform_user (
			id BIGSERIAL PRIMARY KEY,
			login_name TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			name TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active',
			created_at TEXT NOT NULL DEFAULT NOW(),
			updated_at TEXT NOT NULL DEFAULT NOW(),
			is_deleted INTEGER NOT NULL DEFAULT 0,
			version INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS saas_tenant_feature (
			id BIGSERIAL PRIMARY KEY,
			tenant_id BIGINT NOT NULL,
			feature_key TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT NOW(),
			UNIQUE(tenant_id, feature_key)
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			log.Printf("saas schema: %v", err)
		}
	}
	for _, alter := range []string{
		`ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS seat_limit INTEGER NOT NULL DEFAULT 50`,
		`ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS billing_cycle TEXT NOT NULL DEFAULT 'monthly'`,
		`ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS subscribed_at TEXT`,
		`ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS expires_at TEXT`,
		`ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS auto_suspend INTEGER NOT NULL DEFAULT 1`,
	} {
		if _, err := db.Exec(alter); err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			_ = err
		}
	}
	ensureTenantColumns(db, driver)
	ensureDemoTenant(db)
	ensureRLS(db, driver)
}

var tenantizedTables = []string{
	"iam_user",
	"iam_role",
	"iam_user_role",
	"iam_permission",
	"iam_role_permission",
	"iam_menu_custom",
	"iam_login_policy",
	"iam_user_session",
	"iam_field_policy",
	"hr_employee",
	"hr_employee_department",
	"sys_organization",
	"sys_department",
	"pd_workshop",
	"pd_work_team",
	"pd_process",
	"pd_process_route",
	"pd_shift",
	"pd_station_flow_log",
	"pd_piecework_summary",
	"pd_production_task",
	"pur_weigh_ticket",
	"pur_weigh_variety",
	"pur_farmer",
	"pur_farmer_settlement",
	"inv_warehouse",
	"inv_location",
	"inv_board_code",
	"inv_stock_move",
	"pay_worker_profile",
	"pay_payroll_sheet",
	"pay_payroll_sheet_line",
	"pay_process_wage_rate",
	"fin_voucher",
	"fin_voucher_line",
	"fin_account",
	"fin_cash_flow",
	"crm_customer",
	"sal_order",
	"prd_product",
	"sys_operation_log",
	"int_outbox",
	"int_inbox",
	"int_piecework_entry",
}

func ensureTenantColumns(db *sql.DB, driver string) {
	isPG := strings.Contains(strings.ToLower(driver), "postgres")
	for _, table := range tenantizedTables {
		var err error
		if isPG {
			_, err = db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 1`)
		} else {
			// SQLite: ignore if exists
			_, err = db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN tenant_id INTEGER NOT NULL DEFAULT 1`)
		}
		if err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			// table may not exist yet on slim installs
			_ = err
		}
	}
	if isPG {
		_, _ = db.Exec(`
			DO $$ BEGIN
				IF EXISTS (
					SELECT 1 FROM pg_constraint WHERE conname = 'iam_user_login_name_key'
				) THEN
					ALTER TABLE iam_user DROP CONSTRAINT iam_user_login_name_key;
				END IF;
			END $$`)
		_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS ux_iam_user_tenant_login ON iam_user(tenant_id, login_name) WHERE is_deleted = 0`)
		_, _ = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS ux_hr_employee_tenant_empno ON hr_employee(tenant_id, emp_no) WHERE is_deleted = 0`)
	}
}

func ensureDemoTenant(db *sql.DB) {
	var n int
	_ = db.QueryRow(`SELECT COUNT(1) FROM saas_tenant WHERE is_deleted = 0`).Scan(&n)
	if n > 0 {
		return
	}
	_, err := db.Exec(`
		INSERT INTO saas_tenant (id, code, name, plan, status)
		VALUES (1, 'demo', '演示木薯厂', 'lean', 'active')`)
	if err != nil {
		_, _ = db.Exec(`
			INSERT INTO saas_tenant (code, name, plan, status)
			VALUES ('demo', '演示木薯厂', 'lean', 'active')`)
	}
	// backfill existing rows onto demo tenant
	for _, table := range tenantizedTables {
		_, _ = db.Exec(`UPDATE ` + table + ` SET tenant_id = 1 WHERE tenant_id IS NULL OR tenant_id = 0`)
	}
}

func ensureRLS(db *sql.DB, driver string) {
	if !strings.Contains(strings.ToLower(driver), "postgres") {
		return
	}
	// Soft RLS: when app.tenant_id is unset (bootstrap/platform), allow all rows;
	// when set by request middleware, only that tenant's rows are visible.
	for _, table := range tenantizedTables {
		_, err := db.Exec(`ALTER TABLE ` + table + ` ENABLE ROW LEVEL SECURITY`)
		if err != nil {
			continue
		}
		pol := `tenant_isolation_` + table
		_, _ = db.Exec(`DROP POLICY IF EXISTS ` + pol + ` ON ` + table)
		_, _ = db.Exec(`
			CREATE POLICY ` + pol + ` ON ` + table + ` FOR ALL
			USING (
				COALESCE(NULLIF(current_setting('app.tenant_id', true), ''), '') = ''
				OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::bigint
			)
			WITH CHECK (
				COALESCE(NULLIF(current_setting('app.tenant_id', true), ''), '') = ''
				OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::bigint
			)`)
	}
}
