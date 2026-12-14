-- v1.0.32: hr_shift two work slots + rest break (annotation only)
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS am_start TEXT;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS am_end TEXT;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS rest_start TEXT;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS rest_end TEXT;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS pm_start TEXT;
ALTER TABLE hr_shift ADD COLUMN IF NOT EXISTS pm_end TEXT;

-- Backfill first slot from legacy columns; leave rest/pm empty for old rows
UPDATE hr_shift SET am_start = start_time WHERE COALESCE(am_start, '') = '' AND COALESCE(start_time, '') <> '';
UPDATE hr_shift SET am_end = end_time WHERE COALESCE(am_end, '') = '' AND COALESCE(end_time, '') <> '';

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.32', 'hr_shift am/rest/pm time slots', 'hr-shift-slots-v1')
ON CONFLICT (version) DO NOTHING;
