-- v1.0.47: 临时工按天计薪，工资档案增加日工资

ALTER TABLE pay_worker_profile ADD COLUMN IF NOT EXISTS daily_rate DOUBLE PRECISION NOT NULL DEFAULT 0;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.47', 'temp worker daily pay', '021209e82f086cc2ed6ae0848de6f1eea848126e700240c375246404ce736819')
ON CONFLICT (version) DO NOTHING;
