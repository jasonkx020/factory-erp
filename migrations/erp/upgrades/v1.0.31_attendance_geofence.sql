-- v1.0.31: attendance geofence polygons + punch coordinates

CREATE TABLE IF NOT EXISTS hr_attendance_geofence (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  polygon_json TEXT NOT NULL DEFAULT '[]',
  enabled INTEGER NOT NULL DEFAULT 1,
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW()
);

ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_in_lat DOUBLE PRECISION;
ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_in_lng DOUBLE PRECISION;
ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_out_lat DOUBLE PRECISION;
ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS check_out_lng DOUBLE PRECISION;
ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS punch_accuracy_m DOUBLE PRECISION;
ALTER TABLE hr_attendance_record ADD COLUMN IF NOT EXISTS geofence_id BIGINT;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.31', 'attendance geofence polygons and punch coordinates', '007ae9e7b93fee48231ab51b2d9b226f22e83472d92c57b56c8389146d24f4db')
ON CONFLICT (version) DO NOTHING;
