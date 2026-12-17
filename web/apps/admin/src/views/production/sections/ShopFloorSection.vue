<script setup lang="ts">

import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  productionApi,
  productApi,
  hrApi,
  PROCESS_TYPE_OPTIONS,
  PROCESS_PAY_MODE_OPTIONS,
  STATUS_ACTIVE_OPTIONS,
  STATION_FLOW_EVENT_OPTIONS,
  formOptionLabel,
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
  { prop: 'process_name', label: '工序' },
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
  { prop: 'status', label: '状态' },
]
const stationFlowCols: MobileCardColumn[] = [
  { prop: 'created_at', label: '时间', primary: true },
  { prop: 'event_type', label: '类型' },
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
  piecework: '计件工资',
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

const active = computed(() => String(route.params.section || 'tasks'))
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

function statusTagType(st: unknown): 'success' | 'warning' | 'info' | 'danger' {
  const s = String(st || '')
  if (s === 'closed' || s === 'done' || s === 'finished' || s === 'received' || s === 'confirmed') return 'success'
  if (s === 'in_progress' || s === 'released' || s === 'dispatched' || s === 'reassigned' || s === 'open') return 'warning'
  if (s === 'cancelled' || s === 'void' || s === 'failed') return 'danger'
  return 'info'
}

function docStatusLabel(st: unknown): string {
  const map: Record<string, string> = {
    pending: '待开始',
    released: '已释放',
    in_progress: '进行中',
    closed: '已关闭',
    cancelled: '已取消',
    merged: '已整合',
    dispatched: '已派发',
    reassigned: '已改派',
    received: '已接收',
    confirmed: '已确认',
    done: '已完成',
    finished: '已完成',
    open: '开工中',
  }
  const s = String(st || '')
  return map[s] || s || '—'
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

function traceStepStatusLabel(st: unknown): string {
  switch (String(st || '')) {
    case 'done': return '已完成'
    case 'in_progress': return '进行中'
    case 'ready': return '可结束'
    default: return '待做'
  }
}
function traceStepStatusType(st: unknown): 'success' | 'warning' | 'info' | '' {
  switch (String(st || '')) {
    case 'done': return 'success'
    case 'in_progress': return 'warning'
    case 'ready': return 'info'
    default: return ''
  }
}
const shiftMembers = computed(() =>
  ((shiftDetail.value?.members as Row[]) || []).map((m) => ({
    ...m,
    process_name: m.process_id === 0 ? '全工序' : m.process_name,
  })),
)
const shiftForm = reactive({ workshop_dept_id: null as number | null, remark: '产线开工' })
const shiftMemberForm = reactive({ employee_id: null as number | null, process_id: 0 })
const shiftKeyword = ref('')
const shiftWorkshopFilter = ref<number | null>(null)
const shiftStatusFilter = ref('')
const shiftCreateDlg = ref(false)
const shiftDrawer = ref(false)

function shiftStatusLabel(st: unknown): string {
  const s = String(st || '')
  if (s === 'open') return '开工中'
  if (s === 'closed') return '已收工'
  return s || '—'
}
function shiftStatusTagType(st: unknown): 'success' | 'info' {
  return String(st) === 'open' ? 'success' : 'info'
}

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
        if (!no.includes(kw) && !shop.includes(kw) && !remark.includes(kw)) return false
      }
      return true
    })
    .map((r) => ({ ...r, status_label: shiftStatusLabel(r.status) }))
})

const shiftStats = computed(() => {
  const rows = list.value
  const today = new Date().toISOString().slice(0, 10)
  return {
    open: rows.filter((r) => r.status === 'open').length,
    closed: rows.filter((r) => r.status === 'closed').length,
    today: rows.filter((r) => String(r.biz_date || '').slice(0, 10) === today).length,
    members: rows.reduce((s, r) => s + Number(r.member_count || 0), 0),
  }
})
const shiftOpen = computed(() => String(shiftDetail.value?.status) === 'open')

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
  has_amount: false,
})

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

async function refresh() {
  if (embedRoutings.value || embedPieceIssue.value) return
  loading.value = true
  detail.value = null
  taskDetailDrawer.value = false
  taskFlowSteps.value = []
  try {
    let res
    switch (active.value) {
      case 'shifts':
        res = await productionApi.shifts()
        break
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
        res = await productionApi.pieceworkSummaries(q)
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

function openCreateShift() {
  shiftForm.workshop_dept_id = null
  shiftForm.remark = '产线开工'
  shiftCreateDlg.value = true
}

async function createShift() {
  if (!shiftForm.workshop_dept_id) return ElMessage.warning('请选择车间')
  const res = await productionApi.createShift({ ...shiftForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`班次 ${(res.data as Row)?.doc_no}`)
  shiftCreateDlg.value = false
  await refresh()
  const id = Number((res.data as Row)?.id)
  if (id) await openShift(id)
}

async function openShift(id: number) {
  const res = await productionApi.getShift(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  shiftDetail.value = (res.data as Row) || null
  shiftMemberForm.employee_id = null
  shiftMemberForm.process_id = 0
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

async function addShiftMember() {
  if (!shiftDetail.value?.id) return ElMessage.warning('请先选择班次')
  if (String(shiftDetail.value.status) !== 'open') return ElMessage.warning('已收工班次不可改成员')
  if (!shiftMemberForm.employee_id) return ElMessage.warning('请选择员工')
  const res = await productionApi.addShiftMember(Number(shiftDetail.value.id), {
    employee_id: shiftMemberForm.employee_id,
    process_id: shiftMemberForm.process_id,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已添加授权')
  shiftMemberForm.employee_id = null
  await openShift(Number(shiftDetail.value.id))
}

async function removeShiftMember(memberId: number) {
  if (!shiftDetail.value?.id) return
  if (String(shiftDetail.value.status) !== 'open') return ElMessage.warning('已收工班次不可改成员')
  const res = await productionApi.removeShiftMember(Number(shiftDetail.value.id), memberId)
  if (res.code !== 1) return ElMessage.error(res.msg)
  await openShift(Number(shiftDetail.value.id))
}

watch(() => props.section, () => {
  shiftDetail.value = null
  shiftDrawer.value = false
  shiftKeyword.value = ''
  shiftWorkshopFilter.value = null
  shiftStatusFilter.value = ''
  taskKeyword.value = ''
  taskStatusFilter.value = ''
  dispatchKeyword.value = ''
  dispatchStatusFilter.value = ''
  refresh()
})
watch(wipProductId, () => {
  if (active.value === 'process-wip') refresh()
})
onMounted(async () => {
  await ensureCarrierLabel()
  await loadMeta()
  await refresh()
})

</script>

<template>
  <div class="production-section" v-loading="loading">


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
.shift-table :deep(.is-current-shift) {
  background: #eef6f1 !important;
}
.hub-table :deep(.el-table__header th) {
  background: #f6f8fa;
  color: #4a5a66;
  font-weight: 600;
}
</style>
