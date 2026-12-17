-- v1.0.44: 供应商可关联多条产品产地地址；入库时可下拉选用，手输则自动记入

CREATE TABLE IF NOT EXISTS pur_supplier_origin_addr (
  id BIGSERIAL PRIMARY KEY,
  supplier_id BIGINT NOT NULL,
  address TEXT NOT NULL,
  is_default INTEGER NOT NULL DEFAULT 0,
  use_count INTEGER NOT NULL DEFAULT 0,
  last_used_at TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  UNIQUE(supplier_id, address)
);

CREATE INDEX IF NOT EXISTS idx_pur_supplier_origin_addr_sid
  ON pur_supplier_origin_addr(supplier_id);

-- 把档案上已有的单条产地迁入关联表（可空；不覆盖已有行）
INSERT INTO pur_supplier_origin_addr(supplier_id, address, is_default, use_count)
SELECT s.id, TRIM(s.origin), 1, 0
FROM pur_supplier s
WHERE COALESCE(s.is_deleted, 0) = 0
  AND NULLIF(TRIM(COALESCE(s.origin, '')), '') IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM pur_supplier_origin_addr a
    WHERE a.supplier_id = s.id AND a.address = TRIM(s.origin)
  );

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.44', 'supplier origin addresses', 'c09e152cf4dc9f88f485112c58e017e11705f076a7f00fc44fe00bd751c0fa31')
ON CONFLICT (version) DO NOTHING;
