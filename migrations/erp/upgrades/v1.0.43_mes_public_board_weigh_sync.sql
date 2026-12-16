-- v1.0.43: combined 读 public 时，把 mes 多出的板码/过磅按业务键补进 public。
-- 仅同步两边共有的列（mes 可能缺 tenant_id/supplier_id 等后加列）。

DO $$
DECLARE
  insert_cols text;
  select_cols text;
  sql text;
BEGIN
  IF to_regclass('mes.inv_board_code') IS NULL OR to_regclass('public.inv_board_code') IS NULL THEN
    RETURN;
  END IF;

  SELECT string_agg(quote_ident(c.column_name), ', ' ORDER BY c.ordinal_position),
         string_agg('m.' || quote_ident(c.column_name), ', ' ORDER BY c.ordinal_position)
  INTO insert_cols, select_cols
  FROM information_schema.columns c
  WHERE c.table_schema = 'public'
    AND c.table_name = 'inv_board_code'
    AND c.column_name <> 'id'
    AND EXISTS (
      SELECT 1 FROM information_schema.columns m
      WHERE m.table_schema = 'mes'
        AND m.table_name = 'inv_board_code'
        AND m.column_name = c.column_name
    );

  IF insert_cols IS NULL OR insert_cols = '' THEN
    RETURN;
  END IF;

  sql := format(
    'INSERT INTO public.inv_board_code (%s) SELECT %s FROM mes.inv_board_code m
     WHERE NOT EXISTS (SELECT 1 FROM public.inv_board_code p WHERE p.code = m.code)',
    insert_cols, select_cols
  );
  EXECUTE sql;
END $$;

DO $$
DECLARE
  insert_cols text;
  select_cols text;
  sql text;
BEGIN
  IF to_regclass('mes.pur_weigh_ticket') IS NULL OR to_regclass('public.pur_weigh_ticket') IS NULL THEN
    RETURN;
  END IF;

  SELECT string_agg(quote_ident(c.column_name), ', ' ORDER BY c.ordinal_position),
         string_agg('m.' || quote_ident(c.column_name), ', ' ORDER BY c.ordinal_position)
  INTO insert_cols, select_cols
  FROM information_schema.columns c
  WHERE c.table_schema = 'public'
    AND c.table_name = 'pur_weigh_ticket'
    AND c.column_name <> 'id'
    AND EXISTS (
      SELECT 1 FROM information_schema.columns m
      WHERE m.table_schema = 'mes'
        AND m.table_name = 'pur_weigh_ticket'
        AND m.column_name = c.column_name
    );

  IF insert_cols IS NULL OR insert_cols = '' THEN
    RETURN;
  END IF;

  sql := format(
    'INSERT INTO public.pur_weigh_ticket (%s) SELECT %s FROM mes.pur_weigh_ticket m
     WHERE NOT EXISTS (SELECT 1 FROM public.pur_weigh_ticket p WHERE p.doc_no = m.doc_no)',
    insert_cols, select_cols
  );
  EXECUTE sql;
END $$;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.43', 'mes public board weigh sync', '4776211c9ef6ed8d58955112c63387747340936aa8d16907d6cb017bcd56f7ab')
ON CONFLICT (version) DO NOTHING;
