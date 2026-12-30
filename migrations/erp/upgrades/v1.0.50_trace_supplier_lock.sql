-- v1.0.50: 溯源批号按供应商锁定

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS supplier_id BIGINT;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.50', 'trace batch supplier lock', '69d1744fa3bea19a3545037676bd69de5ef5b11dee6cc8db23fe737dd3c5a70a')
ON CONFLICT (version) DO NOTHING;
