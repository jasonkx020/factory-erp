-- v1.0.34: per-shift switch for punch geofence enforcement
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS require_geofence INTEGER NOT NULL DEFAULT 0;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.34', 'hr_shift.require_geofence punch switch', 'hr-shift-require-geofence-v1')
ON CONFLICT (version) DO NOTHING;
