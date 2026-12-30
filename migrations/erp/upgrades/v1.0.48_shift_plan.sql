-- v1.0.48: 产线班次排班授权（planned / 自动开工 / 同车间同日唯一）

CREATE TABLE IF NOT EXISTS pd_shift_auto_plan (
  id BIGSERIAL PRIMARY KEY,
  workshop_dept_id INTEGER NOT NULL UNIQUE,
  enabled INTEGER NOT NULL DEFAULT 0,
  date_from TEXT,
  date_to TEXT,
  dates_json TEXT NOT NULL DEFAULT '[]',
  reuse_members INTEGER NOT NULL DEFAULT 1,
  remark TEXT,
  updated_at TEXT NOT NULL DEFAULT NOW()
);

DO $$
DECLARE
  rec RECORD;
  drop_id BIGINT;
BEGIN
  FOR rec IN
    SELECT COALESCE(workshop_dept_id,0) AS ws, left(biz_date, 10) AS d, MAX(id) AS keep_id
    FROM pd_shift
    GROUP BY COALESCE(workshop_dept_id,0), left(biz_date, 10)
    HAVING COUNT(1) > 1
  LOOP
    FOR drop_id IN
      SELECT id FROM pd_shift
      WHERE COALESCE(workshop_dept_id,0)=rec.ws AND left(biz_date, 10)=rec.d AND id<>rec.keep_id
    LOOP
      INSERT INTO pd_shift_member(shift_id, employee_id, process_id)
      SELECT rec.keep_id, employee_id, process_id FROM pd_shift_member WHERE shift_id=drop_id
      ON CONFLICT DO NOTHING;
      DELETE FROM pd_shift_member WHERE shift_id=drop_id;
      DELETE FROM pd_shift WHERE id=drop_id;
    END LOOP;
  END LOOP;
END $$;

-- biz_date 为 TEXT，::date / to_date 依赖 DateStyle，属 STABLE，不能用于索引。
-- 业务日期统一存 YYYY-MM-DD，用 left(..., 10) 做同车间同日唯一。
CREATE UNIQUE INDEX IF NOT EXISTS uq_pd_shift_workshop_date
  ON pd_shift ((COALESCE(workshop_dept_id,0)), (left(biz_date, 10)));

UPDATE pd_shift SET status='closed' WHERE (biz_date::date) < CURRENT_DATE AND status IN ('open','planned');
UPDATE pd_shift SET status='open' WHERE (biz_date::date) = CURRENT_DATE AND status='planned';
UPDATE pd_shift SET status='planned' WHERE (biz_date::date) > CURRENT_DATE AND status='open';

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.48', 'shift plan lifecycle', 'a28e7eff3dc9a6106edd981c5ec16a4a53ea07038d9f8885a492a158d09f861c')
ON CONFLICT (version) DO NOTHING;
