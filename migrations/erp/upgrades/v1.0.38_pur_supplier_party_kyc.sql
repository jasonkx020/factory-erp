-- v1.0.38: supplier party_kind KYC + weigh/settlement supplier_id + migrate farmers

ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS party_kind TEXT NOT NULL DEFAULT 'enterprise';
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS mobile TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS id_card_no TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS id_card_front_url TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS id_card_back_url TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS bank_card_front_url TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS origin TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS default_unit_price DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS source_farmer_id BIGINT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS legal_mobile TEXT;
ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS license_copy_url TEXT;

CREATE INDEX IF NOT EXISTS idx_pur_supplier_party_mobile ON pur_supplier(party_kind, mobile);
CREATE INDEX IF NOT EXISTS idx_pur_supplier_id_card ON pur_supplier(id_card_no);
CREATE INDEX IF NOT EXISTS idx_pur_supplier_source_farmer ON pur_supplier(source_farmer_id);

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS supplier_id BIGINT;
ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS supplier_id BIGINT;
ALTER TABLE pur_weigh_ticket ALTER COLUMN farmer_id DROP NOT NULL;
CREATE INDEX IF NOT EXISTS idx_pur_weigh_ticket_supplier ON pur_weigh_ticket(supplier_id);
CREATE INDEX IF NOT EXISTS idx_pur_farmer_settlement_supplier ON pur_farmer_settlement(supplier_id);

-- migrate farmers → person suppliers (idempotent by source_farmer_id)
INSERT INTO pur_supplier(
  code, name, supplier_type, status, party_kind, mobile, origin, default_unit_price,
  source_farmer_id, remark, created_at, updated_at, is_deleted
)
SELECT
  CASE WHEN f.code IS NULL OR f.code = '' THEN 'SP-F' || f.id::text ELSE 'SP-' || f.code END,
  f.name,
  'raw',
  CASE WHEN COALESCE(f.status,'active') = 'active' THEN 'qualified' ELSE COALESCE(f.status,'qualified') END,
  'person',
  f.mobile,
  f.origin,
  COALESCE(f.default_unit_price, 0),
  f.id,
  COALESCE(f.remark,''),
  COALESCE(f.created_at, NOW()::text),
  COALESCE(f.updated_at, NOW()::text),
  COALESCE(f.is_deleted, 0)
FROM pur_farmer f
WHERE COALESCE(f.is_deleted,0)=0
  AND NOT EXISTS (SELECT 1 FROM pur_supplier s WHERE s.source_farmer_id = f.id);

UPDATE pur_weigh_ticket w
SET supplier_id = s.id
FROM pur_supplier s
WHERE w.supplier_id IS NULL
  AND s.source_farmer_id = w.farmer_id
  AND w.farmer_id IS NOT NULL;

UPDATE pur_farmer_settlement fs
SET supplier_id = s.id
FROM pur_supplier s
WHERE fs.supplier_id IS NULL
  AND s.source_farmer_id = fs.farmer_id
  AND fs.farmer_id IS NOT NULL;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.38', 'supplier party_kind KYC weigh supplier_id farmer migrate', '6ad9f07ae71e2b590c413051832168f7e39aa2b6e7d63d5a7d206d8f852f2250')
ON CONFLICT (version) DO NOTHING;
