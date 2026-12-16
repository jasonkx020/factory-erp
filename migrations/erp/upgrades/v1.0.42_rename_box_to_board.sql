-- v1.0.42: inv_box_code → inv_board_code；业务列 box_* → board_*

DO $$
BEGIN
  IF to_regclass('public.inv_box_code') IS NOT NULL
     AND to_regclass('public.inv_board_code') IS NULL THEN
    ALTER TABLE public.inv_box_code RENAME TO inv_board_code;
  END IF;
END $$;

DO $$
BEGIN
  IF to_regclass('public.inv_board_code') IS NOT NULL
     AND EXISTS (
       SELECT 1 FROM information_schema.columns
       WHERE table_schema = 'public' AND table_name = 'inv_board_code' AND column_name = 'parent_box_id'
     ) THEN
    ALTER TABLE public.inv_board_code RENAME COLUMN parent_box_id TO parent_board_id;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE c.relkind = 'S' AND n.nspname = 'public' AND c.relname = 'inv_box_code_id_seq'
  ) AND NOT EXISTS (
    SELECT 1 FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE c.relkind = 'S' AND n.nspname = 'public' AND c.relname = 'inv_board_code_id_seq'
  ) THEN
    ALTER SEQUENCE public.inv_box_code_id_seq RENAME TO inv_board_code_id_seq;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'inv_balance' AND column_name = 'box_code_id'
  ) THEN
    ALTER TABLE inv_balance RENAME COLUMN box_code_id TO board_code_id;
  END IF;
END $$;

DO $$
DECLARE
  cname text;
BEGIN
  SELECT con.conname INTO cname
  FROM pg_constraint con
  JOIN pg_class rel ON rel.oid = con.conrelid
  JOIN pg_namespace nsp ON nsp.oid = rel.relnamespace
  WHERE nsp.nspname = 'public'
    AND rel.relname = 'inv_balance'
    AND con.contype = 'u'
    AND con.conname LIKE '%box_code%'
  LIMIT 1;
  IF cname IS NOT NULL THEN
    EXECUTE format('ALTER TABLE inv_balance RENAME CONSTRAINT %I TO inv_balance_warehouse_id_product_id_batch_no_location_id_board_code_id_key', cname);
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'inv_stock_txn_line' AND column_name = 'box_code_id'
  ) THEN
    ALTER TABLE inv_stock_txn_line RENAME COLUMN box_code_id TO board_code_id;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'pd_process_return' AND column_name = 'box_code'
  ) THEN
    ALTER TABLE pd_process_return RENAME COLUMN box_code TO board_code;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'pur_weigh_ticket' AND column_name = 'box_code'
  ) THEN
    ALTER TABLE pur_weigh_ticket RENAME COLUMN box_code TO board_code;
  END IF;
END $$;

-- mes schema（若已拆分）同步改名
DO $$
BEGIN
  IF to_regclass('mes.inv_box_code') IS NOT NULL
     AND to_regclass('mes.inv_board_code') IS NULL THEN
    ALTER TABLE mes.inv_box_code RENAME TO inv_board_code;
  END IF;
END $$;

DO $$
BEGIN
  IF to_regclass('mes.inv_board_code') IS NOT NULL
     AND EXISTS (
       SELECT 1 FROM information_schema.columns
       WHERE table_schema = 'mes' AND table_name = 'inv_board_code' AND column_name = 'parent_box_id'
     ) THEN
    ALTER TABLE mes.inv_board_code RENAME COLUMN parent_box_id TO parent_board_id;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'mes' AND table_name = 'pd_process_return' AND column_name = 'box_code'
  ) THEN
    ALTER TABLE mes.pd_process_return RENAME COLUMN box_code TO board_code;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'mes' AND table_name = 'pur_weigh_ticket' AND column_name = 'box_code'
  ) THEN
    ALTER TABLE mes.pur_weigh_ticket RENAME COLUMN box_code TO board_code;
  END IF;
END $$;

-- 权限/菜单：若新名已存在则合并角色授权后删旧行；否则改名（避免 code 唯一冲突）
DO $$
BEGIN
  -- 箱码管理 → 板码管理
  UPDATE iam_role_permission rp
  SET permission_id = p_new.id
  FROM iam_permission p_old
  JOIN iam_permission p_new
    ON p_new.code = REPLACE(p_old.code, ':箱码管理:', ':板码管理:')
  WHERE rp.permission_id = p_old.id
    AND p_old.module = '箱码管理'
    AND NOT EXISTS (
      SELECT 1 FROM iam_role_permission x
      WHERE x.role_id = rp.role_id AND x.permission_id = p_new.id
    );

  DELETE FROM iam_role_permission
  WHERE permission_id IN (SELECT id FROM iam_permission WHERE module = '箱码管理');

  DELETE FROM iam_permission WHERE module = '箱码管理';

  UPDATE iam_permission
  SET module = '板码管理',
      name = REPLACE(name, '箱码管理', '板码管理'),
      code = REPLACE(code, ':箱码管理:', ':板码管理:')
  WHERE module = '箱码管理';

  -- 溯源批号 → 溯源码
  UPDATE iam_role_permission rp
  SET permission_id = p_new.id
  FROM iam_permission p_old
  JOIN iam_permission p_new
    ON p_new.code = REPLACE(p_old.code, ':溯源批号:', ':溯源码:')
  WHERE rp.permission_id = p_old.id
    AND p_old.module = '溯源批号'
    AND NOT EXISTS (
      SELECT 1 FROM iam_role_permission x
      WHERE x.role_id = rp.role_id AND x.permission_id = p_new.id
    );

  DELETE FROM iam_role_permission
  WHERE permission_id IN (SELECT id FROM iam_permission WHERE module = '溯源批号');

  DELETE FROM iam_permission WHERE module = '溯源批号';

  UPDATE iam_permission
  SET module = '溯源码',
      name = REPLACE(name, '溯源批号', '溯源码'),
      code = REPLACE(code, ':溯源批号:', ':溯源码:')
  WHERE module = '溯源批号';
END $$;

-- mes 序列（若存在）
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE c.relkind = 'S' AND n.nspname = 'mes' AND c.relname = 'inv_box_code_id_seq'
  ) AND NOT EXISTS (
    SELECT 1 FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE c.relkind = 'S' AND n.nspname = 'mes' AND c.relname = 'inv_board_code_id_seq'
  ) THEN
    ALTER SEQUENCE mes.inv_box_code_id_seq RENAME TO inv_board_code_id_seq;
  END IF;
END $$;

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.42', 'rename box to board', '5085809a3ccee412244f834050665377849e120caa52a4218547d9cb06989535')
ON CONFLICT (version) DO NOTHING;
