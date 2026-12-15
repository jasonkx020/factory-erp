-- v1.0.36: auto voucher linkage from business cash posts
ALTER TABLE fin_voucher ADD COLUMN IF NOT EXISTS source_doc_type TEXT;
ALTER TABLE fin_voucher ADD COLUMN IF NOT EXISTS source_doc_id BIGINT;
ALTER TABLE fin_voucher ADD COLUMN IF NOT EXISTS auto_generated INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_fin_voucher_source ON fin_voucher(source_doc_type, source_doc_id);

ALTER TABLE inv_material_to_payable ADD COLUMN IF NOT EXISTS fund_account_id INTEGER;
ALTER TABLE inv_material_to_payable ADD COLUMN IF NOT EXISTS paid_at TEXT;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.36', 'fin_voucher auto source + material payable pay', 'ec3214d0c810fe098876d2ab318cf8cc9b5af610322a2b36ae55dae477ebc560')
ON CONFLICT (version) DO NOTHING;
