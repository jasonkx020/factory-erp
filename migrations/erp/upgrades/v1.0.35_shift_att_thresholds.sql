-- v1.0.35: move late/early thresholds onto hr_shift; default punch shift; month early_times
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS late_minutes INTEGER NOT NULL DEFAULT 10;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS early_minutes INTEGER NOT NULL DEFAULT 10;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS is_default INTEGER NOT NULL DEFAULT 0;

ALTER TABLE hr_attendance_month_stat ADD COLUMN IF NOT EXISTS early_times INTEGER NOT NULL DEFAULT 0;

-- migrate from legacy active attendance rule (if any)
UPDATE hr_shift sh
SET
  late_minutes = COALESCE(r.late_minutes, sh.late_minutes),
  early_minutes = COALESCE(r.early_minutes, sh.early_minutes),
  is_default = 1
FROM (
  SELECT shift_id, late_minutes, early_minutes
  FROM hr_attendance_rule
  WHERE status = 'active' AND COALESCE(shift_id, 0) > 0
  ORDER BY id
  LIMIT 1
) r
WHERE sh.id = r.shift_id;

-- keep at most one default, then ensure one among active
UPDATE hr_shift SET is_default = 0
WHERE id NOT IN (SELECT id FROM (SELECT id FROM hr_shift WHERE COALESCE(is_default,0)=1 ORDER BY id LIMIT 1) t);

UPDATE hr_shift SET is_default = 1
WHERE id IN (
  SELECT id FROM (
    SELECT id FROM hr_shift WHERE status = 'active' ORDER BY COALESCE(is_default,0) DESC, id LIMIT 1
  ) t
)
AND NOT EXISTS (SELECT 1 FROM hr_shift WHERE COALESCE(is_default,0)=1);

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.35', 'shift late/early thresholds + default + month early_times', '3a8fbb5276422ddc9488480eca00649a1133b6a7d51a4f7989ef65ccfa99a05e')
ON CONFLICT (version) DO NOTHING;
