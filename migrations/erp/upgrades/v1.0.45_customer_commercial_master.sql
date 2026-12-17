-- v1.0.45: 客户主数据商用化——开票银行、收货地址、变更日志、交易状态扩展

ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS party_kind TEXT NOT NULL DEFAULT 'enterprise';
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS uscc TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS legal_person TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS register_address TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS invoice_title TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS tax_no TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS bank_name TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS bank_account TEXT;
ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS license_copy_url TEXT;

CREATE TABLE IF NOT EXISTS crm_customer_ship_addr (
  id BIGSERIAL PRIMARY KEY,
  customer_id BIGINT NOT NULL,
  address TEXT NOT NULL,
  contact_name TEXT,
  mobile TEXT,
  is_default INTEGER NOT NULL DEFAULT 0,
  use_count INTEGER NOT NULL DEFAULT 0,
  last_used_at TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  UNIQUE(customer_id, address)
);
CREATE INDEX IF NOT EXISTS idx_crm_customer_ship_addr_cid
  ON crm_customer_ship_addr(customer_id);

CREATE TABLE IF NOT EXISTS crm_customer_change_log (
  id BIGSERIAL PRIMARY KEY,
  customer_id BIGINT NOT NULL,
  action TEXT NOT NULL,
  actor_user_id BIGINT,
  actor_name TEXT,
  changes_json TEXT NOT NULL DEFAULT '[]',
  remark TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_crm_customer_chg_cid
  ON crm_customer_change_log(customer_id, id DESC);

-- 档案单地址迁入收货地址簿（可空；不覆盖已有）
INSERT INTO crm_customer_ship_addr(customer_id, address, contact_name, mobile, is_default, use_count)
SELECT c.id, TRIM(c.address), NULLIF(TRIM(COALESCE(c.contact_name, '')), ''), NULLIF(TRIM(COALESCE(c.mobile, '')), ''), 1, 0
FROM crm_customer c
WHERE COALESCE(c.is_deleted, 0) = 0
  AND NULLIF(TRIM(COALESCE(c.address, '')), '') IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM crm_customer_ship_addr a
    WHERE a.customer_id = c.id AND a.address = TRIM(c.address)
  );

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.45', 'customer commercial master', 'e435641e7b57bd287e645834feeeea9a4eab24c9fbce59fd5bc0b0e566cf5ef2')
ON CONFLICT (version) DO NOTHING;
