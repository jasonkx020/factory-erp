-- SaaS multi-tenant control plane + tenant_id on core business tables (greenfield).

CREATE TABLE IF NOT EXISTS saas_tenant (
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
);

CREATE TABLE IF NOT EXISTS saas_platform_user (
  id BIGSERIAL PRIMARY KEY,
  login_name TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'active',
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0,
  version INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS saas_tenant_feature (
  id BIGSERIAL PRIMARY KEY,
  tenant_id BIGINT NOT NULL,
  feature_key TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL DEFAULT NOW(),
  UNIQUE(tenant_id, feature_key)
);

INSERT INTO saas_tenant (id, code, name, plan, status)
VALUES (1, 'demo', '演示木薯厂', 'lean', 'active')
ON CONFLICT (code) DO NOTHING;

-- Add tenant_id only when the relation exists (some installs omit legacy tables).
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY[
    'iam_user',
    'iam_role',
    'iam_user_role',
    'iam_role_permission',
    'iam_menu_custom',
    'iam_login_policy',
    'iam_user_session',
    'iam_field_policy',
    'hr_employee',
    'hr_employee_department',
    'sys_organization',
    'sys_department',
    'pd_workshop',
    'pd_work_team',
    'pd_process',
    'pd_station_flow_log',
    'inv_warehouse',
    'inv_location',
    'inv_box_code',
    'pay_worker_profile',
    'pay_payroll_sheet',
    'pay_payroll_sheet_line',
    'pay_process_wage_rate',
    'crm_customer',
    'pur_weigh_ticket',
    'pur_farmer',
    'pd_piecework_day',
    'int_piecework_entry',
    'int_outbox',
    'pd_process_stock_in'
  ]
  LOOP
    IF EXISTS (
      SELECT 1 FROM information_schema.tables
      WHERE table_schema = 'public' AND table_name = t
    ) THEN
      EXECUTE format(
        'ALTER TABLE %I ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 1',
        t
      );
    END IF;
  END LOOP;
END $$;

-- Login uniqueness becomes per-tenant
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'iam_user_login_name_key') THEN
    ALTER TABLE iam_user DROP CONSTRAINT iam_user_login_name_key;
  END IF;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name = 'iam_user'
  ) THEN
    CREATE UNIQUE INDEX IF NOT EXISTS ux_iam_user_tenant_login
      ON iam_user(tenant_id, login_name) WHERE is_deleted = 0;
  END IF;
  IF EXISTS (
    SELECT 1 FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name = 'hr_employee'
  ) THEN
    CREATE UNIQUE INDEX IF NOT EXISTS ux_hr_employee_tenant_empno
      ON hr_employee(tenant_id, emp_no) WHERE is_deleted = 0;
  END IF;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'iam_user' AND column_name = 'tenant_id'
  ) THEN
    UPDATE iam_user SET tenant_id = 1 WHERE tenant_id IS NULL OR tenant_id = 0;
  END IF;
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'hr_employee' AND column_name = 'tenant_id'
  ) THEN
    UPDATE hr_employee SET tenant_id = 1 WHERE tenant_id IS NULL OR tenant_id = 0;
  END IF;
END $$;

UPDATE saas_tenant SET owner_user_id = (
  SELECT id FROM iam_user WHERE login_name = 'admin' AND is_deleted = 0 ORDER BY id LIMIT 1
) WHERE code = 'demo' AND (owner_user_id IS NULL OR owner_user_id = 0);

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.29', 'saas tenant', 'd33bae34cb233dbc4fbbf67f494c0558c179838d737876617d96492a1d2cf24d')
ON CONFLICT (version) DO NOTHING;
