-- v1.0.33: many-to-many link between hr_shift and attendance geofence
CREATE TABLE IF NOT EXISTS hr_shift_geofence (
  shift_id BIGINT NOT NULL,
  geofence_id BIGINT NOT NULL,
  PRIMARY KEY (shift_id, geofence_id)
);
CREATE INDEX IF NOT EXISTS idx_hr_shift_geofence_fence ON hr_shift_geofence(geofence_id);

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.33', 'hr_shift linked to attendance geofences', '6c40b12cf375232bdd225f1877151faf595244f17e23a3d4885072186000803a')
ON CONFLICT (version) DO NOTHING;
