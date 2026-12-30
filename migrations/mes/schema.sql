-- MES-owned tables. Inventory balances stay in the ERP database.

CREATE TABLE IF NOT EXISTS pd_work_team (
  id BIGSERIAL PRIMARY KEY,
  dept_id INTEGER NOT NULL,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  leader_employee_id INTEGER,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0,
  UNIQUE(dept_id, code)
);

CREATE TABLE IF NOT EXISTS pd_process (
  id BIGSERIAL PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  process_type TEXT,
  is_piecework INTEGER NOT NULL DEFAULT 0,
  is_handover_point INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pd_routing (
  id BIGSERIAL PRIMARY KEY,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  product_id INTEGER,
  version_no TEXT NOT NULL DEFAULT 'V1',
  status TEXT NOT NULL DEFAULT 'active',
  graph_json TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0,
  UNIQUE(code, version_no)
);

CREATE TABLE IF NOT EXISTS pd_flow_graph (
  id BIGSERIAL PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  kind TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'draft',
  routing_id INTEGER,
  graph_json TEXT NOT NULL DEFAULT '{}',
  version_no TEXT NOT NULL DEFAULT 'V1',
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pd_routing_step (
  id BIGSERIAL PRIMARY KEY,
  routing_id INTEGER NOT NULL,
  seq_no INTEGER NOT NULL,
  process_id INTEGER NOT NULL,
  step_code TEXT,
  step_name TEXT,
  is_piecework INTEGER NOT NULL DEFAULT 0,
  is_inbound_checkpoint INTEGER NOT NULL DEFAULT 0,
  is_qc_required INTEGER NOT NULL DEFAULT 0,
  auto_next INTEGER NOT NULL DEFAULT 1,
  auto_stock_in INTEGER NOT NULL DEFAULT 0,
  auto_stock_out INTEGER NOT NULL DEFAULT 0,
  warehouse_id INTEGER,
  workshop_dept_id INTEGER,
  tool_names TEXT,
  input_product_id INTEGER,
  aux_product_id INTEGER,
  output_product_id INTEGER,
  byproduct_type TEXT,
  sku_change INTEGER NOT NULL DEFAULT 0,
  allow_return INTEGER NOT NULL DEFAULT 1,
  allow_scrap INTEGER NOT NULL DEFAULT 1,
  default_exit TEXT NOT NULL DEFAULT 'next',
  UNIQUE(routing_id, seq_no),
  FOREIGN KEY(routing_id) REFERENCES pd_routing(id),
  FOREIGN KEY(process_id) REFERENCES pd_process(id)
);

CREATE TABLE IF NOT EXISTS inv_board_code (
  id BIGSERIAL PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  product_id INTEGER NOT NULL,
  warehouse_id INTEGER,
  batch_no TEXT,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  weight DOUBLE PRECISION,
  parent_board_id INTEGER,
  current_process_id INTEGER,
  current_step_id INTEGER,
  task_id INTEGER,
  work_order_id INTEGER,
  status TEXT NOT NULL DEFAULT 'open',
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pd_process_issue (
  id BIGSERIAL PRIMARY KEY,
  board_id BIGINT NOT NULL,
  board_code TEXT NOT NULL DEFAULT '',
  trace_code TEXT NOT NULL DEFAULT '',
  process_id BIGINT NOT NULL,
  step_id BIGINT NOT NULL DEFAULT 0,
  worker_id BIGINT NOT NULL DEFAULT 0,
  issue_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  returned_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  completed_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'open',
  biz_status TEXT NOT NULL DEFAULT 'open',
  issued_by_employee_id BIGINT NOT NULL DEFAULT 0,
  work_done_at TIMESTAMPTZ,
  work_done_by BIGINT NOT NULL DEFAULT 0,
  pending_return_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  pending_reweigh_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  pending_photo_url TEXT NOT NULL DEFAULT '',
  pending_return_by BIGINT NOT NULL DEFAULT 0,
  pending_remark TEXT NOT NULL DEFAULT '',
  source TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT pd_process_issue_kg_chk CHECK (returned_kg + completed_kg <= issue_kg + 0.0001)
);

CREATE TABLE IF NOT EXISTS pd_process_stock_in (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL DEFAULT '',
  trace_code TEXT NOT NULL DEFAULT '',
  process_id BIGINT NOT NULL DEFAULT 0,
  board_id BIGINT NOT NULL DEFAULT 0,
  board_code TEXT NOT NULL DEFAULT '',
  applicant_employee_id BIGINT NOT NULL DEFAULT 0,
  worker_id BIGINT NOT NULL DEFAULT 0,
  apply_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  reweigh_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  photo_url TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending_warehouse',
  issue_ids TEXT NOT NULL DEFAULT '',
  warehouse_id BIGINT NOT NULL DEFAULT 0,
  approved_by BIGINT NOT NULL DEFAULT 0,
  approved_at TIMESTAMPTZ,
  remark TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_process_move (
  id BIGSERIAL PRIMARY KEY,
  board_id BIGINT NOT NULL,
  board_code TEXT NOT NULL DEFAULT '',
  trace_code TEXT NOT NULL DEFAULT '',
  from_process_id BIGINT NOT NULL DEFAULT 0,
  from_step_id BIGINT NOT NULL DEFAULT 0,
  to_process_id BIGINT,
  to_step_id BIGINT,
  to_worker_id BIGINT NOT NULL DEFAULT 0,
  kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  move_kind TEXT NOT NULL DEFAULT 'next',
  issue_ids TEXT NOT NULL DEFAULT '',
  created_by BIGINT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_process_move_alloc (
  id BIGSERIAL PRIMARY KEY,
  move_id BIGINT NOT NULL,
  issue_id BIGINT NOT NULL,
  kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_board_process_yield (
  id BIGSERIAL PRIMARY KEY,
  board_id BIGINT NOT NULL,
  board_code TEXT NOT NULL DEFAULT '',
  trace_code TEXT NOT NULL DEFAULT '',
  process_id BIGINT NOT NULL,
  input_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  output_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  loss_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  loss_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (board_id, process_id)
);

CREATE TABLE IF NOT EXISTS pd_trace_process_yield (
  id BIGSERIAL PRIMARY KEY,
  trace_code TEXT NOT NULL,
  process_id BIGINT NOT NULL,
  input_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  output_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  loss_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  loss_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  board_count INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (trace_code, process_id)
);

CREATE TABLE IF NOT EXISTS pd_flow_event (
  id BIGSERIAL PRIMARY KEY,
  source_type TEXT NOT NULL,
  source_id INTEGER NOT NULL,
  from_step_id INTEGER,
  to_step_id INTEGER,
  trigger_action TEXT NOT NULL,
  trace_id TEXT,
  status TEXT NOT NULL DEFAULT 'ok',
  error TEXT,
  payload_json TEXT,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_piecework_summary (
  id BIGSERIAL PRIMARY KEY,
  worker_id INTEGER NOT NULL,
  process_id INTEGER NOT NULL,
  biz_date TEXT NOT NULL,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  weight DOUBLE PRECISION,
  amount DOUBLE PRECISION NOT NULL DEFAULT 0,
  source_report_ids TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_dispatch (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  work_order_id INTEGER NOT NULL,
  dispatch_type TEXT NOT NULL DEFAULT 'normal',
  worker_id INTEGER,
  team_id INTEGER,
  plan_qty DOUBLE PRECISION,
  status TEXT NOT NULL DEFAULT 'dispatched',
  dispatched_at TEXT,
  created_by INTEGER,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_report_work (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  dispatch_id INTEGER,
  work_order_id INTEGER,
  process_id INTEGER NOT NULL,
  worker_id INTEGER NOT NULL,
  report_type TEXT NOT NULL DEFAULT 'output',
  qty DOUBLE PRECISION NOT NULL,
  weight DOUBLE PRECISION,
  qty_net DOUBLE PRECISION,
  deduct_impurity DOUBLE PRECISION NOT NULL DEFAULT 0,
  deduct_water DOUBLE PRECISION NOT NULL DEFAULT 0,
  qc_result TEXT,
  status TEXT NOT NULL DEFAULT 'submitted',
  reported_at TEXT NOT NULL,
  scan_code TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  FOREIGN KEY(process_id) REFERENCES pd_process(id)
);

CREATE TABLE IF NOT EXISTS pd_piece_issue_line (
  id BIGSERIAL PRIMARY KEY,
  sheet_id INTEGER NOT NULL,
  seq_no INTEGER NOT NULL DEFAULT 1,
  employee_id INTEGER,
  employee_name TEXT,
  process_id INTEGER,
  process_name TEXT,
  process_kind TEXT DEFAULT 'piece',
  unit_price DOUBLE PRECISION DEFAULT 0,
  qty DOUBLE PRECISION DEFAULT 0,
  reject_qty DOUBLE PRECISION DEFAULT 0,
  qty_total DOUBLE PRECISION DEFAULT 0,
  amount DOUBLE PRECISION DEFAULT 0,
  remark TEXT
);

CREATE TABLE IF NOT EXISTS pd_piece_issue_sheet (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  biz_date TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'draft',
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_process_return (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  board_code TEXT NOT NULL,
  process_id INTEGER,
  step_id INTEGER,
  warehouse_id INTEGER NOT NULL,
  return_weight DOUBLE PRECISION NOT NULL DEFAULT 0,
  reason TEXT,
  status TEXT NOT NULL DEFAULT 'draft',
  applicant_user_id INTEGER,
  foreman_user_id INTEGER,
  warehouse_user_id INTEGER,
  current_assignee_user_id INTEGER,
  report_work_id INTEGER,
  stock_txn_id INTEGER,
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  posted_at TEXT,
  is_deleted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pd_process_return_log (
  id BIGSERIAL PRIMARY KEY,
  return_id INTEGER NOT NULL,
  action TEXT NOT NULL,
  from_user_id INTEGER,
  to_user_id INTEGER,
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_qc_order (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  qc_type TEXT NOT NULL DEFAULT 'process',
  source_doc_type TEXT,
  source_doc_id INTEGER,
  product_id INTEGER,
  process_id INTEGER,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  result TEXT,
  status TEXT NOT NULL DEFAULT 'draft',
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_rework_order (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  source_qc_id INTEGER,
  task_id INTEGER,
  process_id INTEGER,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'draft',
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_scrap_record (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  task_id INTEGER,
  process_id INTEGER,
  product_id INTEGER NOT NULL,
  qty DOUBLE PRECISION NOT NULL DEFAULT 0,
  weight DOUBLE PRECISION,
  disposition TEXT,
  status TEXT NOT NULL DEFAULT 'draft',
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pd_shift (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL,
  workshop_dept_id INTEGER,
  biz_date TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'open',
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_pd_shift_workshop_date
  ON pd_shift ((COALESCE(workshop_dept_id,0)), (left(biz_date, 10)));

CREATE TABLE IF NOT EXISTS pd_shift_member (
  id BIGSERIAL PRIMARY KEY,
  shift_id INTEGER NOT NULL,
  employee_id INTEGER NOT NULL,
  process_id INTEGER NOT NULL DEFAULT 0,
  UNIQUE(shift_id, employee_id, process_id)
);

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

CREATE TABLE IF NOT EXISTS pur_trace_batch_code (
  id BIGSERIAL PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  biz_date TEXT NOT NULL,
  seq_no INTEGER NOT NULL,
  lot_no TEXT NOT NULL DEFAULT '01',
  status TEXT NOT NULL DEFAULT 'available',
  weigh_ticket_id INTEGER,
  first_weigh_ticket_id INTEGER,
  farmer_id INTEGER,
  supplier_id BIGINT,
  product_id INTEGER,
  variety TEXT,
  ended_at TEXT,
  ended_by INTEGER,
  created_at TEXT NOT NULL DEFAULT NOW(),
  used_at TEXT
);

CREATE TABLE IF NOT EXISTS pur_trace_lot (
  id BIGSERIAL PRIMARY KEY,
  trace_code TEXT NOT NULL,
  biz_date TEXT NOT NULL,
  batch_no TEXT NOT NULL,
  farmer_id INTEGER NOT NULL,
  grade TEXT,
  arrival_id INTEGER,
  weigh_ticket_id INTEGER,
  channel TEXT,
  source_type TEXT,
  net_weight DOUBLE PRECISION NOT NULL DEFAULT 0,
  payload_canonical TEXT NOT NULL,
  signature TEXT NOT NULL,
  algo TEXT NOT NULL DEFAULT 'HmacSHA256_v1',
  replaces_trace_code TEXT,
  status TEXT NOT NULL DEFAULT 'open',
  created_at TEXT NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pur_weigh_ticket (
  id BIGSERIAL PRIMARY KEY,
  doc_no TEXT NOT NULL UNIQUE,
  farmer_id INTEGER,
  supplier_id BIGINT,
  idempotency_key TEXT,
  channel TEXT NOT NULL DEFAULT 'internal',
  ticket_template TEXT,
  product_id INTEGER NOT NULL DEFAULT 1,
  variety TEXT,
  gross_weight DOUBLE PRECISION NOT NULL DEFAULT 0,
  deduct_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  deduct_weight DOUBLE PRECISION NOT NULL DEFAULT 0,
  net_weight DOUBLE PRECISION NOT NULL DEFAULT 0,
  qc_result TEXT,
  status TEXT NOT NULL DEFAULT 'draft',
  trace_code TEXT,
  origin TEXT,
  biz_date TEXT NOT NULL,
  source_type TEXT NOT NULL DEFAULT 'self',
  image_url TEXT,
  board_code TEXT,
  warehouse_id INTEGER,
  plate_no TEXT,
  freight_fee DOUBLE PRECISION NOT NULL DEFAULT 0,
  loading_fee DOUBLE PRECISION NOT NULL DEFAULT 0,
  weigh_fee DOUBLE PRECISION NOT NULL DEFAULT 0,
  unit_price DOUBLE PRECISION NOT NULL DEFAULT 0,
  confirmed_at TEXT,
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pur_weigh_variety (
  id BIGSERIAL PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  sort_no INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'active',
  default_product_id INTEGER,
  remark TEXT,
  created_at TEXT NOT NULL DEFAULT NOW(),
  updated_at TEXT NOT NULL DEFAULT NOW(),
  is_deleted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS pd_station_flow_log (
  id BIGSERIAL PRIMARY KEY,
  event_type TEXT NOT NULL,
  biz_date TEXT NOT NULL DEFAULT '',
  board_id BIGINT NOT NULL DEFAULT 0,
  board_code TEXT NOT NULL DEFAULT '',
  trace_code TEXT NOT NULL DEFAULT '',
  process_id BIGINT NOT NULL DEFAULT 0,
  step_id BIGINT NOT NULL DEFAULT 0,
  process_name TEXT NOT NULL DEFAULT '',
  worker_id BIGINT NOT NULL DEFAULT 0,
  worker_name TEXT NOT NULL DEFAULT '',
  badge_code TEXT NOT NULL DEFAULT '',
  actor_user_id BIGINT NOT NULL DEFAULT 0,
  operator_employee_id BIGINT NOT NULL DEFAULT 0,
  kg DOUBLE PRECISION NOT NULL DEFAULT 0,
  pay_mode TEXT NOT NULL DEFAULT 'none',
  emp_type TEXT NOT NULL DEFAULT '',
  rate DOUBLE PRECISION NOT NULL DEFAULT 0,
  amount DOUBLE PRECISION NOT NULL DEFAULT 0,
  ref_type TEXT NOT NULL DEFAULT '',
  ref_id BIGINT NOT NULL DEFAULT 0,
  before_json TEXT,
  after_json TEXT,
  remark TEXT,
  payload_json TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS destroy_reason TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS destroyed_at TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS destroyed_by INTEGER;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS farmer_id INTEGER;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS trace_code TEXT NOT NULL DEFAULT '';

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS origin TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS receive_date TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS source_type TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS image_url TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_process ADD COLUMN IF NOT EXISTS pay_mode TEXT NOT NULL DEFAULT 'none';

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS wage_settled_kg DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS input_weight DOUBLE PRECISION;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS loss DOUBLE PRECISION;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS output_weight DOUBLE PRECISION;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS pay_evidence_url TEXT;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS transfer_no TEXT;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS utilization DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS bag_qty DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS input_weight DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS loss DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS operator_employee_id INTEGER;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS output_weight DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS process_qc_result TEXT;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS utilization DOUBLE PRECISION;

ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS checkpoint_bind_warehouse INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS tool_names TEXT;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS input_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS aux_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS output_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS byproduct_type TEXT;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS sku_change INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_return INTEGER NOT NULL DEFAULT 1;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_scrap INTEGER NOT NULL DEFAULT 1;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS default_exit TEXT NOT NULL DEFAULT 'next';

ALTER TABLE pd_scrap_record ADD COLUMN IF NOT EXISTS scrap_type TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS reserved_at TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS reserved_by INTEGER;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS farmer_id INTEGER;
ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS supplier_id BIGINT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS product_id INTEGER;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS variety TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS first_weigh_ticket_id INTEGER;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS ended_at TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS ended_by INTEGER;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS arrival_id INTEGER;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS bag_qty DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS batch_no TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS cold_store_type TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS confirmed_at TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS confirmed_by INTEGER;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS confirmed_snapshot_json TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS freight_fee DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS grade TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS loading_fee DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS ocr_draft_json TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS party_mobile TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS party_name TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS pass_rate DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS plate_no TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS purchase_completed_at TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS receive_address TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS receive_kind TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS reject_weight DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS settle_amount DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS unit_price DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS weigh_fee DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS weighbridge_id INTEGER;
ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS supplier_id BIGINT;
ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS idempotency_key TEXT;

-- Columns and indexes added after the base tables.

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_board ON pd_process_issue (board_id, process_id, status);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_worker ON pd_process_issue (worker_id, status);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_biz ON pd_process_issue (biz_status, worker_id);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_issuer ON pd_process_issue (issued_by_employee_id, created_at);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_trace_proc ON pd_process_issue (trace_code, process_id, worker_id, status);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_source ON pd_process_issue (source, created_at);

CREATE INDEX IF NOT EXISTS idx_pd_process_stock_in_status ON pd_process_stock_in (status, created_at);

CREATE INDEX IF NOT EXISTS idx_pd_process_stock_in_trace ON pd_process_stock_in (trace_code, process_id);

CREATE INDEX IF NOT EXISTS idx_pd_process_stock_in_applicant ON pd_process_stock_in (applicant_employee_id, created_at);

CREATE INDEX IF NOT EXISTS idx_pd_process_move_board ON pd_process_move (board_id, created_at);

CREATE INDEX IF NOT EXISTS idx_pd_process_move_alloc_move ON pd_process_move_alloc (move_id);

CREATE INDEX IF NOT EXISTS idx_pd_board_process_yield_trace ON pd_board_process_yield (trace_code, process_id);

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS destroy_reason TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS destroyed_at TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS destroyed_by INTEGER;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS farmer_id INTEGER;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS trace_code TEXT NOT NULL DEFAULT '';

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS origin TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS receive_date TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS source_type TEXT;

ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS image_url TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_process ADD COLUMN IF NOT EXISTS pay_mode TEXT NOT NULL DEFAULT 'none';

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS wage_settled_kg DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS input_weight DOUBLE PRECISION;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS loss DOUBLE PRECISION;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS output_weight DOUBLE PRECISION;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS pay_evidence_url TEXT;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS transfer_no TEXT;

ALTER TABLE pd_piecework_summary ADD COLUMN IF NOT EXISTS utilization DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS bag_qty DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS input_weight DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS loss DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS operator_employee_id INTEGER;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS output_weight DOUBLE PRECISION;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS process_qc_result TEXT;

ALTER TABLE pd_report_work ADD COLUMN IF NOT EXISTS utilization DOUBLE PRECISION;

ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS checkpoint_bind_warehouse INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS tool_names TEXT;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS input_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS aux_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS output_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS byproduct_type TEXT;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS sku_change INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_return INTEGER NOT NULL DEFAULT 1;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_scrap INTEGER NOT NULL DEFAULT 1;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS default_exit TEXT NOT NULL DEFAULT 'next';

ALTER TABLE pd_scrap_record ADD COLUMN IF NOT EXISTS scrap_type TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS reserved_at TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS reserved_by INTEGER;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS farmer_id INTEGER;
ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS supplier_id BIGINT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS product_id INTEGER;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS variety TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS first_weigh_ticket_id INTEGER;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS ended_at TEXT;

ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS ended_by INTEGER;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS arrival_id INTEGER;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS bag_qty DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS batch_no TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS cold_store_type TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS confirmed_at TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS confirmed_by INTEGER;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS confirmed_snapshot_json TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS freight_fee DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS grade TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS loading_fee DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS ocr_draft_json TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS party_mobile TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS party_name TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS pass_rate DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS plate_no TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS purchase_completed_at TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS receive_address TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS receive_kind TEXT;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS reject_weight DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS settle_amount DOUBLE PRECISION DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS unit_price DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS weigh_fee DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS weighbridge_id INTEGER;
ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS supplier_id BIGINT;
ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS idempotency_key TEXT;

ALTER TABLE pd_work_team DROP CONSTRAINT IF EXISTS pd_work_team_workshop_id_fkey;

ALTER TABLE pd_work_team DROP CONSTRAINT IF EXISTS pd_work_team_workshop_id_code_key;

ALTER TABLE pd_work_team DROP COLUMN IF EXISTS workshop_id;

ALTER TABLE pd_work_team ALTER COLUMN dept_id SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS pd_work_team_dept_id_code_key ON pd_work_team(dept_id, code);

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS biz_status TEXT NOT NULL DEFAULT 'open';

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS issued_by_employee_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS work_done_at TIMESTAMPTZ;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS work_done_by BIGINT NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS pending_return_kg DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS pending_reweigh_kg DOUBLE PRECISION NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS pending_photo_url TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS pending_return_by BIGINT NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS pending_remark TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS from_location_type TEXT NOT NULL DEFAULT '';

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS from_process_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS to_process_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS warehouse_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE pd_process_issue ADD COLUMN IF NOT EXISTS assigned_board_code TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_from_proc
  ON pd_process_issue (trace_code, from_process_id, status);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_to_proc
  ON pd_process_issue (trace_code, to_process_id, status);

CREATE INDEX IF NOT EXISTS idx_pd_process_issue_biz_pending
  ON pd_process_issue (biz_status, created_at);

CREATE INDEX IF NOT EXISTS idx_pd_station_flow_biz_date ON pd_station_flow_log (biz_date, id DESC);

CREATE INDEX IF NOT EXISTS idx_pd_station_flow_board ON pd_station_flow_log (board_code, id DESC);

CREATE INDEX IF NOT EXISTS idx_pd_station_flow_worker ON pd_station_flow_log (worker_id, biz_date);

CREATE UNIQUE INDEX IF NOT EXISTS uq_pur_trace_lot_weigh_ticket
  ON pur_trace_lot (weigh_ticket_id)
  WHERE weigh_ticket_id IS NOT NULL AND weigh_ticket_id > 0;

CREATE TABLE IF NOT EXISTS int_outbox (
  id BIGSERIAL PRIMARY KEY,
  kind TEXT NOT NULL,
  idempotency_key TEXT NOT NULL UNIQUE,
  payload_json TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  attempts INTEGER NOT NULL DEFAULT 0,
  next_retry_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_error TEXT NOT NULL DEFAULT '',
  remote_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_int_outbox_due ON int_outbox (status, next_retry_at);
