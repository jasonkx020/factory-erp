<script setup lang="ts">

import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  productionApi,
  productApi,
  hrApi,
  PROCESS_TYPE_OPTIONS,
  PROCESS_PAY_MODE_OPTIONS,
  STATUS_ACTIVE_OPTIONS,
  STATION_FLOW_EVENT_OPTIONS,
  formOptionLabel,
  empTypeLabel,
  QC_TYPE_OPTIONS,
  CONSIGNMENT_PROGRESS_OPTIONS,
} from '@erp/shared'
import {
  ProductSelect,
  ProcessSelect,
  WorkshopSelect,
  RoutingSelect,
  ProdTaskSelect,
  DispatchSelect,
  SupplierSelect,
  CustomerSelect,
  EmployeeSelect,
  RoleSelect,
  WarehouseSelect,
  EnumSelect,
} from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { useCarrierCodeLabel } from '../../../composables/useCarrierCodeLabel'
import { PRODUCTION_TITLE_MAP } from './hubMeta'
import {
  statusTagType,
  docStatusLabel,
  shiftStatusLabel,
  shiftStatusTagType,
  traceStepStatusLabel,
  traceStepStatusType,
} from './hubDocHelpers'
import './productionSectionStyles.css'

import type { HubRow as Row } from './hubMeta'

const props = defineProps<{ section: string }>()

const { codeLabel, ensureLoaded: ensureCarrierLabel } = useCarrierCodeLabel()

const processCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'code', label: '编码' },
  { prop: 'process_type_label', label: '类型' },
  { prop: 'pay_mode_label', label: '计费' },
  { prop: 'status_label', label: '状态' },
]
const shiftCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '班次号', primary: true },
  { prop: 'biz_date', label: '日期' },
  { prop: 'workshop_name', label: '车间' },
  { prop: 'member_count', label: '人数' },
  { prop: 'status_label', label: '状态' },
]
const shiftMemberCols: MobileCardColumn[] = [
  { prop: 'employee_name', label: '员工', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'badge_code', label: '工牌' },
  { prop: 'process_label', label: '工序' },
]
const taskCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'status_label', label: '状态' },
  { prop: 'plan_qty', label: '计划' },
  { prop: 'completed_qty', label: '完工' },
  { prop: 'progress_pct', label: '进度%' },
  { prop: 'created_at', label: '创建时间' },
]
const dispatchCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'task_id', label: '任务' },
  { prop: 'process_name', label: '工序' },
  { prop: 'worker_name', label: '工人' },
  { prop: 'qty', label: '数量' },
  { prop: 'status_label', label: '状态' },
]
const pieceworkCols: MobileCardColumn[] = [
  { prop: 'id', label: 'ID', primary: true },
  { prop: 'worker_name', label: '工人' },
  { prop: 'process_name', label: '工序' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'qty', label: '产量' },
  { prop: 'amount', label: '金额' },
]
const stationFlowCols: MobileCardColumn[] = [
  { prop: 'created_at', label: '时间', primary: true },
  { prop: 'event_type_label', label: '类型' },
  { prop: 'board_code', label: '板码' },
  { prop: 'process_name', label: '工序' },
  { prop: 'worker_name', label: '工人' },
  { prop: 'emp_type', label: '工种' },
  { prop: 'kg', label: 'kg' },
  { prop: 'amount', label: '金额' },
]
const bomCols: MobileCardColumn[] = [
  { prop: 'code', label: '编码', primary: true },
  { prop: 'name', label: '名称' },
  { prop: 'product_id', label: '成品' },
  { prop: 'version_no', label: '版本' },
  { prop: 'status', label: '状态' },
]
const mrpCols: MobileCardColumn[] = [
  { prop: 'run_no', label: '运算号', primary: true },
  { prop: 'run_at', label: '时间' },
  { prop: 'status', label: '状态' },
]
const reqCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'status', label: '状态' },
]
const workbenchCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'status_label', label: '状态' },
  { prop: 'created_at', label: '创建' },
]
const wipCols: MobileCardColumn[] = [
  { prop: 'step_name', label: '步骤', primary: true },
  { prop: 'seq_no', label: '序' },
  { prop: 'step_code', label: '步骤码' },
  { prop: 'process_name', label: '工序' },
  { prop: 'board_count', label: '板数' },
  { prop: 'available_kg', label: '可领 kg' },
  { prop: 'occupied_kg', label: '领取未完 kg' },
  { prop: 'wip_weight', label: '在制重量 kg' },
  { prop: 'stock_kg', label: '在仓 kg' },
  { prop: 'stock_box_count', label: '在仓板数' },
]
const wipBoxCols: MobileCardColumn[] = [
  { prop: 'code', label: '板码', primary: true },
  { prop: 'product_name', label: '产品' },
  { prop: 'available_kg', label: '可领 kg' },
  { prop: 'occupied_kg', label: '领取未完 kg' },
  { prop: 'trace_code', label: '溯源' },
  { prop: 'status', label: '状态' },
]
const yieldTraceCols: MobileCardColumn[] = [
  { prop: 'process_name', label: '工序', primary: true },
  { prop: 'trace_code', label: '溯源' },
  { prop: 'board_count', label: '板数' },
  { prop: 'input_kg', label: '投料 kg' },
  { prop: 'output_kg', label: '完工 kg' },
  { prop: 'loss_kg', label: '扣损 kg' },
  { prop: 'loss_rate', label: '扣损率' },
]
const progressCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '任务单', primary: true },
  { prop: 'status', label: '状态' },
  { prop: 'plan_qty', label: '计划' },
  { prop: 'completed_qty', label: '完成' },
  { prop: 'progress_pct', label: '进度%' },
  { prop: 'created_at', label: '创建' },
]
const mergeCols: MobileCardColumn[] = [
  { prop: 'merge_no', label: '整合号', primary: true },
  { prop: 'title', label: '标题' },
  { prop: 'status', label: '状态' },
  { prop: 'result_task_id', label: '结果任务' },
]
const drawingCols: MobileCardColumn[] = [
  { prop: 'drawing_code', label: '编码', primary: true },
  { prop: 'drawing_name', label: '名称' },
  { prop: 'task_id', label: '任务' },
  { prop: 'file_url', label: '文件' },
]
const qcCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'qc_type', label: '类型' },
  { prop: 'result', label: '结果' },
  { prop: 'status', label: '状态' },
]
const reworkCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'process_id', label: '工序' },
  { prop: 'qty', label: '数量' },
  { prop: 'status', label: '状态' },
]
const scrapCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'product_id', label: '料号' },
  { prop: 'qty', label: '数量' },
  { prop: 'scrap_type', label: '类型' },
  { prop: 'status', label: '状态' },
]
const processReturnCols = computed<MobileCardColumn[]>(() => [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'board_code', label: codeLabel.value },
  { prop: 'return_weight', label: '退回kg' },
  { prop: 'reason', label: '原因' },
  { prop: 'status', label: '状态' },
])
const outsourceCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'supplier_id', label: '供应商' },
  { prop: 'qty', label: '数量' },
  { prop: 'received_qty', label: '收回' },
  { prop: 'status', label: '状态' },
]
const consignmentCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'customer_id', label: '客户' },
  { prop: 'qty', label: '数量' },
  { prop: 'progress', label: '进度' },
  { prop: 'status', label: '状态' },
]
const costHideCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'role_id', label: '角色' },
  { prop: 'field_scope', label: '字段范围' },
  { prop: 'is_enabled', label: '启用' },
]

const route = useRoute()
const TITLE_MAP: Record<string, string> = {
  processes: '工序定义',
  'process-mgmt': '工序定义',
  routings: '工艺流程',
  shifts: '产线班次',
  tasks: '生产任务单',
  'multi-products': '一单多商品',
  dispatches: '例外派岗',
  flex: '灵活派发工单',
  reports: '工序流水',
  'process-reports': '工序流水',
  piecework: '产量日结',
  issues: '领料台账',
  'piece-issue': '计件领料表',
  boms: '自动BOM',
  mrp: 'MRP物料分析',
  requisitions: '联动式领料',
  workbench: '车间工作台',
  'process-wip': '工序在制',
  'trace-production': '溯源生产',
  'process-yield': '工序扣损',
  outsources: '委外加工',
  consignments: '受托加工',
  'cost-hide': '成本隐藏',
  progress: '进度跟踪',
  merges: '多单整合',
  drawings: '图纸分发',
  qc: '质检管理',
  reworks: '返修单',
  scraps: '废料管理',
  'process-returns': '退库（未用完还仓）',
}

const active = computed(() => String(props.section || route.params.section || 'processes'))
const title = computed(() => TITLE_MAP[active.value] || '生产管理')
const useCustomHead = computed(() =>
  ['shifts', 'tasks', 'dispatches', 'flex', 'workbench', 'process-wip', 'trace-production'].includes(active.value),
)
const embedRoutings = computed(() => active.value === 'routings')
const embedPieceIssue = computed(() => active.value === 'piece-issue')

/** 默认 false：现场录入仅 App；例外派岗创建受此开关影响 */
const fieldInputOnAdmin = import.meta.env.VITE_FIELD_INPUT_ON_ADMIN === 'true'

const loading = ref(false)
const list = ref<Row[]>([])
const detail = ref<Row | null>(null)
const taskFlowSteps = ref<Row[]>([])
const taskDetailDrawer = ref(false)

const isTaskDetail = computed(() => Array.isArray(detail.value?.items))
const taskItems = computed(() => ((detail.value?.items as Row[]) || []))
const taskPlanTotal = computed(() =>
  taskItems.value.reduce((s, it) => s + Number(it.plan_qty ?? it.qty ?? 0), 0),
)
const taskDoneTotal = computed(() =>
  taskItems.value.reduce((s, it) => s + Number(it.completed_qty ?? 0), 0),
)
const taskProgressPct = computed(() => {
  const plan = taskPlanTotal.value
  if (plan <= 0) return 0
  return Math.min(100, Math.round((taskDoneTotal.value / plan) * 1000) / 10)
})

function productLabel(pid: number) {
  const p = products.value.find((x) => Number(x.id) === pid)
  return p ? String(p.name || p.code || pid) : String(pid)
}

function itemProgress(it: Row) {
  const plan = Number(it.plan_qty ?? it.qty ?? 0)
  const done = Number(it.completed_qty ?? 0)
  if (plan <= 0) return Number(it.progress_pct ?? 0)
  return Math.min(100, Math.round((done / plan) * 1000) / 10)
}

const products = ref<Row[]>([])
const processes = ref<Row[]>([])
const workers = ref<Row[]>([])
const overview = ref<Row | null>(null)
const shiftDetail = ref<Row | null>(null)
const wipProductId = ref<number | null>(null)
const wipSummary = ref<Row | null>(null)
const wipDrawer = ref(false)
const wipBoxes = ref<Row[]>([])
const wipDrawerTitle = ref('')
const yieldTraceCode = ref('')
const traceProdFilter = ref('')
const traceProdWip = ref<Row | null>(null)
const traceProdReport = ref<Row | null>(null)
const traceProdCode = ref('')
const traceProdBusy = ref(false)

