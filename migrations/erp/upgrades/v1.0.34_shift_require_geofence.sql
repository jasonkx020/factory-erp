-- v1.0.34: per-shift switch for punch geofence enforcement
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS require_geofence INTEGER NOT NULL DEFAULT 0;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.34', 'hr_shift.require_geofence punch switch', '6b3f7e24db500e4e85cf74405997d06b18b03aa730b54d34423c461ca60e922f')
ON CONFLICT (version) DO NOTHING;
