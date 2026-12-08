-- 工资单支持按日期间：period_day=0 月结，1-31 日结（仅计件）
ALTER TABLE pay_payroll_sheet ADD COLUMN IF NOT EXISTS period_day INTEGER NOT NULL DEFAULT 0;

ALTER TABLE pay_payroll_sheet DROP CONSTRAINT IF EXISTS pay_payroll_sheet_period_year_period_month_key;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_indexes WHERE schemaname = 'public' AND indexname = 'uq_pay_payroll_sheet_period'
  ) THEN
    CREATE UNIQUE INDEX uq_pay_payroll_sheet_period
      ON pay_payroll_sheet(period_year, period_month, period_day);
  END IF;
END $$;