function localToday() {
  const d = new Date()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

function addDays(iso: string, n: number) {
  const d = new Date(`${iso}T00:00:00`)
  d.setDate(d.getDate() + n)
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

type ShiftPerson = {
  employee_id: number
  employee_name: string
  emp_no: string
  badge_code: string
  emp_type: string
  process_ids: number[]
  process_label: string
  member_ids: number[]
}

function groupShiftPeople(members: Row[]): ShiftPerson[] {
  const map = new Map<number, ShiftPerson>()
  for (const m of members) {
    const eid = Number(m.employee_id || 0)
    if (!eid) continue
    let row = map.get(eid)
    if (!row) {
      row = {
        employee_id: eid,
        employee_name: String(m.employee_name || m.name || ''),
        emp_no: String(m.emp_no || ''),
        badge_code: String(m.badge_code || ''),
        emp_type: String(m.emp_type || ''),
        process_ids: [],
        process_label: '',
        member_ids: [],
      }
      map.set(eid, row)
    }
    row.member_ids.push(Number(m.id || 0))
    row.process_ids.push(Number(m.process_id || 0))
  }
  return [...map.values()].map((p) => {
    const ids = [...new Set(p.process_ids)]
    const all = ids.includes(0)
    return {
      ...p,
      process_ids: all ? [0] : ids.filter((x) => x > 0),
      process_label: all ? '全工序' : ids.map((id) => processName(id)).join('、') || '—',
    }
  })
}

const shiftMembers = computed(() => groupShiftPeople((shiftDetail.value?.members as Row[]) || []))
const shiftForm = reactive({
  workshop_dept_id: null as number | null,
  remark: '产线开工',
  dateMode: 'today' as 'today' | 'dates' | 'range',
  biz_dates: [] as string[],
  dateRange: [] as string[],
  reuse_members: true,
})
const shiftReusePreview = ref<Row | null>(null)
const shiftReuseIds = ref<number[]>([])
const reuseTableRef = ref<{ toggleAllSelection?: () => void; clearSelection?: () => void } | null>(null)
const shiftAutoDlg = ref(false)
const shiftAutoForm = reactive({
  workshop_dept_id: null as number | null,
  enabled: false,
  date_from: '',
  date_to: '',
  dates: [] as string[],
  reuse_members: true,
  remark: '自动开工',
})
const shiftKeyword = ref('')
const shiftWorkshopFilter = ref<number | null>(null)
const shiftStatusFilter = ref('')
const shiftIncludeHistory = ref(false)
const shiftCreateDlg = ref(false)
const shiftDrawer = ref(false)
const shiftApiStats = ref({ today_open: 0, planned: 0, today_closed: 0, today_members: 0 })
const shiftPickIds = ref<number[]>([])
const shiftPickProcessIds = ref<number[]>([0])
const shiftPickKeyword = ref('')
const shiftSyncFuture = ref(true)
const shiftProcessEdit = reactive({ employee_id: 0, process_ids: [0] as number[] })

const shiftFiltered = computed(() => {
  const kw = shiftKeyword.value.trim().toLowerCase()
  const ws = shiftWorkshopFilter.value
  const st = shiftStatusFilter.value
  return list.value
    .filter((r) => {
      if (ws && Number(r.workshop_dept_id) !== ws) return false
      if (st && String(r.status) !== st) return false
      if (kw) {
        const no = String(r.doc_no || '').toLowerCase()
        const shop = String(r.workshop_name || '').toLowerCase()
        const remark = String(r.remark || '').toLowerCase()
        const date = String(r.biz_date || '').toLowerCase()
        if (!no.includes(kw) && !shop.includes(kw) && !remark.includes(kw) && !date.includes(kw)) return false
      }
      return true
    })
    .map((r) => ({ ...r, status_label: shiftStatusLabel(r.status) }))
})

const shiftStats = computed(() => shiftApiStats.value)
const shiftEditable = computed(() => {
  const st = String(shiftDetail.value?.status || '')
  const date = String(shiftDetail.value?.biz_date || '').slice(0, 10)
  const today = localToday()
  return (st === 'open' && date === today) || (st === 'planned' && date > today)
})
const shiftOpen = computed(() => String(shiftDetail.value?.status) === 'open' && String(shiftDetail.value?.biz_date || '').slice(0, 10) === localToday())
const reusePeople = computed(() => groupShiftPeople((shiftReusePreview.value?.members as Row[]) || []))
const assignedIds = computed(() => new Set(shiftMembers.value.map((m) => m.employee_id)))
const candidateWorkers = computed(() => {
  const ws = Number(shiftDetail.value?.workshop_dept_id || 0)
  const kw = shiftPickKeyword.value.trim().toLowerCase()
  return workers.value.filter((w) => {
    if (String(w.status || '') !== 'active') return false
    const typ = String(w.emp_type || '').toLowerCase()
    if (typ && !['piece', 'fixed', 'temp'].includes(typ)) return false
    if (ws && Number(w.dept_id || 0) && Number(w.dept_id) !== ws) return false
    if (assignedIds.value.has(Number(w.id))) return false
    if (!kw) return true
    const blob = `${w.name || ''} ${w.emp_no || ''} ${w.badge_code || ''}`.toLowerCase()
    return blob.includes(kw)
  })
})

function shiftRowClass({ row }: { row: Row }) {
  return shiftDetail.value && Number(row.id) === Number(shiftDetail.value.id) ? 'is-current-shift' : ''
}

function processName(id: unknown) {
  const n = Number(id || 0)
  if (!n) return '—'
  const p = processes.value.find((x) => Number(x.id) === n)
  return p ? String(p.name || p.code || n) : `#${n}`
}
function workerName(id: unknown) {
  const n = Number(id || 0)
  if (!n) return '—'
  const w = workers.value.find((x) => Number(x.id) === n)
  return w ? String(w.name || w.emp_no || n) : `#${n}`
}

const taskKeyword = ref('')
const taskStatusFilter = ref('')
const taskCreateDlg = ref(false)
const dispatchKeyword = ref('')
const dispatchStatusFilter = ref('')
const dispatchCreateDlg = ref(false)

const taskFiltered = computed(() => {
  const kw = taskKeyword.value.trim().toLowerCase()
  const st = taskStatusFilter.value
  return list.value
    .filter((r) => {
      if (st && String(r.status) !== st) return false
      if (kw && !String(r.doc_no || '').toLowerCase().includes(kw) && !String(r.remark || '').toLowerCase().includes(kw)) return false
      return true
    })
    .map((r) => ({ ...r, status_label: docStatusLabel(r.status) }))
})
const taskStats = computed(() => {
  const rows = list.value
  return {
    pending: rows.filter((r) => r.status === 'pending').length,
    running: rows.filter((r) => r.status === 'in_progress' || r.status === 'released').length,
    closed: rows.filter((r) => r.status === 'closed').length,
    total: rows.length,
  }
})

const dispatchFiltered = computed(() => {
  const kw = dispatchKeyword.value.trim().toLowerCase()
  const st = dispatchStatusFilter.value
  return list.value
    .filter((r) => {
      if (st && String(r.status) !== st) return false
      if (kw && !String(r.doc_no || '').toLowerCase().includes(kw)) return false
      return true
    })
    .map((r) => ({
      ...r,
      qty: r.qty ?? r.plan_qty,
      process_name: r.process_name || processName(r.process_id),
      worker_name: r.worker_name || workerName(r.worker_id),
      status_label: docStatusLabel(r.status),
    }))
})
const dispatchStats = computed(() => {
  const rows = list.value
  return {
    dispatched: rows.filter((r) => r.status === 'dispatched').length,
    reassigned: rows.filter((r) => r.status === 'reassigned').length,
    received: rows.filter((r) => r.status === 'received' || r.status === 'closed' || r.status === 'done').length,
    total: rows.length,
  }
})
const canCreateDispatch = computed(() => active.value === 'flex' || fieldInputOnAdmin)
const workbenchDisplay = computed(() =>
  list.value.map((r) => ({ ...r, status_label: docStatusLabel(r.status) })),
)

const taskForm = reactive({ product_id: 3, qty: 1000, routing_id: 1, workshop_dept_id: 0, remark: '' })
const multiLines = ref<{ product_id: number; qty: number }[]>([{ product_id: 3, qty: 100 }])
const processEditDlg = ref(false)
const processEditForm = reactive({ id: 0, code: '', name: '', process_type: 'other', pay_mode: 'none', status: 'active' })
const dispatchForm = reactive({ task_id: null as number | null, process_id: null as number | null, worker_id: null as number | null, qty: 100 })
const reqForm = reactive({ product_id: 1, qty: 100, warehouse_id: 1 })
const processForm = reactive({ code: '', name: '', process_type: 'other', pay_mode: 'none', status: 'active' })
const processDlg = ref(false)
const bomForm = reactive({ product_id: 3, name: '生产BOM', component_product_id: 1, qty: 1.2, scrap_rate: 0.05 })
const scrapForm = reactive({ product_id: 1, qty: 10, scrap_type: 'cut_defect', process_id: 1, remark: '' })
const returnForm = reactive({ board_code: '', return_weight: 30, warehouse_id: 1, reason: '提前下班' })
const returnStatusFilter = ref('')
const transferUserId = ref<number | null>(null)
const qcForm = reactive({ qc_type: 'process', product_id: 3, process_id: 1, qty: 100 })
const reworkForm = reactive({ process_id: 1, qty: 10, remark: '' })
const mergeForm = reactive({ title: '多单整合', task_ids: [] as number[] })
const drawingForm = reactive({ drawing_code: '', drawing_name: '', task_id: null as number | null, file_url: '' })
const outForm = reactive({ supplier_id: 1, process_id: 1, product_id: 3, qty: 100 })
const consForm = reactive({ customer_id: 1, product_id: 3, qty: 100, progress: '待投产' })
const hideForm = reactive({ role_id: 1, name: '隐藏成本字段' })
const pieceBizDate = ref(new Date().toISOString().slice(0, 10))
const stationFlowList = ref<Row[]>([])
const stationFlowFilter = reactive({
  biz_date: new Date().toISOString().slice(0, 10),
  board_code: '',
  event_type: '',
  worker_id: null as number | null,
  has_amount: false,
})
const issueFilter = reactive({
  trace_code: '',
  worker_id: null as number | null,
  biz_status: '',
  date_from: '',
  date_to: '',
})
const piecePreview = ref<Row>({})
const issueCols: MobileCardColumn[] = [
  { prop: 'trace_code', label: '溯源', primary: true },
  { prop: 'worker_name', label: '工人' },
  { prop: 'process_name', label: '工序' },
  { prop: 'issue_kg', label: '领取 kg' },
  { prop: 'biz_status_label', label: '状态' },
]
function issueBizStatusLabel(row: Row): string {
  const st = String(row.biz_status || '')
  const remain = Number(row.issue_kg || 0) - Number(row.returned_kg || 0) - Number(row.completed_kg || 0)
  if (st === 'issue_pending_warehouse') return '领料待审'
  if (st === 'return_pending') return '退库待审'
  if (st === 'work_done') return '已结束'
  if (st === 'issue_rejected') return '已驳回'
  if (st === 'open' && remain <= 0.0005) return '待确认结束'
  if (st === 'open') return '占用中'
  return st || '—'
}
const issueDisplay = computed(() =>
  list.value.map((r) => ({ ...r, biz_status_label: issueBizStatusLabel(r) })),
)
const stationFlowDisplay = computed(() =>
  stationFlowList.value.map((r) => ({
    ...r,
    event_type_label: formOptionLabel(STATION_FLOW_EVENT_OPTIONS, r.event_type) || String(r.event_type || '—'),
  })),
)

async function loadMeta() {
  const [p, proc, emp] = await Promise.all([
    productApi.list(),
    productionApi.processes(),
    hrApi.employees(),
  ])
  products.value = ((p.data as { list?: Row[] })?.list) || []
  processes.value = ((proc.data as { list?: Row[] })?.list) || []
  workers.value = ((emp.data as { list?: Row[] })?.list) || []
  if (processes.value[0]) {
    const id = Number(processes.value[0].id)
    dispatchForm.process_id = id
    scrapForm.process_id = id
    qcForm.process_id = id
    reworkForm.process_id = id
    outForm.process_id = id
  }
  if (products.value[0]) {
    const pid = Number(products.value[0].id)
    taskForm.product_id = pid
    bomForm.product_id = pid
    if (multiLines.value[0]) multiLines.value[0].product_id = pid
  }
}


function addMultiLine() {
  const pid = products.value[0] ? Number(products.value[0].id) : taskForm.product_id
  multiLines.value.push({ product_id: pid, qty: 100 })
}

function removeMultiLine(idx: number) {
  if (multiLines.value.length <= 1) return
  multiLines.value.splice(idx, 1)
}

async function createMultiTask() {
  if (!multiLines.value.length) return ElMessage.warning('请至少添加一行商品')
  const first = multiLines.value[0]
  const res = await productionApi.createTask({
    product_id: first.product_id,
    qty: first.qty,
    routing_id: taskForm.routing_id,
    workshop_dept_id: taskForm.workshop_dept_id,
    remark: taskForm.remark || '一单多商品',
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  const taskId = Number((res.data as Row)?.id)
  for (let i = 1; i < multiLines.value.length; i++) {
    const line = multiLines.value[i]
    const itemRes = await productionApi.addTaskItem(taskId, { product_id: line.product_id, qty: line.qty })
    if (itemRes.code !== 1) return ElMessage.error(itemRes.msg || '添加商品行失败')
  }
  ElMessage.success(`多商品任务 ${(res.data as Row)?.doc_no}`)
  dispatchForm.task_id = taskId
  await refresh()
}

async function startTraceProductionAdmin() {
  const code = String(traceProdCode.value || '').trim()
  if (!code) return ElMessage.warning('请输入溯源码')
  traceProdBusy.value = true
  const res = await productionApi.startTraceProduction({ trace_code: code })
  traceProdBusy.value = false
  if (res.code !== 1) return ElMessage.error(res.msg || '进入生产失败')
  ElMessage.success('已进入生产')
  await loadTraceProdWip()
  await refresh()
}

async function refresh() {
  if (embedRoutings.value || embedPieceIssue.value) return
  loading.value = true
  detail.value = null
  taskDetailDrawer.value = false
  taskFlowSteps.value = []
  try {
    let res
    switch (active.value) {
      case 'shifts': {
        const qs = [
          'page_size=200',
          'page_num=1',
          ...(shiftIncludeHistory.value ? ['include_history=1'] : []),
          ...(shiftWorkshopFilter.value ? [`workshop_dept_id=${shiftWorkshopFilter.value}`] : []),
        ].join('&')
        res = await productionApi.shifts(qs)
        break
      }
      case 'tasks':
      case 'multi-products':
        res = await productionApi.listTasks()
        break
      case 'dispatches':
        res = await productionApi.listDispatches()
        break
      case 'flex':
        res = await productionApi.listFlexDispatches()
        break
      case 'reports':
      case 'process-reports':
        await loadStationFlow()
        list.value = stationFlowList.value
        return
      case 'piecework': {
        const q = pieceBizDate.value ? `biz_date=${encodeURIComponent(pieceBizDate.value)}` : undefined
        const [sum, preview] = await Promise.all([
          productionApi.pieceworkSummaries(q),
          productionApi.pieceworkDayPreview(q),
        ])
        piecePreview.value = ((preview.data as Row) || {})
        res = sum
        break
      }
      case 'issues': {
        const qs = new URLSearchParams()
        qs.set('scope', 'all')
        qs.set('page_size', '200')
        if (issueFilter.trace_code) qs.set('trace_code', issueFilter.trace_code)
        if (issueFilter.worker_id) qs.set('worker_id', String(issueFilter.worker_id))
        if (issueFilter.biz_status) qs.set('biz_status', issueFilter.biz_status)
        if (issueFilter.date_from) qs.set('date_from', issueFilter.date_from)
        if (issueFilter.date_to) qs.set('date_to', issueFilter.date_to)
        res = await productionApi.processIssues(qs.toString())
        break
      }
      case 'workbench': {
        const [ov, today] = await Promise.all([
          productionApi.workbenchOverview(),
          productionApi.workbenchToday(),
        ])
        overview.value = (ov.data as Row) || null
        list.value = ((today.data as { list?: Row[] })?.list) || []
        return
      }
      case 'process-wip': {
        const qs = wipProductId.value ? `product_id=${wipProductId.value}` : ''
        res = await productionApi.processWip(qs || undefined)
        if (res.code !== 1) return ElMessage.error(res.msg || '加载失败')
        wipSummary.value = (res.data as Row) || null
        list.value = ((res.data as { steps?: Row[] })?.steps) || []
        return
      }
      case 'trace-production': {
        const qs = [
          'page_size=200',
          'page_num=1',
          ...(traceProdFilter.value ? [`status=${encodeURIComponent(traceProdFilter.value)}`] : []),
        ].join('&')
        res = await productionApi.traceProductions(qs)
        break
      }
      default:
        res = await productionApi.listTasks()
    }
    if (res && res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res?.data as { list?: Row[] })?.list) || []
    if (active.value === 'shifts') {
      const st = (res?.data as { stats?: typeof shiftApiStats.value })?.stats
      if (st) shiftApiStats.value = { ...shiftApiStats.value, ...st }
    }
  } finally {
    loading.value = false
  }
}

function openCreateTask() {
  taskForm.remark = ''
  if (products.value[0] && !taskForm.product_id) taskForm.product_id = Number(products.value[0].id)
  taskCreateDlg.value = true
}

async function createTask() {
  if (!taskForm.product_id) return ElMessage.warning('请选择产品')
  if (!taskForm.qty) return ElMessage.warning('请填写计划量')
  const res = await productionApi.createTask({ ...taskForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`任务 ${(res.data as Row)?.doc_no}`)
  dispatchForm.task_id = Number((res.data as Row)?.id)
  taskCreateDlg.value = false
  await refresh()
  const id = Number((res.data as Row)?.id)
  if (id) await openTask(id)
}

async function closeTask(id: number) {
  const res = await productionApi.closeTask(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已关闭')
  await refresh()
}

async function openTask(id: number) {
  const res = await productionApi.getTask(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  const items = await productionApi.taskItems(id)
  const row = { ...(res.data as Row), items: (items.data as { list?: Row[] })?.list || [] }
  detail.value = row
  taskFlowSteps.value = []
  const rid = Number(row.routing_id || 0)
  if (rid > 0) {
    try {
      const fr = await productionApi.flowRules(rid)
      const data = fr.data as { steps?: Row[]; list?: Row[] } | Row[] | undefined
      if (Array.isArray(data)) {
        taskFlowSteps.value = data
      } else if (data && Array.isArray(data.steps)) {
        taskFlowSteps.value = data.steps
      } else if (data && Array.isArray(data.list)) {
        taskFlowSteps.value = data.list
      } else {
        taskFlowSteps.value = []
      }
    } catch {
      taskFlowSteps.value = []
    }
  }
  taskDetailDrawer.value = true
}

function closeTaskDetail() {
  taskDetailDrawer.value = false
}

function openCreateDispatch() {
  dispatchForm.task_id = null
  dispatchForm.process_id = processes.value[0] ? Number(processes.value[0].id) : null
  dispatchForm.worker_id = null
  dispatchForm.qty = 100
  dispatchCreateDlg.value = true
}

async function createDispatch() {
  if (!dispatchForm.task_id) return ElMessage.warning('请选择任务')
  if (!dispatchForm.process_id) return ElMessage.warning('请选择工序')
  if (!dispatchForm.worker_id) return ElMessage.warning('请选择工人')
  const apiCall = active.value === 'flex' ? productionApi.createFlexDispatch : productionApi.createDispatch
  const res = await apiCall({ ...dispatchForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`派工 ${(res.data as Row)?.doc_no}`)
  dispatchCreateDlg.value = false
  await refresh()
}

async function receiveDispatch(id: number) {
  const res = await productionApi.receiveDispatch(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已接收')
  await refresh()
}

async function daySettlePiece() {
  const res = await productionApi.daySettlePiecework({ biz_date: pieceBizDate.value })
  if (res.code !== 1) return ElMessage.error(res.msg)
  const d = (res.data || {}) as Row
  ElMessage.success(`产量日结完成：${d.settled_rows || 0} 笔 / ${d.settled_kg || 0} kg / ¥${d.settled_amount || 0}（已同步 ERP，发薪请用工资单）`)
  await refresh()
}

async function loadTraceProdWip() {
  const code = String(traceProdCode.value || '').trim()
  if (!code) return ElMessage.warning('请输入溯源码')
  traceProdBusy.value = true
  const res = await productionApi.traceProductionWip(code)
  traceProdBusy.value = false
  if (res.code !== 1) return ElMessage.error(res.msg || '加载失败')
  traceProdWip.value = (res.data as Row) || null
  traceProdReport.value = null
  if (traceProdWip.value?.ui_status === 'ended') {
    await loadTraceProdReport()
  }
}

async function loadTraceProdReport() {
  const code = String(traceProdCode.value || '').trim()
  if (!code) return
  const res = await productionApi.traceProductionReport(code)
  if (res.code !== 1) return ElMessage.error(res.msg || '报表加载失败')
  traceProdReport.value = (res.data as Row) || null
}

async function completeTraceProcessStep(processId: number) {
  const code = String(traceProdCode.value || '').trim()
  if (!code || !processId) return
  traceProdBusy.value = true
  const res = await productionApi.completeTraceProcess({ trace_code: code, process_id: processId })
  traceProdBusy.value = false
  if (res.code !== 1) return ElMessage.error(res.msg || '结束工序失败')
  const d = (res.data || {}) as Row
  if (d.auto_finalized) ElMessage.success('末道工序已结束，溯源生产已自动结案')
  else ElMessage.success('工序已结束')
  await loadTraceProdWip()
  if (traceProdWip.value?.ui_status === 'ended') await loadTraceProdReport()
  await refresh()
}

async function loadStationFlow() {
  const qs = new URLSearchParams()
  if (stationFlowFilter.biz_date) qs.set('biz_date', stationFlowFilter.biz_date)
  if (stationFlowFilter.board_code) qs.set('board_code', stationFlowFilter.board_code)
  if (stationFlowFilter.event_type) qs.set('event_type', stationFlowFilter.event_type)
  if (stationFlowFilter.worker_id) qs.set('worker_id', String(stationFlowFilter.worker_id))
  if (stationFlowFilter.has_amount) qs.set('has_amount', '1')
  const res = await productionApi.stationFlowLogs(qs.toString())
  if (res.code !== 1) {
    stationFlowList.value = []
    return
  }
  stationFlowList.value = ((res.data as { list?: Row[] })?.list) || []
}

async function openWipBoxes(stepId: number, title: string, unassigned: boolean) {
  const parts = [
    unassigned ? 'unassigned=1' : `step_id=${stepId}`,
    wipProductId.value ? `product_id=${wipProductId.value}` : '',
  ].filter(Boolean)
  const res = await productionApi.processWipBoxes(parts.join('&'))
  if (res.code !== 1) return ElMessage.error(res.msg || '加载板明细失败')
  wipBoxes.value = ((res.data as { list?: Row[] })?.list) || []
  wipDrawerTitle.value = `${title || '板明细'}（${wipBoxes.value.length}）`
  wipDrawer.value = true
}

async function createBom() {
  const res = await productionApi.createBom({ ...bomForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`BOM ${(res.data as Row)?.code}`)
  await refresh()
}

async function genBom() {
  const res = await productionApi.generateBom({ product_id: bomForm.product_id })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已自动生成BOM')
  await refresh()
}

async function runMrp() {
  const res = await productionApi.createMrpRun({})
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`MRP ${(res.data as Row)?.run_no}`)
  detail.value = (res.data as Row) || null
  await refresh()
}

async function openMrp(id: number) {
  const res = await productionApi.mrpResults(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  detail.value = (res.data as Row) || null
}

async function createReq() {
  const res = await productionApi.createRequisition({ ...reqForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('领料单已创建')
  await refresh()
}

async function postReq(id: number) {
  const res = await productionApi.postRequisition(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已过账扣料')
  await refresh()
}

async function createScrap() {
  const res = await productionApi.createScrap({ ...scrapForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('废料已登记')
  await refresh()
}

async function createProcessReturn() {
  if (!returnForm.board_code.trim()) return ElMessage.warning(`请填写${codeLabel.value}`)
  const res = await productionApi.createProcessReturn({ ...returnForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`退库单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function actProcessReturn(id: number, act: 'submit' | 'approve' | 'reject' | 'warehouse-confirm' | 'transfer') {
  let res
  if (act === 'submit') res = await productionApi.submitProcessReturn(id)
  else if (act === 'approve') res = await productionApi.approveProcessReturn(id)
  else if (act === 'reject') res = await productionApi.rejectProcessReturn(id, { remark: '驳回' })
  else if (act === 'warehouse-confirm') res = await productionApi.warehouseConfirmProcessReturn(id)
  else {
    if (!transferUserId.value) return ElMessage.warning('请填写转交用户ID')
    res = await productionApi.transferProcessReturn(id, { to_user_id: transferUserId.value })
  }
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已处理')
  await refresh()
}

async function createQc() {
  const res = await productionApi.createQcOrder({ ...qcForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检单已建')
  await refresh()
}

async function completeQc(id: number) {
  const res = await productionApi.completeQcOrder(id, { result: 'pass' })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检完成')
  await refresh()
}

async function createRework() {
  const res = await productionApi.createRework({ ...reworkForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('返修单已建')
  await refresh()
}

async function closeRework(id: number) {
  const res = await productionApi.closeRework(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已关闭')
  await refresh()
}

async function createMerge() {
  const ids = (mergeForm.task_ids || []).filter((n) => n > 0)
  if (!ids.length) return ElMessage.warning('请选择任务')
  const res = await productionApi.createTaskMerge({ title: mergeForm.title, task_ids: ids })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('整合单已建')
  await refresh()
}

async function confirmMerge(id: number) {
  const res = await productionApi.confirmTaskMerge(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已生成任务 ${(res.data as Row)?.result_task && ((res.data as Row).result_task as Row).doc_no}`)
  await refresh()
}

async function createDrawing() {
  const res = await productionApi.createDrawingLink({ ...drawingForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('图纸已挂接')
  await refresh()
}

async function createOut() {
  const res = await productionApi.createOutsource({ ...outForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('委外单已建')
  await refresh()
}

async function receiveOut(id: number) {
  const res = await productionApi.receiveOutsource(id, { qty: outForm.qty })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已收回')
  await refresh()
}

async function createCons() {
  const res = await productionApi.createConsignment({ ...consForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('受托单已建')
  await refresh()
}

async function updateConsProgress(id: number) {
  const res = await productionApi.consignmentProgress(id, { progress: consForm.progress, status: 'in_progress' })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('进度已更新')
  await refresh()
}

async function createHide() {
  const res = await productionApi.createCostHidePolicy({ ...hideForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('策略已保存')
  await refresh()
}

function disablePastDate(d: Date) {
  const t = new Date()
  t.setHours(0, 0, 0, 0)
  return d.getTime() < t.getTime()
}

function shiftDatesFromForm(): string[] {
  const today = localToday()
  if (shiftForm.dateMode === 'today') return [today]
  if (shiftForm.dateMode === 'dates') return (shiftForm.biz_dates || []).filter((d) => d >= today)
  const from = String(shiftForm.dateRange?.[0] || '')
  const to = String(shiftForm.dateRange?.[1] || '')
  if (!from || !to) return []
  const out: string[] = []
  let cur = from < to ? from : to
  const end = from < to ? to : from
  while (cur <= end) {
    if (cur >= today) out.push(cur)
    cur = addDays(cur, 1)
    if (out.length > 62) break
  }
  return out
}

async function loadReusePreview() {
  shiftReusePreview.value = null
  shiftReuseIds.value = []
  const ws = Number(shiftForm.workshop_dept_id || 0)
  if (!ws || !shiftForm.reuse_members) return
  const res = await productionApi.reuseShiftPreview(ws)
  if (res.code !== 1) return
  shiftReusePreview.value = (res.data as Row) || null
  shiftReuseIds.value = reusePeople.value.map((p) => p.employee_id)
  await nextTick()
  reuseTableRef.value?.clearSelection?.()
  reuseTableRef.value?.toggleAllSelection?.()
}

function openCreateShift() {
  shiftForm.workshop_dept_id = shiftWorkshopFilter.value
  shiftForm.remark = '产线开工'
  shiftForm.dateMode = 'today'
  shiftForm.biz_dates = [localToday()]
  shiftForm.dateRange = [localToday(), localToday()]
  shiftForm.reuse_members = true
  shiftCreateDlg.value = true
  void loadReusePreview()
}

async function createShift() {
  if (!shiftForm.workshop_dept_id) return ElMessage.warning('请选择车间')
  const dates = shiftDatesFromForm()
  if (!dates.length) return ElMessage.warning('请选择今天或之后的日期')
  const res = await productionApi.createShift({
    workshop_dept_id: shiftForm.workshop_dept_id,
    remark: shiftForm.remark,
    biz_dates: dates,
    reuse_members: shiftForm.reuse_members,
    reuse_from_shift_id: Number(shiftReusePreview.value?.source_shift_id || 0) || undefined,
    reuse_employee_ids: shiftForm.reuse_members ? shiftReuseIds.value : [],
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  const data = (res.data as Row) || {}
  const created = ((data.created as Row[]) || []).length
  const skipped = ((data.skipped_dates as string[]) || []).length
  ElMessage.success(`已排班 ${created} 天${skipped ? `，跳过已有 ${skipped} 天` : ''}`)
  shiftCreateDlg.value = false
  await refresh()
  const id = Number(data.id)
  if (id) await openShift(id)
}

async function openAutoPlan() {
  const ws = Number(shiftWorkshopFilter.value || shiftForm.workshop_dept_id || 0)
  shiftAutoForm.workshop_dept_id = ws || null
  shiftAutoDlg.value = true
  if (ws) await loadAutoPlan(ws)
}

async function loadAutoPlan(ws: number) {
  const res = await productionApi.getShiftAutoPlan(ws)
  if (res.code !== 1) return
  const d = (res.data as Row) || {}
  shiftAutoForm.enabled = Boolean(d.enabled)
  shiftAutoForm.date_from = String(d.date_from || '')
  shiftAutoForm.date_to = String(d.date_to || '')
  shiftAutoForm.dates = Array.isArray(d.dates) ? (d.dates as string[]) : []
  shiftAutoForm.reuse_members = d.reuse_members !== false
  shiftAutoForm.remark = String(d.remark || '自动开工')
}

async function saveAutoPlan() {
  if (!shiftAutoForm.workshop_dept_id) return ElMessage.warning('请选择车间')
  const res = await productionApi.saveShiftAutoPlan({ ...shiftAutoForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(shiftAutoForm.enabled ? '自动开工已启用' : '自动开工已停用')
  shiftAutoDlg.value = false
  await refresh()
}

async function openShift(id: number) {
  const res = await productionApi.getShift(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  shiftDetail.value = (res.data as Row) || null
  shiftPickIds.value = []
  shiftPickProcessIds.value = [0]
  shiftPickKeyword.value = ''
  shiftSyncFuture.value = true
  shiftProcessEdit.employee_id = 0
  shiftProcessEdit.process_ids = [0]
  shiftDrawer.value = true
}

async function closeShiftRow(id: number) {
  const res = await productionApi.closeShift(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已收工')
  await refresh()
  if (shiftDetail.value && Number(shiftDetail.value.id) === id) {
    await openShift(id)
  }
}

function normalizeProcessIds(ids: number[]) {
  const clean = [...new Set((ids || []).map((x) => Number(x)))]
  if (!clean.length || clean.includes(0)) return [0]
  return clean.filter((x) => x > 0)
}

function onPickProcessChange(ids: number[]) {
  shiftPickProcessIds.value = normalizeProcessIds(ids)
}

function onEditProcessChange(ids: number[]) {
  shiftProcessEdit.process_ids = normalizeProcessIds(ids)
}

async function addShiftMembers() {
  if (!shiftDetail.value?.id) return ElMessage.warning('请先选择班次')
  if (!shiftEditable.value) return ElMessage.warning('已收工班次不可改成员')
  if (!shiftPickIds.value.length) return ElMessage.warning('请选择员工')
  const res = await productionApi.batchAddShiftMembers(Number(shiftDetail.value.id), {
    employee_ids: shiftPickIds.value,
    process_ids: normalizeProcessIds(shiftPickProcessIds.value),
    sync_future: shiftSyncFuture.value,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已授权')
  shiftPickIds.value = []
  await openShift(Number(shiftDetail.value.id))
  await refresh()
}

async function copyPrevMembers() {
  if (!shiftDetail.value?.id) return
  if (!shiftEditable.value) return ElMessage.warning('已收工班次不可改成员')
  const res = await productionApi.copyPrevShiftMembers(Number(shiftDetail.value.id), { sync_future: shiftSyncFuture.value })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已从上一班补齐')
  await openShift(Number(shiftDetail.value.id))
  await refresh()
}

function startEditProcesses(row: ShiftPerson) {
  shiftProcessEdit.employee_id = row.employee_id
  shiftProcessEdit.process_ids = [...row.process_ids]
}

async function saveMemberProcesses() {
  if (!shiftDetail.value?.id || !shiftProcessEdit.employee_id) return
  const res = await productionApi.setShiftMemberProcesses(Number(shiftDetail.value.id), {
    employee_id: shiftProcessEdit.employee_id,
    process_ids: normalizeProcessIds(shiftProcessEdit.process_ids),
    sync_future: shiftSyncFuture.value,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('工序已更新')
  shiftProcessEdit.employee_id = 0
  await openShift(Number(shiftDetail.value.id))
}

async function removeShiftPerson(row: ShiftPerson) {
  if (!shiftDetail.value?.id) return
  if (!shiftEditable.value) return ElMessage.warning('已收工班次不可改成员')
  try {
    await ElMessageBox.confirm(`移除后，${row.employee_name || '该员工'} 当天不能领料。确认移除？`, '移除授权', { type: 'warning' })
  } catch {
    return
  }
  const memberId = row.member_ids.find((id) => id > 0) || 0
  if (!memberId) return
  const res = await productionApi.removeShiftMember(Number(shiftDetail.value.id), memberId, shiftSyncFuture.value)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已移除')
  await openShift(Number(shiftDetail.value.id))
  await refresh()
}

watch(() => props.section, () => {
  shiftDetail.value = null
  shiftDrawer.value = false
  shiftKeyword.value = ''
  shiftWorkshopFilter.value = null
  shiftStatusFilter.value = ''
  shiftIncludeHistory.value = false
  taskKeyword.value = ''
  taskStatusFilter.value = ''
  dispatchKeyword.value = ''
  dispatchStatusFilter.value = ''
  refresh()
})
watch(wipProductId, () => {
  if (active.value === 'process-wip') refresh()
})
watch([shiftWorkshopFilter, shiftIncludeHistory], () => {
  if (active.value === 'shifts') refresh()
})
watch(() => [shiftForm.workshop_dept_id, shiftForm.reuse_members], () => {
  if (shiftCreateDlg.value) void loadReusePreview()
})
watch(() => shiftAutoForm.workshop_dept_id, (ws) => {
  if (shiftAutoDlg.value && ws) void loadAutoPlan(Number(ws))
})
onMounted(async () => {
  await ensureCarrierLabel()
  await loadMeta()
  await refresh()
})

</script>

<template>
  <div class="production-section" v-loading="loading">
      <template v-if="active==='shifts'">
        <header class="page-head">
          <div>
            <h2 class="title">产线班次</h2>
            <p class="desc">排班授权：默认沿用上一班名单。只有当天开工中的成员才能 App 领料。与人事「考勤班次」无关。</p>
          </div>
          <div class="head-meta">
            <span class="meta-pill">筛选 {{ shiftFiltered.length }} / 全部 {{ list.length }}</span>
          </div>
        </header>

        <div class="shift-stats">
          <div class="stat ok">
            <div class="label">今日开工中</div>
            <div class="value">{{ shiftStats.today_open }}</div>
          </div>
          <div class="stat">
            <div class="label">已排班</div>
            <div class="value">{{ shiftStats.planned }}</div>
          </div>
          <div class="stat">
            <div class="label">今日已收工</div>
            <div class="value">{{ shiftStats.today_closed }}</div>
          </div>
          <div class="stat">
            <div class="label">今日授权人数</div>
            <div class="value">{{ shiftStats.today_members }}</div>
          </div>
        </div>

        <div class="row shift-toolbar">
          <el-button type="primary" @click="openCreateShift">开工</el-button>
          <el-button @click="openAutoPlan">自动开工</el-button>
          <el-button @click="refresh">刷新</el-button>
          <WorkshopSelect v-model="shiftWorkshopFilter" placeholder="全部车间" clearable />
          <el-select v-model="shiftStatusFilter" clearable placeholder="状态" style="width:120px">
            <el-option label="已排班" value="planned" />
            <el-option label="开工中" value="open" />
            <el-option label="已收工" value="closed" />
          </el-select>
          <el-checkbox v-model="shiftIncludeHistory">含历史</el-checkbox>
          <el-input v-model="shiftKeyword" clearable placeholder="班次号 / 车间 / 日期 / 备注" style="width:220px" />
        </div>

        <TableOrCards :data="shiftFiltered" :loading="loading" :columns="shiftCols" empty-text="暂无班次，请点击「开工」">
          <el-table
            :data="shiftFiltered"
            border
            stripe
            class="shift-table"
            empty-text="暂无班次"
            highlight-current-row
            :row-class-name="shiftRowClass"
            @row-click="(row: Row) => openShift(Number(row.id))"
          >
            <el-table-column prop="doc_no" label="班次号" min-width="150">
              <template #default="{ row }">
                <div class="name-cell">
                  <span class="name">{{ row.doc_no || '—' }}</span>
                  <span v-if="row.id" class="id-hint">#{{ row.id }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column prop="biz_date" label="日期" width="120" />
            <el-table-column prop="workshop_name" label="车间" min-width="120">
              <template #default="{ row }">
                <span :class="{ muted: !row.workshop_name }">{{ row.workshop_name || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="member_count" label="人数" width="80" align="center">
              <template #default="{ row }">
                <span :class="{ 'warn-text': Number(row.member_count || 0) === 0 }">{{ row.member_count || 0 }}</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="shiftStatusTagType(row.status)">{{ row.status_label }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip>
              <template #default="{ row }">
                <span :class="{ muted: !row.remark }">{{ row.remark || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="160" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click.stop="openShift(Number(row.id))">花名册</el-button>
                <el-button v-if="row.status==='open' && String(row.biz_date||'').slice(0,10)===localToday()" link type="warning" @click.stop="closeShiftRow(Number(row.id))">收工</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag size="small" :type="shiftStatusTagType(row.status)">{{ row.status_label }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openShift(Number(row.id))">花名册</el-button>
            <el-button v-if="row.status==='open' && String(row.biz_date||'').slice(0,10)===localToday()" link type="warning" @click="closeShiftRow(Number(row.id))">收工</el-button>
          </template>
        </TableOrCards>

        <el-dialog v-model="shiftCreateDlg" title="开工 / 排班" width="720px" destroy-on-close>
          <el-form label-width="96px">
            <el-form-item label="车间" required>
              <WorkshopSelect v-model="shiftForm.workshop_dept_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="日期">
              <el-radio-group v-model="shiftForm.dateMode">
                <el-radio-button label="today">今天</el-radio-button>
                <el-radio-button label="dates">多选日期</el-radio-button>
                <el-radio-button label="range">起止日期</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="shiftForm.dateMode==='dates'" label="选择日期">
              <el-date-picker
                v-model="shiftForm.biz_dates"
                type="dates"
                value-format="YYYY-MM-DD"
                :disabled-date="disablePastDate"
                placeholder="可多选今天及以后"
                style="width:100%"
              />
            </el-form-item>
            <el-form-item v-if="shiftForm.dateMode==='range'" label="起止日期">
              <el-date-picker
                v-model="shiftForm.dateRange"
                type="daterange"
                value-format="YYYY-MM-DD"
                :disabled-date="disablePastDate"
                start-placeholder="开始"
                end-placeholder="结束"
                style="width:100%"
              />
            </el-form-item>
            <el-form-item label="备注">
              <el-input v-model="shiftForm.remark" placeholder="如：白班" maxlength="64" show-word-limit />
            </el-form-item>
            <el-form-item label="沿用名单">
              <el-checkbox v-model="shiftForm.reuse_members">沿用上一班成员</el-checkbox>
            </el-form-item>
          </el-form>
          <p v-if="shiftForm.reuse_members && !reusePeople.length" class="form-tip">没有可沿用的上一班。开工后请到花名册授权。</p>
          <p v-else-if="shiftForm.reuse_members" class="form-tip">来源班次 {{ shiftReusePreview?.source_biz_date || '—' }}。去掉当天不来的人后确认。</p>
          <el-table
            v-if="shiftForm.reuse_members && reusePeople.length"
            :data="reusePeople"
            border
            stripe
            size="small"
            max-height="280"
            @selection-change="(rows: ShiftPerson[]) => { shiftReuseIds = rows.map((r) => r.employee_id) }"
            ref="reuseTableRef"
          >
            <el-table-column type="selection" width="42" />
            <el-table-column prop="employee_name" label="姓名" min-width="100" />
            <el-table-column prop="emp_no" label="工号" width="100" />
            <el-table-column prop="badge_code" label="工牌" width="110" />
            <el-table-column label="工种" width="90">
              <template #default="{ row }">{{ empTypeLabel(row.emp_type) }}</template>
            </el-table-column>
            <el-table-column prop="process_label" label="工序" min-width="120" />
          </el-table>
          <p class="form-tip">今天确认后立即开工；未来日期为已排班，到当天才会放行领料。已存在的日期会跳过。</p>
          <template #footer>
            <el-button @click="shiftCreateDlg = false">取消</el-button>
            <el-button type="primary" @click="createShift">确认排班</el-button>
          </template>
        </el-dialog>

        <el-dialog v-model="shiftAutoDlg" title="自动开工" width="560px" destroy-on-close>
          <el-form label-width="96px">
            <el-form-item label="车间" required>
              <WorkshopSelect v-model="shiftAutoForm.workshop_dept_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="启用">
              <el-switch v-model="shiftAutoForm.enabled" />
            </el-form-item>
            <el-form-item label="日期范围">
              <el-date-picker v-model="shiftAutoForm.date_from" type="date" value-format="YYYY-MM-DD" placeholder="开始" style="width:46%" />
              <span style="display:inline-block;width:8%;text-align:center">至</span>
              <el-date-picker v-model="shiftAutoForm.date_to" type="date" value-format="YYYY-MM-DD" placeholder="结束" style="width:46%" />
            </el-form-item>
            <el-form-item label="指定日期">
              <el-date-picker v-model="shiftAutoForm.dates" type="dates" value-format="YYYY-MM-DD" placeholder="可选，优先于范围" style="width:100%" />
            </el-form-item>
            <el-form-item label="沿用名单">
              <el-checkbox v-model="shiftAutoForm.reuse_members">默认沿用最近一班成员</el-checkbox>
            </el-form-item>
            <el-form-item label="备注">
              <el-input v-model="shiftAutoForm.remark" maxlength="64" />
            </el-form-item>
          </el-form>
          <p class="form-tip">启用后，命中今天且该车间尚无班次时自动创建并沿用名单。范围和指定日期都空时，启用即每天自动开工。</p>
          <template #footer>
            <el-button @click="shiftAutoDlg = false">取消</el-button>
            <el-button type="primary" @click="saveAutoPlan">保存</el-button>
          </template>
        </el-dialog>

        <el-drawer v-model="shiftDrawer" size="720px">
          <template #header>
            <div v-if="shiftDetail" class="shift-drawer-head">
              <span class="name">{{ shiftDetail.doc_no }}</span>
              <el-tag size="small" :type="shiftStatusTagType(shiftDetail.status)">{{ shiftStatusLabel(shiftDetail.status) }}</el-tag>
            </div>
          </template>
          <template v-if="shiftDetail">
            <div class="shift-meta">
              <span>日期 {{ shiftDetail.biz_date || '—' }}</span>
              <span>车间 {{ shiftDetail.workshop_name || '—' }}</span>
              <span>授权 {{ shiftMembers.length }} 人</span>
            </div>
            <p v-if="!shiftMembers.length" class="form-tip warn-tip">未授权成员则无法领料。</p>
            <p v-if="!shiftEditable" class="form-tip">已收工，花名册只读。</p>
            <template v-else>
              <div class="row shift-member-bar">
                <el-checkbox v-model="shiftSyncFuture">同步到本车间尚未到来的已排班次</el-checkbox>
                <el-button @click="copyPrevMembers">从上一班补齐</el-button>
              </div>
              <div class="row shift-member-bar">
                <el-input v-model="shiftPickKeyword" clearable placeholder="搜姓名 / 工号 / 工牌" style="width:180px" />
                <el-select v-model="shiftPickProcessIds" multiple collapse-tags placeholder="工序" style="width:200px" @change="onPickProcessChange">
                  <el-option label="全工序" :value="0" />
                  <el-option v-for="p in processes" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
                <el-button type="primary" @click="addShiftMembers">加入所选</el-button>
              </div>
              <el-table
                :data="candidateWorkers"
                border
                stripe
                size="small"
                max-height="180"
                empty-text="没有可添加的本车间在职工人"
                @selection-change="(rows: Row[]) => { shiftPickIds = rows.map((r) => Number(r.id)) }"
              >
                <el-table-column type="selection" width="42" />
                <el-table-column prop="name" label="姓名" min-width="90" />
                <el-table-column prop="emp_no" label="工号" width="90" />
                <el-table-column prop="badge_code" label="工牌" width="100" />
                <el-table-column label="工种" width="80">
                  <template #default="{ row }">{{ empTypeLabel(row.emp_type) }}</template>
                </el-table-column>
              </el-table>
            </template>
            <TableOrCards :data="shiftMembers" :columns="shiftMemberCols" empty-text="尚未授权成员">
              <el-table :data="shiftMembers" border stripe size="small" empty-text="尚未授权成员">
                <el-table-column prop="employee_name" label="姓名" min-width="90" />
                <el-table-column prop="emp_no" label="工号" width="90" />
                <el-table-column prop="badge_code" label="工牌" width="100" />
                <el-table-column label="工种" width="80">
                  <template #default="{ row }">{{ empTypeLabel(row.emp_type) }}</template>
                </el-table-column>
                <el-table-column label="工序" min-width="140">
                  <template #default="{ row }">
                    <el-select
                      v-if="shiftEditable && shiftProcessEdit.employee_id === row.employee_id"
                      v-model="shiftProcessEdit.process_ids"
                      multiple
                      collapse-tags
                      size="small"
                      @change="onEditProcessChange"
                    >
                      <el-option label="全工序" :value="0" />
                      <el-option v-for="p in processes" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                    </el-select>
                    <span v-else>{{ row.process_label }}</span>
                  </template>
                </el-table-column>
                <el-table-column v-if="shiftEditable" label="操作" width="140" fixed="right">
                  <template #default="{ row }">
                    <el-button v-if="shiftProcessEdit.employee_id !== row.employee_id" link type="primary" @click="startEditProcesses(row)">改工序</el-button>
                    <el-button v-else link type="primary" @click="saveMemberProcesses">保存</el-button>
                    <el-button link type="danger" @click="removeShiftPerson(row)">移除</el-button>
                  </template>
                </el-table-column>
              </el-table>
              <template #actions="{ row }">
                <el-button v-if="shiftEditable" link type="primary" @click="startEditProcesses(row)">改工序</el-button>
                <el-button v-if="shiftEditable" link type="danger" @click="removeShiftPerson(row)">移除</el-button>
              </template>
            </TableOrCards>
          </template>
          <template #footer>
            <el-button @click="shiftDrawer = false">关闭</el-button>
            <el-button
              v-if="shiftOpen && shiftDetail"
              type="warning"
              @click="closeShiftRow(Number(shiftDetail.id))"
            >收工</el-button>
          </template>
        </el-drawer>
      </template>

      <!-- 生产任务单：单商品任务 -->
      <template v-if="active==='tasks'">
        <header class="page-head">
          <div>
            <h2 class="title">生产任务单</h2>
            <p class="desc">创建单商品生产任务；日常过站在 App。点行查看明细与工艺路径。</p>
          </div>
          <div class="head-meta">
            <span class="meta-pill">筛选 {{ taskFiltered.length }} / 全部 {{ list.length }}</span>
          </div>
        </header>
        <div class="shift-stats">
          <div class="stat"><div class="label">全部</div><div class="value">{{ taskStats.total }}</div></div>
          <div class="stat"><div class="label">待开始</div><div class="value">{{ taskStats.pending }}</div></div>
          <div class="stat ok"><div class="label">进行中</div><div class="value">{{ taskStats.running }}</div></div>
          <div class="stat"><div class="label">已关闭</div><div class="value">{{ taskStats.closed }}</div></div>
        </div>
        <div class="row shift-toolbar">
          <el-button type="primary" @click="openCreateTask">新建任务</el-button>
          <el-button @click="refresh">刷新</el-button>
          <el-select v-model="taskStatusFilter" clearable placeholder="状态" style="width:130px">
            <el-option label="待开始" value="pending" />
            <el-option label="已释放" value="released" />
            <el-option label="进行中" value="in_progress" />
            <el-option label="已关闭" value="closed" />
          </el-select>
          <el-input v-model="taskKeyword" clearable placeholder="单号 / 备注" style="width:200px" />
        </div>
        <TableOrCards :data="taskFiltered" :loading="loading" :columns="taskCols" empty-text="暂无任务，请点击「新建任务」">
          <el-table
            :data="taskFiltered"
            border
            stripe
            class="hub-table"
            empty-text="暂无任务"
            @row-click="(row: Row) => openTask(Number(row.id))"
          >
            <el-table-column prop="doc_no" label="单号" min-width="150">
              <template #default="{ row }">
                <div class="name-cell">
                  <span class="name">{{ row.doc_no || '—' }}</span>
                  <span v-if="row.id" class="id-hint">#{{ row.id }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="statusTagType(row.status)">{{ row.status_label }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="plan_qty" label="计划" width="90" align="right" />
            <el-table-column prop="completed_qty" label="完工" width="90" align="right" />
            <el-table-column label="进度" min-width="160">
              <template #default="{ row }">
                <el-progress :percentage="Math.min(100, Number(row.progress_pct || 0))" :stroke-width="10" />
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="创建时间" min-width="160" />
            <el-table-column label="操作" width="140" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click.stop="openTask(Number(row.id)); dispatchForm.task_id=Number(row.id)">明细</el-button>
                <el-button v-if="row.status!=='closed'" link type="warning" @click.stop="closeTask(Number(row.id))">关闭</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag size="small" :type="statusTagType(row.status)">{{ row.status_label }}</el-tag>
            <span class="hint">{{ Number(row.completed_qty || 0) }}/{{ Number(row.plan_qty || 0) }} · {{ Number(row.progress_pct || 0).toFixed(0) }}%</span>
          </template>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openTask(Number(row.id)); dispatchForm.task_id=Number(row.id)">明细</el-button>
            <el-button v-if="row.status!=='closed'" link type="warning" @click="closeTask(Number(row.id))">关闭</el-button>
          </template>
        </TableOrCards>
        <el-dialog v-model="taskCreateDlg" title="新建生产任务" width="520px" destroy-on-close>
          <el-form label-width="80px">
            <el-form-item label="产品" required>
              <ProductSelect v-model="taskForm.product_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="计划量" required>
              <el-input-number v-model="taskForm.qty" :min="1" style="width:100%" />
            </el-form-item>
            <el-form-item label="工艺">
              <RoutingSelect v-model="taskForm.routing_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="车间">
              <WorkshopSelect v-model="taskForm.workshop_dept_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="备注">
              <el-input v-model="taskForm.remark" placeholder="可选" maxlength="64" />
            </el-form-item>
          </el-form>
          <p class="form-tip">多商品任务请走「一单多商品」。日常过站请在 App 完成。</p>
          <template #footer>
            <el-button @click="taskCreateDlg = false">取消</el-button>
            <el-button type="primary" @click="createTask">创建</el-button>
          </template>
        </el-dialog>
      </template>

      <!-- 一单多商品：多行商品任务 -->
      <template v-if="active==='multi-products'">
        <p class="mode-hint">一张任务单挂多行商品；创建后可在明细中查看全部商品行。</p>
        <el-card header="新建多商品任务" class="mb">
          <el-form inline size="small" class="mb">
            <el-form-item label="工艺"><RoutingSelect v-model="taskForm.routing_id" /></el-form-item>
            <el-form-item label="车间"><WorkshopSelect v-model="taskForm.workshop_dept_id" /></el-form-item>
            <el-button @click="addMultiLine">加一行</el-button>
            <el-button type="primary" @click="createMultiTask">创建任务</el-button>
          </el-form>
          <div v-for="(line, idx) in multiLines" :key="idx" class="multi-line">
            <el-select v-model="line.product_id" style="width:180px" size="small">
              <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
            </el-select>
            <el-input-number v-model="line.qty" :min="1" size="small" />
            <el-button link type="danger" :disabled="multiLines.length<=1" @click="removeMultiLine(idx)">删除</el-button>
          </div>
        </el-card>
        <TableOrCards :data="list" :loading="loading" :columns="taskCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="160" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column prop="plan_qty" label="计划" width="90" />
            <el-table-column prop="completed_qty" label="完工" width="90" />
            <el-table-column label="进度" min-width="140">
              <template #default="{ row }">
                <el-progress
                  :percentage="Math.min(100, Number(row.progress_pct || 0))"
                  :stroke-width="10"
                />
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="创建时间" width="160" />
            <el-table-column label="操作" width="200">
              <template #default="{ row }">
                <el-button link type="primary" @click="openTask(Number(row.id)); dispatchForm.task_id=Number(row.id)">明细</el-button>
                <el-button v-if="row.status!=='closed'" link type="warning" @click="closeTask(Number(row.id))">关闭</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
            <span class="hint">{{ Number(row.completed_qty || 0) }}/{{ Number(row.plan_qty || 0) }} · {{ Number(row.progress_pct || 0).toFixed(0) }}%</span>
          </template>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openTask(Number(row.id)); dispatchForm.task_id=Number(row.id)">明细</el-button>
            <el-button v-if="row.status!=='closed'" link type="warning" @click="closeTask(Number(row.id))">关闭</el-button>
          </template>
        </TableOrCards>
      </template>

      <!-- 派工 / 灵活 -->
      <template v-if="active==='dispatches' || active==='flex'">
        <header class="page-head">
          <div>
            <h2 class="title">{{ title }}</h2>
            <p class="desc">{{ active==='flex' ? '灵活改派工人到指定任务/工序，属例外通道。日常过站请走 App。' : `正常流转无需派工，App 扫工牌+${codeLabel}即可过站。此处仅用于例外补派。` }}</p>
          </div>
          <div class="head-meta">
            <span class="meta-pill">筛选 {{ dispatchFiltered.length }} / 全部 {{ list.length }}</span>
          </div>
        </header>
        <div class="shift-stats">
          <div class="stat"><div class="label">全部</div><div class="value">{{ dispatchStats.total }}</div></div>
          <div class="stat warn"><div class="label">已派发</div><div class="value">{{ dispatchStats.dispatched }}</div></div>
          <div class="stat"><div class="label">已改派</div><div class="value">{{ dispatchStats.reassigned }}</div></div>
          <div class="stat ok"><div class="label">已接收</div><div class="value">{{ dispatchStats.received }}</div></div>
        </div>
        <div class="row shift-toolbar">
          <el-button v-if="canCreateDispatch" type="primary" @click="openCreateDispatch">{{ active==='flex' ? '灵活派发' : '例外派岗' }}</el-button>
          <el-button @click="refresh">刷新</el-button>
          <el-select v-model="dispatchStatusFilter" clearable placeholder="状态" style="width:130px">
            <el-option label="已派发" value="dispatched" />
            <el-option label="已改派" value="reassigned" />
            <el-option label="已接收" value="received" />
          </el-select>
          <el-input v-model="dispatchKeyword" clearable placeholder="单号" style="width:180px" />
        </div>
        <TableOrCards :data="dispatchFiltered" :loading="loading" :columns="dispatchCols" empty-text="暂无派工单">
          <el-table :data="dispatchFiltered" border stripe class="hub-table" empty-text="暂无派工单">
            <el-table-column prop="doc_no" label="单号" min-width="150">
              <template #default="{ row }">
                <div class="name-cell">
                  <span class="name">{{ row.doc_no || '—' }}</span>
                  <span v-if="row.id" class="id-hint">#{{ row.id }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column prop="task_id" label="任务" width="90">
              <template #default="{ row }">
                <span :class="{ muted: !row.task_id }">{{ row.task_id || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="process_name" label="工序" min-width="110" />
            <el-table-column prop="worker_name" label="工人" min-width="110" />
            <el-table-column label="数量" width="90" align="right">
              <template #default="{ row }">{{ Number(row.qty ?? row.plan_qty ?? 0) }}</template>
            </el-table-column>
            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="statusTagType(row.status)">{{ row.status_label }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="90" fixed="right">
              <template #default="{ row }">
                <el-button v-if="row.status==='dispatched'" link type="primary" @click="receiveDispatch(Number(row.id))">接收</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag size="small" :type="statusTagType(row.status)">{{ row.status_label }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button v-if="row.status==='dispatched'" link type="primary" @click="receiveDispatch(Number(row.id))">接收</el-button>
          </template>
        </TableOrCards>
        <el-dialog v-model="dispatchCreateDlg" :title="active==='flex' ? '灵活派发' : '例外派岗'" width="520px" destroy-on-close>
          <el-form label-width="80px">
            <el-form-item label="任务" required>
              <ProdTaskSelect v-model="dispatchForm.task_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="工序" required>
              <ProcessSelect v-model="dispatchForm.process_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="工人" required>
              <EmployeeSelect v-model="dispatchForm.worker_id" style="width:100%" />
            </el-form-item>
            <el-form-item label="数量">
              <el-input-number v-model="dispatchForm.qty" :min="1" style="width:100%" />
            </el-form-item>
          </el-form>
          <p class="form-tip">仅例外场景使用。正常过站由工人在 App 扫工牌完成。</p>
          <template #footer>
            <el-button @click="dispatchCreateDlg = false">取消</el-button>
            <el-button type="primary" @click="createDispatch">派工</el-button>
          </template>
        </el-dialog>
      </template>

      <!-- 工序流水（领料/退库/入库事件） -->
      <template v-if="active==='reports' || active==='process-reports'">
        <header class="page-head">
          <div>
            <h2 class="title">工序流水</h2>
            <p class="desc">只读查询现场领料、退库、入库与确认结束。现场在 App 生产 Tab 领料。</p>
          </div>
        </header>
        <el-alert type="info" show-icon :closable="false" class="mb"
          title="现场请用 App「生产」领料（须溯源已进入生产）。本页只读查询流水；金额相关以确认结束+日结为准。" />
        <el-card class="mb">
          <el-form inline size="small" class="mb">
            <el-form-item label="日期"><el-date-picker v-model="stationFlowFilter.biz_date" type="date" value-format="YYYY-MM-DD" /></el-form-item>
            <el-form-item :label="codeLabel"><el-input v-model="stationFlowFilter.board_code" clearable style="width:140px" /></el-form-item>
            <el-form-item label="工人"><EmployeeSelect v-model="stationFlowFilter.worker_id" clearable placeholder="全部工人" style="width:160px" /></el-form-item>
            <el-form-item label="类型"><EnumSelect v-model="stationFlowFilter.event_type" :options="STATION_FLOW_EVENT_OPTIONS" clearable style="width:140px" /></el-form-item>
            <el-form-item label="仅有金额"><el-switch v-model="stationFlowFilter.has_amount" /></el-form-item>
            <el-button type="primary" @click="refresh">查询</el-button>
          </el-form>
          <TableOrCards :data="stationFlowDisplay" :loading="loading" :columns="stationFlowCols" empty-text="暂无流水。现场在 App 生产 Tab 领料。">
            <el-table :data="stationFlowDisplay" size="small" empty-text="暂无流水。现场在 App 生产 Tab 领料。">
              <el-table-column prop="created_at" label="时间" min-width="160" />
              <el-table-column label="类型" width="110">
                <template #default="{ row }">{{ row.event_type_label }}</template>
              </el-table-column>
              <el-table-column prop="board_code" :label="codeLabel" width="120" />
              <el-table-column prop="process_name" label="工序" width="100" />
              <el-table-column prop="worker_name" label="工人" width="90" />
              <el-table-column prop="emp_type" label="工种" width="70" />
              <el-table-column prop="kg" label="kg" width="80" />
              <el-table-column prop="pay_mode" label="计费" width="70" />
              <el-table-column prop="rate" label="单价" width="70" />
              <el-table-column prop="amount" label="金额" width="90" />
              <el-table-column prop="remark" label="备注" min-width="120" />
            </el-table>
          </TableOrCards>
        </el-card>
      </template>

      <!-- 产量日结（事实锁定，发薪在 ERP） -->
      <template v-if="active==='piecework'">
        <header class="page-head">
          <div>
            <h2 class="title">产量日结</h2>
            <p class="desc">锁定所选业务日已确认结束的领料净重，同步 ERP，不发薪。发薪请到工资管理。</p>
          </div>
        </header>
        <el-card class="mb">
          <el-form inline size="small">
            <el-form-item label="业务日"><el-date-picker v-model="pieceBizDate" type="date" value-format="YYYY-MM-DD" @change="refresh" /></el-form-item>
            <el-button type="warning" size="small" @click="daySettlePiece">产量日结</el-button>
            <el-button size="small" @click="refresh">刷新</el-button>
          </el-form>
          <p class="mode-hint">产量日结：锁定已「确认结束」的领料净占用并同步 ERP（int_piecework_entry）。MES 不发薪；日结/月结发薪请到「工资管理 · 工资批量」。</p>
          <div class="shift-stats">
            <div class="stat ok"><div class="label">待日结</div><div class="value">{{ piecePreview.pending_settle ?? 0 }}</div></div>
            <div class="stat warn"><div class="label">未确认结束</div><div class="value">{{ piecePreview.unconfirmed_done ?? 0 }}</div></div>
            <div class="stat"><div class="label">占用未清</div><div class="value">{{ piecePreview.occupied_open ?? 0 }}</div></div>
          </div>
          <p class="form-tip">待日结按确认结束日（work_done_at）计入所选业务日；选历史日期不会结掉今天的单。</p>
        </el-card>
        <TableOrCards :data="list" :loading="loading" :columns="pieceworkCols" empty-text="该业务日暂无已日结产量">
          <el-table :data="list" size="small" empty-text="该业务日暂无已日结产量">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="worker_name" label="工人" width="100" />
            <el-table-column prop="process_name" label="工序" width="120" />
            <el-table-column prop="biz_date" label="日期" width="110" />
            <el-table-column prop="qty" label="产量" width="90" />
            <el-table-column prop="amount" label="金额" width="100" />
          </el-table>
        </TableOrCards>
      </template>


      <!-- 领料台账：Admin 只查，确认/退库仍在 App -->
      <template v-if="active==='issues'">
        <header class="page-head">
          <div>
            <h2 class="title">领料台账</h2>
            <p class="desc">查询现行领料单。日常确认结束、退库、仓管复磅仍在 App 完成。</p>
          </div>
        </header>
        <div class="row shift-toolbar">
          <el-input v-model="issueFilter.trace_code" clearable placeholder="溯源码" style="width:160px" @keyup.enter="refresh" />
          <EmployeeSelect v-model="issueFilter.worker_id" clearable placeholder="工人" style="width:160px" />
          <el-select v-model="issueFilter.biz_status" clearable placeholder="状态" style="width:150px">
            <el-option label="占用中" value="occupied" />
            <el-option label="领料待审" value="issue_pending_warehouse" />
            <el-option label="退库待审" value="return_pending" />
            <el-option label="待确认结束" value="pending_confirm" />
            <el-option label="已结束" value="work_done" />
          </el-select>
          <el-date-picker v-model="issueFilter.date_from" type="date" value-format="YYYY-MM-DD" placeholder="开始日" style="width:150px" />
          <el-date-picker v-model="issueFilter.date_to" type="date" value-format="YYYY-MM-DD" placeholder="结束日" style="width:150px" />
          <el-button type="primary" @click="refresh">查询</el-button>
        </div>
        <TableOrCards :data="issueDisplay" :loading="loading" :columns="issueCols" empty-text="暂无领料单。现场在 App 生产 Tab 领料。">
          <el-table :data="issueDisplay" size="small" border stripe empty-text="暂无领料单。现场在 App 生产 Tab 领料。">
            <el-table-column prop="id" label="单号" width="80" />
            <el-table-column prop="trace_code" label="溯源" min-width="120" />
            <el-table-column prop="board_code" :label="codeLabel" width="120" />
            <el-table-column prop="process_name" label="工序" width="110" />
            <el-table-column prop="worker_name" label="工人" width="100" />
            <el-table-column prop="issue_kg" label="领取 kg" width="90" />
            <el-table-column prop="returned_kg" label="退库 kg" width="90" />
            <el-table-column prop="completed_kg" label="转出 kg" width="90" />
            <el-table-column label="状态" width="120">
              <template #default="{ row }">
                <el-tag size="small">{{ row.biz_status_label }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="领料时间" min-width="160" />
            <el-table-column prop="work_done_at" label="确认结束" min-width="160" />
          </el-table>
          <template #extra="{ row }">
            <el-tag size="small">{{ row.biz_status_label }}</el-tag>
          </template>
        </TableOrCards>
      </template>

      <!-- 工作台 -->
      <template v-if="active==='workbench'">
        <header class="page-head">
          <div>
            <h2 class="title">车间工作台</h2>
            <p class="desc">今日领料流水、领取未完、开工班次与在制任务一览。点行可打开任务明细。</p>
          </div>
          <div class="head-meta">
            <span class="meta-pill">在制任务 {{ workbenchDisplay.length }}</span>
          </div>
        </header>
        <div class="shift-stats">
          <div class="stat ok">
            <div class="label">今日领料流水</div>
            <div class="value">{{ overview?.today_station_passes ?? overview?.today_reports ?? 0 }}</div>
          </div>
          <div class="stat warn">
            <div class="label">领取未完</div>
            <div class="value">{{ overview?.pending_confirm ?? 0 }}</div>
          </div>
          <div class="stat">
            <div class="label">开工班次</div>
            <div class="value">{{ overview?.open_shifts ?? 0 }}</div>
          </div>
          <div class="stat">
            <div class="label">流转失败</div>
            <div class="value">{{ overview?.failed_flow_events ?? 0 }}</div>
          </div>
        </div>
        <p class="form-tip">例外派工 {{ overview?.exception_dispatches ?? overview?.open_dispatches ?? 0 }} 张 · 开立任务 {{ overview?.open_tasks ?? 0 }}</p>
        <div class="row shift-toolbar">
          <el-button @click="refresh">刷新</el-button>
        </div>
        <TableOrCards :data="workbenchDisplay" :loading="loading" :columns="workbenchCols" empty-text="暂无在制任务">
          <el-table
            :data="workbenchDisplay"
            border
            stripe
            class="hub-table"
            empty-text="暂无在制任务"
            @row-click="(row: Row) => openTask(Number(row.id))"
          >
            <el-table-column prop="doc_no" label="单号" min-width="160">
              <template #default="{ row }">
                <div class="name-cell">
                  <span class="name">{{ row.doc_no || '—' }}</span>
                  <span v-if="row.id" class="id-hint">#{{ row.id }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="110" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="statusTagType(row.status)">{{ row.status_label }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="创建" min-width="160" />
            <el-table-column label="操作" width="90" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click.stop="openTask(Number(row.id))">明细</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag size="small" :type="statusTagType(row.status)">{{ row.status_label }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openTask(Number(row.id))">明细</el-button>
          </template>
        </TableOrCards>
      </template>

      <!-- 工序在制 -->
      <template v-if="active==='process-wip'">
        <header class="page-head">
          <div>
            <h2 class="title">工序在制</h2>
            <p class="desc">按工艺步骤查看在制板与重量。领取 / 退库请在 App 完成。</p>
          </div>
          <div class="head-meta">
            <span class="meta-pill">工艺 {{ wipSummary?.routing_code || '—' }}</span>
          </div>
        </header>
        <div class="shift-stats cols-5">
          <div class="stat">
            <div class="label">在制板数</div>
            <div class="value">{{ wipSummary?.total_boards ?? wipSummary?.total_boxes ?? 0 }}</div>
          </div>
          <div class="stat">
            <div class="label">在制 kg</div>
            <div class="value">{{ Number(wipSummary?.total_weight || 0).toFixed(1) }}</div>
          </div>
          <div class="stat ok">
            <div class="label">在仓 kg</div>
            <div class="value">{{ Number(wipSummary?.total_stock_kg || 0).toFixed(1) }}</div>
          </div>
          <div class="stat warn">
            <div class="label">领取未完</div>
            <div class="value">{{ wipSummary?.open_worker_issues ?? wipSummary?.pending_confirm_reports ?? 0 }}</div>
          </div>
          <div class="stat">
            <div class="label">领取未完 kg</div>
            <div class="value">{{ Number(wipSummary?.open_worker_issue_kg ?? wipSummary?.pending_confirm_weight ?? 0).toFixed(1) }}</div>
          </div>
        </div>
        <div class="row shift-toolbar">
          <ProductSelect v-model="wipProductId" clearable placeholder="按产品筛选" style="width:240px" />
          <el-button @click="refresh">刷新</el-button>
        </div>
        <p v-if="wipSummary?.unassigned" class="form-tip">
          未挂工序板 {{ (wipSummary.unassigned as Row).board_count || (wipSummary.unassigned as Row).box_count || 0 }}
          · 重量 {{ Number((wipSummary.unassigned as Row).wip_weight || 0).toFixed(1) }} kg
          <el-button
            v-if="Number((wipSummary.unassigned as Row).board_count || (wipSummary.unassigned as Row).box_count || 0) > 0"
            link
            type="primary"
            @click="openWipBoxes(0, '未挂工序', true)"
          >查看</el-button>
        </p>
        <TableOrCards :data="list" :loading="loading" :columns="wipCols" empty-text="暂无在制步骤">
          <el-table :data="list" border stripe class="hub-table" empty-text="暂无在制步骤" @row-click="(row: Row) => openWipBoxes(Number(row.step_id), String(row.step_name || ''), false)">
            <el-table-column prop="seq_no" label="序" width="60" align="center" />
            <el-table-column prop="step_code" label="步骤码" width="100" />
            <el-table-column prop="step_name" label="步骤" min-width="140">
              <template #default="{ row }">
                <span class="name">{{ row.step_name || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="process_name" label="工序" width="120" />
            <el-table-column label="板数" width="80" align="center">
              <template #default="{ row }">{{ row.board_count ?? row.box_count ?? 0 }}</template>
            </el-table-column>
            <el-table-column label="可领 kg" width="100" align="right">
              <template #default="{ row }">{{ Number(row.available_kg || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="领取未完 kg" width="120" align="right">
              <template #default="{ row }">{{ Number(row.occupied_kg || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="在制 kg" width="110" align="right">
              <template #default="{ row }">{{ Number(row.wip_weight || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="在仓 kg" width="100" align="right">
              <template #default="{ row }">{{ Number(row.stock_kg || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="在仓板数" width="90" align="center">
              <template #default="{ row }">{{ row.stock_box_count ?? 0 }}</template>
            </el-table-column>
            <el-table-column label="操作" width="90" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click.stop="openWipBoxes(Number(row.step_id), String(row.step_name || ''), false)">板明细</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openWipBoxes(Number(row.step_id), String(row.step_name || ''), false)">板明细</el-button>
          </template>
        </TableOrCards>
        <el-drawer v-model="wipDrawer" :title="wipDrawerTitle" size="480px">
          <TableOrCards :data="wipBoxes" :columns="wipBoxCols" empty-text="该步骤暂无板">
            <el-table :data="wipBoxes" border stripe size="small" class="hub-table" empty-text="该步骤暂无板">
              <el-table-column prop="code" label="板码" min-width="140" />
              <el-table-column prop="product_name" label="产品" width="100" />
              <el-table-column label="可领 kg" width="90" align="right">
                <template #default="{ row }">{{ Number(row.available_kg ?? row.weight ?? 0).toFixed(2) }}</template>
              </el-table-column>
              <el-table-column label="领取未完 kg" width="110" align="right">
                <template #default="{ row }">{{ Number(row.occupied_kg || 0).toFixed(2) }}</template>
              </el-table-column>
              <el-table-column prop="trace_code" label="溯源" width="110" />
              <el-table-column label="状态" width="90" align="center">
                <template #default="{ row }">
                  <el-tag v-if="row.status != null" size="small" :type="statusTagType(row.status)">{{ docStatusLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column label="工人占用" min-width="160">
                <template #default="{ row }">
                  <div v-if="Array.isArray(row.occupancies) && row.occupancies.length">
                    <div v-for="(o, i) in row.occupancies as Row[]" :key="i">
                      {{ o.worker_name || o.worker_id }} · {{ Number(o.open_kg || 0).toFixed(2) }} kg
                    </div>
                  </div>
                  <span v-else class="muted">—</span>
                </template>
              </el-table-column>
            </el-table>
            <template #extra="{ row }">
              <el-tag v-if="row.status != null" size="small" :type="statusTagType(row.status)">{{ docStatusLabel(row.status) }}</el-tag>
            </template>
          </TableOrCards>
        </el-drawer>
      </template>

      <!-- 溯源生产台 -->
      <template v-if="active==='trace-production'">
        <div class="page-head mb">
          <div>
            <h2 class="title">溯源生产</h2>
            <p class="desc">列出全部可用溯源码；点击行查看工艺工序时间线。生管可结束本工序；全部工序结束后自动结案并生成生产报表。</p>
          </div>
        </div>
        <div class="row mb">
          <el-select v-model="traceProdFilter" clearable placeholder="状态" style="width:140px" @change="refresh">
            <el-option label="全部" value="" />
            <el-option label="库中" value="in_stock" />
            <el-option label="生产中" value="in_production" />
            <el-option label="已结束" value="ended" />
          </el-select>
          <el-button @click="refresh">刷新</el-button>
          <el-input v-model="traceProdCode" clearable placeholder="溯源码详情" style="width:180px" />
          <el-button type="primary" @click="loadTraceProdWip">工序分布</el-button>
          <el-button type="success" :disabled="!traceProdCode" @click="startTraceProductionAdmin">进入生产</el-button>
        </div>
        <TableOrCards :data="list" :loading="loading" :columns="[
          { prop: 'trace_code', label: '溯源', primary: true },
          { prop: 'ui_status', label: '状态', format: (v) => (v === 'in_production' ? '生产中' : v === 'ended' ? '已结束' : '库中') },
          { prop: 'stock_kg', label: '库存kg' },
          { prop: 'board_count', label: '板数' },
        ]">
          <el-table :data="list" size="small" border stripe @row-click="(row: Row) => { traceProdCode = String(row.trace_code||''); loadTraceProdWip() }">
            <el-table-column prop="trace_code" label="溯源" min-width="140" />
            <el-table-column prop="ui_status" label="状态" width="100">
              <template #default="{ row }">
                {{ row.ui_status === 'in_production' ? '生产中' : row.ui_status === 'ended' ? '已结束' : '库中' }}
              </template>
            </el-table-column>
            <el-table-column prop="stock_kg" label="库存 kg" width="100" />
            <el-table-column prop="board_count" label="板数" width="80" />
            <el-table-column prop="session_status" label="会话" width="100" />
          </el-table>
        </TableOrCards>
        <el-card v-if="traceProdWip" v-loading="traceProdBusy" class="mt mb">
          <template #header>
            工序时间线 · {{ traceProdWip.trace_code }} ·
            {{ traceProdWip.ui_status === 'in_production' ? '生产中' : traceProdWip.ui_status === 'ended' ? '已结束' : '库中' }}
            <span v-if="traceProdWip.product_name" class="hint"> · {{ traceProdWip.product_name }}</span>
          </template>
          <p class="form-tip">
            可领 {{ Number(traceProdWip.total_available_kg||0).toFixed(2) }} · 占用 {{ Number(traceProdWip.total_occupied_kg||0).toFixed(2) }}
            <span v-if="(traceProdWip.routing_steps as Row[]|undefined)?.length"> · 全部工序结束后自动结案</span>
          </p>
          <el-table :data="((traceProdWip.routing_steps as Row[])?.length ? traceProdWip.routing_steps : traceProdWip.steps) as Row[]" size="small" border>
            <el-table-column prop="seq_no" label="#" width="50" />
            <el-table-column prop="process_name" label="工序" min-width="120" />
            <el-table-column label="状态" width="90">
              <template #default="{ row }">
                <el-tag v-if="row.step_status" size="small" :type="traceStepStatusType(row.step_status)">{{ traceStepStatusLabel(row.step_status) }}</el-tag>
                <span v-else>—</span>
              </template>
            </el-table-column>
            <el-table-column label="WIP kg" width="90">
              <template #default="{ row }">{{ Number(row.wip_kg ?? row.available_kg ?? 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="投料" width="80">
              <template #default="{ row }">{{ row.input_kg != null ? Number(row.input_kg).toFixed(2) : '—' }}</template>
            </el-table-column>
            <el-table-column label="产出" width="80">
              <template #default="{ row }">{{ row.output_kg != null ? Number(row.output_kg).toFixed(2) : '—' }}</template>
            </el-table-column>
            <el-table-column label="扣损" width="80">
              <template #default="{ row }">{{ row.loss_kg != null ? Number(row.loss_kg).toFixed(2) : '—' }}</template>
            </el-table-column>
            <el-table-column label="操作" width="110">
              <template #default="{ row }">
                <el-button
                  v-if="row.step_status === 'ready' && Number(traceProdWip.can_complete_process_id) === Number(row.process_id)"
                  type="primary" link size="small"
                  @click="completeTraceProcessStep(Number(row.process_id))"
                >结束本工序</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
        <el-card v-if="traceProdReport" class="mt mb">
          <template #header>溯源生产报表 · {{ traceProdReport.trace_code }}</template>
          <p class="form-tip">
            溯源投入 {{ Number((traceProdReport.summary as Row)?.trace_input_kg || 0).toFixed(2) }} kg ·
            产出 {{ Number((traceProdReport.summary as Row)?.trace_output_kg || 0).toFixed(2) }} kg ·
            耗损率 {{ (Number((traceProdReport.summary as Row)?.trace_loss_rate || 0) * 100).toFixed(1) }}%
          </p>
          <el-tabs>
            <el-tab-pane label="工序扣损">
              <el-table :data="(traceProdReport.process_yields as Row[]) || []" size="small" border>
                <el-table-column prop="process_name" label="工序" />
                <el-table-column label="投料 kg"><template #default="{ row }">{{ Number(row.input_kg||0).toFixed(2) }}</template></el-table-column>
                <el-table-column label="产出 kg"><template #default="{ row }">{{ Number(row.output_kg||0).toFixed(2) }}</template></el-table-column>
                <el-table-column label="扣损 kg"><template #default="{ row }">{{ Number(row.loss_kg||0).toFixed(2) }}</template></el-table-column>
              </el-table>
            </el-tab-pane>
            <el-tab-pane label="领料摘要">
              <el-table :data="(traceProdReport.issues as Row[]) || []" size="small" border max-height="320">
                <el-table-column prop="board_code" label="板码" width="120" />
                <el-table-column prop="process_name" label="工序" />
                <el-table-column prop="issue_kg" label="领取 kg" width="90" />
                <el-table-column prop="status" label="状态" width="80" />
              </el-table>
            </el-tab-pane>
            <el-tab-pane label="板明细">
              <el-table :data="(traceProdReport.boards as Row[]) || []" size="small" border>
                <el-table-column prop="code" label="板码" />
                <el-table-column prop="process_name" label="工序" />
                <el-table-column prop="weight_kg" label="kg" width="90" />
              </el-table>
            </el-tab-pane>
            <el-tab-pane label="日志">
              <el-table :data="(traceProdReport.logs as Row[]) || []" size="small" border max-height="320">
                <el-table-column prop="event_type" label="事件" width="140" />
                <el-table-column prop="process_name" label="工序" />
                <el-table-column prop="created_at" label="时间" min-width="160" />
              </el-table>
            </el-tab-pane>
          </el-tabs>
        </el-card>
      </template>

      <el-drawer
        v-model="taskDetailDrawer"
        :title="`任务明细 · ${detail?.doc_no || ''}`"
        size="560px"
        destroy-on-close
        @close="closeTaskDetail"
      >
        <template v-if="isTaskDetail && detail">
          <el-row :gutter="12" class="mb">
            <el-col :span="8" :xs="24">
              <div class="kpi-card">
                <div class="kpi">计划量</div>
                <div class="kpi-n">{{ taskPlanTotal }}</div>
              </div>
            </el-col>
            <el-col :span="8" :xs="24">
              <div class="kpi-card">
                <div class="kpi">已完工</div>
                <div class="kpi-n">{{ taskDoneTotal }}</div>
              </div>
            </el-col>
            <el-col :span="8" :xs="24">
              <div class="kpi-card">
                <div class="kpi">完成率</div>
                <div class="kpi-n">{{ taskProgressPct }}%</div>
              </div>
            </el-col>
          </el-row>
          <div class="mb">
            <el-progress :percentage="taskProgressPct" :stroke-width="16" />
          </div>
          <div class="meta-row mb">
            <el-tag :type="statusTagType(detail.status)" size="small">{{ docStatusLabel(detail.status) }}</el-tag>
            <span class="hint">创建 {{ detail.created_at || '-' }}</span>
            <span v-if="detail.routing_id" class="hint">工艺 #{{ detail.routing_id }}</span>
            <span v-if="detail.workshop_dept_id" class="hint">车间 #{{ detail.workshop_dept_id }}</span>
          </div>

          <h4 class="sec-title">商品行</h4>
          <div v-if="!taskItems.length" class="hint mb">暂无商品行</div>
          <div v-for="it in taskItems" :key="String(it.id)" class="item-card">
            <div class="item-head">
              <strong>{{ it.product_name || productLabel(Number(it.product_id)) }}</strong>
              <span class="hint">#{{ it.product_id }} {{ it.product_code || '' }}</span>
            </div>
            <div class="item-nums">
              <span>计划 {{ Number(it.plan_qty ?? it.qty ?? 0) }}</span>
              <span>完工 {{ Number(it.completed_qty ?? 0) }}</span>
              <span>{{ itemProgress(it) }}%</span>
            </div>
            <el-progress :percentage="itemProgress(it)" :stroke-width="10" />
          </div>

          <h4 v-if="taskFlowSteps.length" class="sec-title">工艺路径</h4>
          <div v-if="taskFlowSteps.length" class="flow-track">
            <div
              v-for="(st, idx) in taskFlowSteps"
              :key="String(st.id || idx)"
              class="flow-node"
              :class="{
                piece: st.is_piecework,
                checkpoint: st.is_inbound_checkpoint,
              }"
            >
              <div class="flow-seq">{{ st.seq_no ?? idx + 1 }}</div>
              <div class="flow-name">{{ st.step_name || st.step_code || `步骤${idx + 1}` }}</div>
              <div class="flow-flags">
                <el-tag v-if="st.is_piecework" size="small" type="success">计件</el-tag>
                <el-tag v-if="st.is_inbound_checkpoint" size="small" type="warning">卡点</el-tag>
                <el-tag v-if="st.checkpoint_bind_warehouse" size="small">绑仓</el-tag>
              </div>
              <div v-if="idx < taskFlowSteps.length - 1" class="flow-arrow" aria-hidden="true">→</div>
            </div>
          </div>
        </template>
      </el-drawer>
  </div>
</template>


<style scoped>
.shift-table :deep(.el-table__header th) {
  background: #f6f8fa;
  color: #4a5a66;
  font-weight: 600;
}
.shift-table {
  width: 100%;
}
.shift-table :deep(.is-current-shift) {
  background: #eef6f1 !important;
}
.hub-table :deep(.el-table__header th) {
  background: #f6f8fa;
  color: #4a5a66;
  font-weight: 600;
}
.warn-text { color: #c4561a; font-weight: 600; }
.warn-tip { background: #fff7f0; color: #a15c20; }
</style>
