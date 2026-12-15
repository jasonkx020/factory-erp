-- v1.0.39: 供应商档案字段级变更记录
CREATE TABLE IF NOT EXISTS pur_supplier_change_log (
  id BIGSERIAL PRIMARY KEY,
  supplier_id BIGINT NOT NULL,
  action TEXT NOT NULL,
  actor_user_id BIGINT,
  actor_name TEXT,
  changes_json TEXT NOT NULL DEFAULT '[]',
  remark TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pur_supplier_chg_sid ON pur_supplier_change_log(supplier_id, id DESC);

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.39', 'supplier field change log', 'cbed69d523b3e83490b6b6e6e2fdb243bb436ea03e503ae88f3f95ed904ea8ed')
ON CONFLICT (version) DO NOTHING;
