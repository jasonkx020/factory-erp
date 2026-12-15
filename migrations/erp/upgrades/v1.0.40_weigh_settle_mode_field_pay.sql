-- v1.0.40: weigh settle_mode + settlement field pay channels
ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS settle_mode TEXT NOT NULL DEFAULT 'after_inbound';
ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS pay_channel TEXT;
ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS pay_source TEXT;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.40', 'weigh settle_mode field pay', '9e83345bf393d5c364ce48a93a559d1594045e91450bcee7d6ee16cf92dc449e')
ON CONFLICT (version) DO NOTHING;
