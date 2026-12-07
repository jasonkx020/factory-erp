-- v1.0.27: integration inbox id columns

ALTER TABLE int_stock_move ADD COLUMN IF NOT EXISTS id BIGSERIAL;
ALTER TABLE int_farmer_receipt ADD COLUMN IF NOT EXISTS id BIGSERIAL;
ALTER TABLE inv_stock_txn_line ADD COLUMN IF NOT EXISTS batch_no TEXT;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.27', 'integration inbox id columns', '6b6e17a60beb3882ed0d5ecdfc8f44ca79d09121d338ecedf3cf27569659c248')
ON CONFLICT (version) DO NOTHING;
