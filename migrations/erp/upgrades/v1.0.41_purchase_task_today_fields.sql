-- v1.0.41: purchase task fields for today dispatch
ALTER TABLE pur_purchase_task ADD COLUMN IF NOT EXISTS title TEXT;
ALTER TABLE pur_purchase_task ADD COLUMN IF NOT EXISTS supplier_id BIGINT;
ALTER TABLE pur_purchase_task ADD COLUMN IF NOT EXISTS remark TEXT;
ALTER TABLE pur_purchase_task ADD COLUMN IF NOT EXISTS unit TEXT NOT NULL DEFAULT 'kg';
ALTER TABLE pur_purchase_task ADD COLUMN IF NOT EXISTS received_qty DOUBLE PRECISION NOT NULL DEFAULT 0;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.41', 'purchase task today fields', '0e7293f966610257272b94bea4b8a62ab5c1d911acdcaea5fdd3b30b1d93b2dd')
ON CONFLICT (version) DO NOTHING;
