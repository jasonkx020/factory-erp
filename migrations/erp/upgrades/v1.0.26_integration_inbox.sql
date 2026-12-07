-- v1.0.26: inbox tables for ERP-MES integration (idempotent stock, piecework, farmer receipt)
CREATE TABLE IF NOT EXISTS int_stock_move (
  idempotency_key TEXT PRIMARY KEY,
  txn_id BIGINT NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS int_piecework_entry (
  id BIGSERIAL PRIMARY KEY,
  idempotency_key TEXT NOT NULL UNIQUE,
  worker_id BIGINT NOT NULL,
  process_id BIGINT NOT NULL,
  biz_date TEXT NOT NULL,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  amount DOUBLE PRECISION NOT NULL DEFAULT 0,
  rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'open',
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS int_farmer_receipt (
  idempotency_key TEXT PRIMARY KEY,
  settlement_id BIGINT NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS int_production_order (
  idempotency_key TEXT PRIMARY KEY,
  doc_no TEXT NOT NULL,
  product_id BIGINT NOT NULL DEFAULT 0,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  biz_date TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT NOW()
);

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.26', 'ERP-MES integration inbox tables', '746817b56350d138bdc06f5b02df84aee794177e2822c2beeb59f6203e5926dd')
ON CONFLICT (version) DO NOTHING;
