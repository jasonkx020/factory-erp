-- v1.0.37: tax profile, VAT subjects, invoice lines, VAT period worksheet
CREATE TABLE IF NOT EXISTS fin_tax_profile (
  id BIGSERIAL PRIMARY KEY,
  taxpayer_type TEXT NOT NULL DEFAULT 'small',
  tax_no TEXT,
  invoice_title TEXT,
  address_phone TEXT,
  bank_account TEXT,
  small_levy_rate DOUBLE PRECISION NOT NULL DEFAULT 0.01,
  default_output_rate DOUBLE PRECISION NOT NULL DEFAULT 0.13,
  updated_at TEXT NOT NULL DEFAULT NOW()
);

INSERT INTO fin_tax_profile(taxpayer_type, small_levy_rate, default_output_rate)
SELECT 'small', 0.01, 0.13
WHERE NOT EXISTS (SELECT 1 FROM fin_tax_profile);

ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS tax_rate DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS amount_ex_tax DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS amount_inc_tax DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS invoice_type TEXT NOT NULL DEFAULT 'vat_normal';
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS certify_status TEXT NOT NULL DEFAULT 'none';
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS certify_period TEXT;
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS source_doc_type TEXT;
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS source_doc_id BIGINT;
ALTER TABLE fin_invoice ADD COLUMN IF NOT EXISTS voucher_id BIGINT;

CREATE TABLE IF NOT EXISTS fin_invoice_line (
  id BIGSERIAL PRIMARY KEY,
  invoice_id BIGINT NOT NULL,
  item_name TEXT NOT NULL DEFAULT '',
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  price DOUBLE PRECISION NOT NULL DEFAULT 0,
  amount_ex_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  tax_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  amount_inc_tax DOUBLE PRECISION NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_fin_invoice_line_inv ON fin_invoice_line(invoice_id);

CREATE TABLE IF NOT EXISTS fin_vat_period (
  id BIGSERIAL PRIMARY KEY,
  period TEXT NOT NULL UNIQUE,
  taxpayer_type TEXT NOT NULL DEFAULT 'small',
  output_ex_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  output_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  input_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  input_certified DOUBLE PRECISION NOT NULL DEFAULT 0,
  input_transfer_out DOUBLE PRECISION NOT NULL DEFAULT 0,
  payable_tax DOUBLE PRECISION NOT NULL DEFAULT 0,
  worksheet_json TEXT,
  status TEXT NOT NULL DEFAULT 'draft',
  generated_at TEXT NOT NULL DEFAULT NOW()
);

-- ensure tax / equity subjects (idempotent)
INSERT INTO fin_account_subject(code, name, subject_type, status)
SELECT v.code, v.name, v.st, 'active' FROM (VALUES ('v1.0.37', 'fin tax profile VAT invoice lines vat period', 'c4f860b0153e3f73104b411274f8a1e3df288a0613afb72d644eebd05bb2c21a'),
  ('222101', '应交增值税', 'liability'),
  ('22210101', '进项税额', 'liability'),
  ('22210102', '销项税额', 'liability'),
  ('22210103', '已交税金', 'liability'),
  ('22210104', '进项税额转出', 'liability'),
  ('222102', '应交增值税(小规模)', 'liability'),
  ('3001', '实收资本', 'equity'),
  ('3103', '本年利润', 'equity'),
  ('3104', '利润分配', 'equity'),
  ('5051', '其他业务收入', 'income'),
  ('5402', '其他业务成本', 'expense')
) AS v(code, name, st)
WHERE NOT EXISTS (SELECT 1 FROM fin_account_subject s WHERE s.code = v.code);

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.37', 'fin tax profile VAT invoice lines vat period', '0f960b6423aa12eae7331c0c0528ed8b36181c7d7e730931952f348ed50b4a8b')
ON CONFLICT (version) DO NOTHING;
