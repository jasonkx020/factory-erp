-- SaaS subscription ledger fields on saas_tenant (no payment gateway).

ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS seat_limit INTEGER NOT NULL DEFAULT 50;
ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS billing_cycle TEXT NOT NULL DEFAULT 'monthly';
ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS subscribed_at TEXT;
ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS expires_at TEXT;
ALTER TABLE saas_tenant ADD COLUMN IF NOT EXISTS auto_suspend INTEGER NOT NULL DEFAULT 1;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.30', 'saas subscription', 'aa2fde12637bb2f67fbfed1d1850097842bc76e318397ef1ef3d2b4199ae787e')
ON CONFLICT (version) DO NOTHING;
