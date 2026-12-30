-- v1.0.49: 过磅幂等键、到货供应商、未作废结算唯一

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS idempotency_key TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS uq_pur_weigh_ticket_idempotency
  ON pur_weigh_ticket (idempotency_key)
  WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';

ALTER TABLE pur_inbound_arrival ADD COLUMN IF NOT EXISTS supplier_id BIGINT;
ALTER TABLE pur_inbound_arrival ALTER COLUMN farmer_id DROP NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_pur_farmer_settlement_weigh_open
  ON pur_farmer_settlement (weigh_ticket_id)
  WHERE weigh_ticket_id IS NOT NULL AND COALESCE(status,'') <> 'void';

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.49', 'weigh consistency idempotency', '2ea3c9ce72246d70a73f8e27001a25ddb4bd7fa5379e747a971ce0105e340554')
ON CONFLICT (version) DO NOTHING;
