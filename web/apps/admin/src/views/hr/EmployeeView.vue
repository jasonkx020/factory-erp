<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  DEFAULT_EMP_TYPE,
  EMP_STATUS_OPTIONS,
  EMP_TYPE_OPTIONS,
  TEMP_PAY_TYPE_OPTIONS,
  empStatusLabel,
  empTypeLabel,
  hrApi,
  iamApi,
  systemApi,
} from '@erp/shared'
import { EnumSelect, TeamSelect } from '../../components/select'
import TableOrCards from '../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../components/mobile/MobileDataCards.vue'
import { downloadExcel } from '../../utils/exportExcel'
import BadgePrintSheet from '../../components/hr/BadgePrintSheet.vue'
import { downloadBadgeJpgs } from '../../components/hr/badgeJpg'
import OnboardFormDialog from './OnboardFormDialog.vue'

type Row = Record<string, unknown>

const empCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'login_name', label: '登录账号' },
  { prop: 'emp_type_display', label: '用工类型' },
  { prop: 'mobile', label: '手机' },
  { prop: 'dept_name', label: '部门' },
  { prop: 'status_label', label: '状态' },
  { prop: 'account_label', label: '账号' },
]

const importDlg = ref(false)
const importText = ref('')
const importBusy = ref(false)
const importErrors = ref<Row[]>([])
const importTemplate = `工号,姓名,手机,身份证,用工类型,工种备注,部门编号,银行卡,税号,计薪方式,日工资
,张三,13800138000,110101199001011234,计件工,去皮,,,,,`

const loading = ref(false)
const list = ref<Row[]>([])
const roles = ref<Row[]>([])
const deptMap = ref<Record<number, string>>({})
const deptTypeMap = ref<Record<number, string>>({})
const statusFilter = ref('')
const typeFilter = ref('')
const keyword = ref('')

const dlg = ref(false)
const onboardDlg = ref(false)
const editingOnboardId = ref<number | null>(null)
const draftOnboards = ref<Row[]>([])
const printSheetOpen = ref(false)
const printRows = ref<Row[]>([])
const printAuto = ref(false)
const jpgDownloading = ref(false)
/** 勾选后统一打印工牌（A4 每页 4 张） */
const selectedRows = ref<Row[]>([])
const empTableRef = ref<{ clearSelection?: () => void } | null>(null)
const accountDlg = ref(false)
const editingId = ref<number | null>(null)
const current = ref<Row | null>(null)

const onboardDraftCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'id', label: '单号' },
  { prop: 'onboard_date', label: '入职日' },
  { prop: 'emp_no', label: '工号' },
  { prop: 'mobile', label: '手机' },
  { prop: 'status', label: '状态' },
]

const form = reactive({
  emp_no: '',
  name: '',
  emp_type: DEFAULT_EMP_TYPE,
  job_title: '',
  mobile: '',
  id_card_no: '',
  org_id: 1,
  dept_id: 0,
  dept_ids: [] as number[],
  primary_dept_id: 0,
  team_id: 0,
  badge_code: '',
  status: 'active',
  bank_account: '',
  tax_no: '',
  pay_type: 'piece',
  daily_rate: 0,
})
const showOrgAdvanced = ref(false)

const accountForm = reactive({ login_name: '', password: '', role_ids: [] as number[] })
const extraRoleIds = ref<number[]>([])
const deptBaseRoles = ref<Row[]>([])
const editingUserId = ref(0)

const errLabel: Record<string, string> = {
  NAME_REQUIRED: '请填写姓名',
  ID_CARD_REQUIRED: '请填写身份证号',
  ID_CARD_INVALID: '身份证号格式不正确',
  ID_CARD_DUPLICATE: '身份证号已存在',
  MOBILE_REQUIRED: '请填写手机号',
  MOBILE_INVALID: '手机号须为 11 位数字',
  EMP_NO_DUPLICATE: '工号已存在',
  INVALID_EMP_TYPE: '员工类型无效',
}

function hasAccount(row: Row) {
  return Number(row.user_id) > 0 || !!row.has_account || !!row.login_name
}

function empTypeTagType(v: unknown): 'warning' | 'success' | 'info' | '' {
  const s = String(v || '').toLowerCase()
  if (s === 'piece' || s === 'temp') return 'warning'
  if (s === 'fixed') return 'success'
  if (s === 'office' || s === 'admin') return 'info'
  return 'info'
}

function empStatusTagType(v: unknown): 'success' | 'info' | 'danger' {
  const s = String(v || '')
  if (s === 'active') return 'success'
  if (s === 'left') return 'danger'
  return 'info'
}

const deptOptions = computed(() =>
  Object.entries(deptMap.value).map(([id, name]) => ({
    value: Number(id),
    label: deptTypeMap.value[Number(id)] === 'workshop' ? `${name}（车间）` : name,
  })),
)

const formWorkshopDeptId = computed(() => {
  for (const id of form.dept_ids) {
    if (deptTypeMap.value[id] === 'workshop') return id
  }
  return 0
})

function lookupName(map: Record<number, string>, id: unknown, apiName?: unknown) {
  const fromApi = String(apiName || '').trim()
  if (fromApi && !fromApi.startsWith('#')) return fromApi
  const n = Number(id) || 0
  if (n > 0 && map[n]) return map[n]
  return ''
}

function empTypeDisplay(r: Row): string {
  const typeLabel = empTypeLabel(r.emp_type)
  const note = String(r.job_title || '').trim()
  if (!note || note === typeLabel) return typeLabel
  return `${typeLabel} · ${note}`
}

function mapEmployee(r: Row): Row {
  const deptName = String(r.dept_name || '').trim() || lookupName(deptMap.value, r.dept_id, r.dept_name)
  const typeLabel = empTypeLabel(r.emp_type)
  return {
    ...r,
    emp_type_label: typeLabel,
    emp_type_display: empTypeDisplay(r),
    status_label: empStatusLabel(r.status),
    account_label: hasAccount(r) ? '已开户' : '未开户',
    dept_name: deptName,
  }
}

const filtered = computed(() => {
  let rows = list.value
  if (statusFilter.value) rows = rows.filter((r) => String(r.status) === statusFilter.value)
  if (typeFilter.value) rows = rows.filter((r) => String(r.emp_type) === typeFilter.value)
  if (keyword.value) {
    const k = keyword.value.trim().toLowerCase()
    rows = rows.filter(
      (r) =>
        String(r.emp_no || '').toLowerCase().includes(k) ||
        String(r.name || '').toLowerCase().includes(k) ||
        String(r.mobile || '').includes(k) ||
        String(r.id_card_no || '').toLowerCase().includes(k) ||
        String(r.badge_code || '').toLowerCase().includes(k) ||
        String(r.login_name || '').toLowerCase().includes(k) ||
        String(r.bank_account || '').includes(k),
    )
  }
  return rows
})

watch([statusFilter, typeFilter, keyword], () => {
  clearEmpSelection()
})

/** 当前筛选中有工牌码的员工 */
const exportable = computed(() =>
  filtered.value.filter((r) => String(r.badge_code || '').trim() !== ''),
)

/** 勾选中且已有工牌码 */
const selectedPrintable = computed(() =>
  selectedRows.value.filter((r) => String(r.badge_code || '').trim() !== ''),
)

const selectedPrintPages = computed(() =>
  selectedPrintable.value.length ? Math.ceil(selectedPrintable.value.length / 4) : 0,
)

function onEmpSelectionChange(rows: Row[]) {
  selectedRows.value = rows
}

function clearEmpSelection() {
  selectedRows.value = []
  empTableRef.value?.clearSelection?.()
}

const summary = computed(() => {
  const all = list.value
  return {
    total: all.length,
    active: all.filter((r) => r.status === 'active').length,
    inactive: all.filter((r) => r.status === 'inactive').length,
    left: all.filter((r) => r.status === 'left').length,
    withAccount: all.filter((r) => hasAccount(r)).length,
  }
})

async function loadDraftOnboards() {
  const ob = await hrApi.onboards('status=draft')
  if (ob.code !== 1) {
    draftOnboards.value = []
    return
  }
  const data = ob.data as { list?: Row[] }
  draftOnboards.value = data?.list || []
}

async function load() {
  loading.value = true
  try {
    const [e, r, d] = await Promise.all([
      hrApi.employees(),
      iamApi.roles(),
      hrApi.departments(),
    ])
    const depts = ((d.data as { list?: Row[] })?.list) || []
    const dm: Record<number, string> = {}
    const tm: Record<number, string> = {}
    for (const x of depts) {
      const id = Number(x.id) || 0
      if (id > 0) {
        dm[id] = String(x.path || x.name || x.code || id)
        tm[id] = String(x.dept_type || 'normal')
      }
    }
    deptMap.value = dm
    deptTypeMap.value = tm
    const rows = ((e.data as { list?: Row[] })?.list) || []
    list.value = rows.map(mapEmployee)
    roles.value = ((r.data as { list?: Row[] })?.list) || []
    await loadDraftOnboards()
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingOnboardId.value = null
  onboardDlg.value = true
}

function openEditOnboard(row: Row) {
  if (row.status !== 'draft') return ElMessage.warning('仅草稿可编辑')
  editingOnboardId.value = Number(row.id)
  onboardDlg.value = true
}

async function confirmOnboard(row: Row) {
  await ElMessageBox.confirm(
    row.need_account === false
      ? '确认入职？将激活员工档案（不开户）。'
      : '确认入职？将激活员工并开户赋权（初始密码 ChangeMe123）。',
    '确认入职',
  )
  const res = await hrApi.confirmOnboard(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  const data = res.data as Row
  ElMessage.success(data?.has_account || data?.user_id ? '已入职并开户' : '已入职')
  await load()
}

async function cancelOnboard(row: Row) {
  await ElMessageBox.confirm('取消该入职草稿？', '提示')
  const res = await hrApi.cancelOnboard(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已取消')
  await load()
}

async function openEdit(row: Row) {
  editingId.value = Number(row.id)
  showOrgAdvanced.value = false
  let data = row
  if (!row.dept_ids || row.user_id == null) {
    const res = await hrApi.getEmployee(editingId.value)
    if (res.code === 1) data = (res.data || {}) as Row
  }
  const deptIds = ((data.dept_ids as number[]) || []).map(Number)
  const primary = Number(data.dept_id) || deptIds[0] || 0
  Object.assign(form, {
    emp_no: data.emp_no || '',
    name: data.name || '',
    emp_type: data.emp_type || DEFAULT_EMP_TYPE,
    job_title: data.job_title || '',
    mobile: data.mobile || '',
    id_card_no: data.id_card_no || '',
    org_id: Number(data.org_id) || 1,
    dept_id: primary,
    dept_ids: deptIds.length ? deptIds : primary ? [primary] : [],
    primary_dept_id: primary,
    team_id: Number(data.team_id) || 0,
    badge_code: data.badge_code || '',
    status: data.status || 'active',
    bank_account: data.bank_account || '',
    tax_no: data.tax_no || '',
    pay_type: data.pay_type || 'piece',
    daily_rate: Number(data.daily_rate) || 0,
  })
  editingUserId.value = Number(data.user_id) || 0
  extraRoleIds.value = []
  dlg.value = true
  void refreshDeptBaseRoles(form.dept_ids)
  if (editingUserId.value) void loadExtraRoles(editingUserId.value)
}

async function refreshDeptBaseRoles(ids: number[]) {
  const seen = new Map<number, Row>()
  await Promise.all(
    ids.filter((id) => id > 0).map(async (id) => {
      const res = await hrApi.getDepartment(id)
      if (res.code !== 1) return
      const list = ((res.data as Row)?.effective_roles as Row[]) || []
      for (const r of list) {
        const rid = Number(r.id)
        if (rid > 0 && !seen.has(rid)) seen.set(rid, r)
      }
    }),
  )
  deptBaseRoles.value = [...seen.values()]
}

async function loadExtraRoles(userId: number) {
  const res = await iamApi.getUser(userId)
  if (res.code !== 1) return
  const extra = ((res.data as Row)?.extra_roles as Row[]) || []
  extraRoleIds.value = extra.map((x) => Number(x.id)).filter((id) => id > 0)
}

watch(
  () => form.dept_ids.slice(),
  (ids) => {
    if (ids.length === 1) {
      form.primary_dept_id = ids[0]
      form.dept_id = ids[0]
    } else if (ids.length > 1 && !ids.includes(form.primary_dept_id)) {
      form.primary_dept_id = ids[0]
      form.dept_id = ids[0]
    } else if (ids.length === 0) {
      form.primary_dept_id = 0
      form.dept_id = 0
    }
    if (dlg.value) void refreshDeptBaseRoles(ids)
  },
)

async function showCreatedCredentials(data: Row) {
  const empNo = String(data.emp_no || '')
  const badge = String(data.badge_code || '')
  const login = String(data.login_name || '')
  const pass = String(data.initial_password || '')
  const hasAcc = data.has_account === true || !!login
  const lines = [
    `工号：${empNo || '-'}`,
    `工牌：${badge || '-'}`,
    hasAcc ? `App 登录名：${login || '-'}` : 'App 账号：开通失败，请稍后点「开户」',
    hasAcc && pass ? `初始密码：${pass}` : '',
    data.account_error ? `开户备注：${data.account_error}` : '',
    '',
    '请将登录名与初始密码告知员工；建议首次登录后修改密码。',
  ].filter((x, i, arr) => x !== '' || (i > 0 && arr[i - 1] !== ''))
  const text = lines.filter(Boolean).join('\n')
  try {
    await ElMessageBox.alert(
      `<div style="white-space:pre-wrap;line-height:1.6;font-size:14px">${text.replace(/</g, '&lt;')}</div>
       <p style="margin:12px 0 0;color:#5c6b75;font-size:12px">明文密码仅本次显示，关闭后无法再从系统查看。</p>`,
      'App 账号信息',
      {
        dangerouslyUseHTMLString: true,
        confirmButtonText: '复制账号信息',
        cancelButtonText: '关闭',
        showCancelButton: true,
        distinguishCancelAndClose: true,
      },
    )
    await navigator.clipboard.writeText(text)
    ElMessage.success('账号信息已复制')
  } catch {
    /* 关闭 */
  }
}

async function save() {
  if (!editingId.value) {
    openCreate()
    return
  }
  if (!form.name.trim()) return ElMessage.warning('请填写姓名')
  if (!form.id_card_no.trim()) return ElMessage.warning('请填写身份证号')
  if (!form.mobile.trim()) return ElMessage.warning('请填写手机号')
  const body: Record<string, unknown> = {
    name: form.name.trim(),
    id_card_no: form.id_card_no.trim(),
    mobile: form.mobile.trim(),
    emp_type: form.emp_type,
    job_title: form.job_title,
    status: form.status,
    dept_ids: form.dept_ids,
    primary_dept_id: form.primary_dept_id || form.dept_ids[0] || form.dept_id,
    dept_id: form.primary_dept_id || form.dept_ids[0] || form.dept_id,
    team_id: form.team_id,
    org_id: form.org_id,
    bank_account: form.bank_account.trim(),
    tax_no: form.tax_no.trim(),
    pay_type: form.emp_type === 'temp' ? form.pay_type : undefined,
    daily_rate: form.emp_type === 'temp' ? Number(form.daily_rate) || 0 : undefined,
  }
  const res = await hrApi.updateEmployee(editingId.value, body)
  if (res.code !== 1) return ElMessage.error(errLabel[res.msg] || res.msg || '保存失败')
  if (editingUserId.value) {
    const rr = await iamApi.setRoles(editingUserId.value, extraRoleIds.value)
    if (rr.code !== 1) ElMessage.warning(`档案已保存，个人额外角色未更新：${rr.msg || ''}`)
  }
  dlg.value = false
  ElMessage.success('已保存')
  await load()
}

function openBadge(row: Row) {
  current.value = row
  // 与批量打印同一套 70×100mm 预览样式（不自动弹打印框）
  openBadgePrint([row], false)
}

async function regenerateBadge() {
  if (!current.value) return
  await ElMessageBox.confirm('重新生成后，旧工牌二维码将失效，确认继续？', '重新生成工牌')
  const res = await hrApi.setBadge(Number(current.value.id), '', { regenerate: true })
  if (res.code !== 1) return ElMessage.error(res.msg || '失败')
  const code = String((res.data as Row)?.badge_code || '')
  current.value = { ...current.value, badge_code: code }
  printRows.value = [{ ...current.value }]
  ElMessage.success(`工牌已重新生成：${code}`)
  await load()
  // 列表刷新后保持当前预览行最新
  const hit = list.value.find((r) => Number(r.id) === Number(current.value?.id))
  if (hit) {
    current.value = hit
    printRows.value = [hit]
  }
}

function openAccount(row: Row) {
  current.value = row
  accountForm.login_name = String(row.mobile || row.emp_no || '')
  accountForm.password = ''
  accountForm.role_ids = []
  accountDlg.value = true
}

async function saveAccount() {
  if (!current.value) return
  const body: Record<string, unknown> = {
    login_name: accountForm.login_name,
    role_ids: accountForm.role_ids,
  }
  const pass = accountForm.password.trim()
  if (pass) body.password = pass
  const res = await hrApi.openAccount(Number(current.value.id), body)
  if (res.code !== 1) return ElMessage.error(res.msg || '开户失败')
  accountDlg.value = false
  const data = (res.data || {}) as Row
  await showCreatedCredentials({
    ...current.value,
    login_name: data.login_name,
    initial_password: data.initial_password,
    has_account: true,
  })
  await load()
}

async function deactivate(row: Row) {
  await ElMessageBox.confirm(`将员工 ${row.name} 设为停用？正式离职请走「离职登记」。`, '提示')
  const res = await hrApi.updateEmployee(Number(row.id), { status: 'inactive' })
  if (res.code !== 1) return ElMessage.error(res.msg || '失败')
  ElMessage.success('已停用')
  await load()
}

function exportEmployeesExcel() {
  const rows = filtered.value
  if (!rows.length) return ElMessage.warning('当前筛选无员工可导出')
  const aoa: (string | number)[][] = [
    ['员工档案'],
    ['工号', '姓名', '登录账号', '用工类型', '工种备注', '手机', '身份证', '部门', '银行卡', '税号', '工牌码', '状态', '账号'],
  ]
  for (const r of rows) {
    aoa.push([
      String(r.emp_no || ''),
      String(r.name || ''),
      String(r.login_name || ''),
      empTypeLabel(r.emp_type),
      String(r.job_title || ''),
      String(r.mobile || ''),
      String(r.id_card_no || ''),
      String(r.dept_name || ''),
      String(r.bank_account || ''),
      String(r.tax_no || ''),
      String(r.badge_code || ''),
      empStatusLabel(r.status),
      hasAccount(r) ? '已开户' : '未开户',
    ])
  }
  const today = new Date().toISOString().slice(0, 10)
  downloadExcel([{ name: '员工档案', rows: aoa }], `员工档案_${today}_${rows.length}`)
  ElMessage.success(`已导出 Excel（${rows.length} 人）`)
}

/** A4 完整工牌模板：厂名 + 姓名/类型/部门/工号 + 彩色二维码，可直接打印裁切 */
function openBadgePrint(rows: Row[], autoPrint = false) {
  if (!rows.length) return ElMessage.warning('无员工可预览')
  const withCode = rows.filter((r) => String(r.badge_code || '').trim() !== '')
  // 批量直打：必须有码；单人预览：无码也可打开以便重新生成
  if (autoPrint && !withCode.length) {
    return ElMessage.warning('所选人员均无工牌码，无法打印')
  }
  if (autoPrint && withCode.length < rows.length) {
    ElMessage.info(`已跳过 ${rows.length - withCode.length} 名无工牌码员工`)
    printRows.value = withCode
  } else {
    printRows.value = rows
  }
  printAuto.value = autoPrint
  printSheetOpen.value = true
}

/** 打印勾选人员（优先）；A4 每页 4 张 70×100mm */
function printSelectedBadges() {
  if (!selectedPrintable.value.length) {
    const picked = selectedRows.value.length
    if (picked > 0) return ElMessage.warning('所选人员均无工牌码，请先生成工牌')
    return ElMessage.warning('请先勾选要打印的员工（有工牌码）')
  }
  const skipped = selectedRows.value.length - selectedPrintable.value.length
  if (skipped > 0) ElMessage.info(`已跳过 ${skipped} 名无工牌码员工`)
  openBadgePrint(selectedPrintable.value, true)
}

/** 打印当前筛选下全部可打工牌 */
function printAllFilteredBadges() {
  openBadgePrint(exportable.value, true)
}

async function loadCompanyNameForJpg() {
  try {
    const res = await systemApi.settings()
    const data = (res.data || {}) as { list?: Record<string, unknown>[] }
    const row = data.list?.[0] || (res.data as Record<string, unknown>) || {}
    const name = String(row.company_name || '').trim()
    return name || '加工厂'
  } catch {
    return '加工厂'
  }
}

/** 下载勾选人员工牌 JPG（70×100mm @300dpi） */
async function downloadSelectedJpgs() {
  if (!selectedPrintable.value.length) {
    return ElMessage.warning('请先勾选有工牌码的员工')
  }
  if (jpgDownloading.value) return
  jpgDownloading.value = true
  try {
    const company = await loadCompanyNameForJpg()
    const n = await downloadBadgeJpgs(selectedPrintable.value, company)
    ElMessage.success(n === 1 ? '已下载工牌 JPG' : `已下载 ${n} 张工牌 JPG`)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '下载失败')
  } finally {
    jpgDownloading.value = false
  }
}

function openImport() {
  importDlg.value = true
  importErrors.value = []
  if (!importText.value.trim()) importText.value = importTemplate
}

async function downloadImportTemplate() {
  const res = await hrApi.employeeImportMeta()
  const csv = String(((res.data || {}) as Row).template || importTemplate)
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = 'employee_import_template.csv'
  a.click()
  URL.revokeObjectURL(a.href)
}

async function onImportFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  importText.value = await file.text()
  input.value = ''
}

async function submitImport() {
  const csv = importText.value.trim()
  if (!csv) return ElMessage.warning('请粘贴 CSV 或选择文件')
  importBusy.value = true
  try {
    const res = await hrApi.batchImportEmployees({ csv, file_name: 'admin-import.csv' })
    if (res.code !== 1) return ElMessage.error(res.msg || '导入失败')
    const data = (res.data || {}) as Row
    importErrors.value = Array.isArray(data.errors) ? (data.errors as Row[]) : []
    const created = Number(data.created || 0)
    const skipped = Number(data.skipped || 0)
    if (skipped > 0) ElMessage.warning(`成功 ${created} 人，失败 ${skipped} 行`)
    else ElMessage.success(`已导入 ${created} 人`)
    await load()
  } finally {
    importBusy.value = false
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="emp">
    <header class="page-head">
      <div>
        <h2 class="title">员工档案</h2>
        <p class="desc">
          新人用「新建员工」填写完整入职信息（建档+入职日+角色），保存草稿后确认入职即可开户。用工类型决定权限与计薪；临时工可计件或按天。工种备注选填。本页亦可查改档案、工牌与补开户。
        </p>
      </div>
      <div class="head-meta">
        <span class="meta-pill">筛选 {{ filtered.length }} / 在册 {{ summary.total }}</span>
      </div>
    </header>

    <div class="stats">
      <div class="stat"><div class="label">在册</div><div class="value">{{ summary.total }}</div></div>
      <div class="stat ok"><div class="label">在职</div><div class="value">{{ summary.active }}</div></div>
      <div class="stat"><div class="label">停用</div><div class="value">{{ summary.inactive }}</div></div>
      <div class="stat warn"><div class="label">已离职</div><div class="value">{{ summary.left }}</div></div>
      <div class="stat ok"><div class="label">已开户</div><div class="value">{{ summary.withAccount }}</div></div>
    </div>

    <div class="row">
      <el-button type="primary" @click="openCreate">新建员工</el-button>
      <el-button @click="openImport">导入 CSV</el-button>
      <el-button type="success" plain :disabled="!filtered.length" @click="exportEmployeesExcel">导出 Excel</el-button>
      <el-button
        type="success"
        :disabled="!selectedPrintable.length"
        :title="selectedPrintable.length ? `A4 每页 4 张，约 ${selectedPrintPages} 页` : '请先勾选有工牌码的员工'"
        @click="printSelectedBadges"
      >
        打印选中{{ selectedPrintable.length ? `（${selectedPrintable.length}）` : '' }}
      </el-button>
      <el-button
        type="success"
        plain
        :disabled="!exportable.length"
        :title="exportable.length ? `当前筛选可打 ${exportable.length} 张` : ''"
        @click="printAllFilteredBadges"
      >
        打印全部可打
      </el-button>
      <el-button
        plain
        :disabled="!selectedPrintable.length || jpgDownloading"
        :title="selectedPrintable.length ? '下载 70×100mm 工牌 JPG' : '请先勾选有工牌码的员工'"
        @click="downloadSelectedJpgs"
      >
        {{ jpgDownloading ? '下载中…' : `下载 JPG${selectedPrintable.length ? `（${selectedPrintable.length}）` : ''}` }}
      </el-button>
      <el-button v-if="selectedRows.length" @click="clearEmpSelection">取消勾选</el-button>
      <el-button @click="load">刷新</el-button>
      <el-input v-model="keyword" clearable placeholder="工号/姓名/手机/身份证/工牌/银行卡" class="search-input" />
      <EnumSelect v-model="statusFilter" :options="EMP_STATUS_OPTIONS" clearable placeholder="状态" style="width:120px" />
      <el-select v-model="typeFilter" clearable placeholder="用工类型" style="width:130px">
        <el-option v-for="t in EMP_TYPE_OPTIONS" :key="t.value" :label="t.label" :value="t.value" />
      </el-select>
    </div>

    <el-card v-if="draftOnboards.length" class="draft-card" shadow="never">
      <template #header>
        <div class="draft-head">
          <span>待确认入职（{{ draftOnboards.length }}）</span>
          <small>保存草稿后在此确认，方可登录与计件</small>
        </div>
      </template>
      <TableOrCards :data="draftOnboards" :loading="loading" :columns="onboardDraftCols">
        <el-table :data="draftOnboards" size="small" border>
          <el-table-column prop="id" label="单号" width="70" />
          <el-table-column prop="onboard_date" label="入职日" width="110" />
          <el-table-column prop="emp_no" label="工号" width="120" />
          <el-table-column prop="name" label="姓名" width="100" />
          <el-table-column prop="mobile" label="手机" width="120" />
          <el-table-column label="开户" width="80">
            <template #default="{ row }">
              <el-tag size="small" :type="row.need_account === false ? 'info' : 'warning'">
                {{ row.need_account === false ? '不开' : '待开' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openEditOnboard(row)">编辑</el-button>
              <el-button link type="success" @click="confirmOnboard(row)">确认入职</el-button>
              <el-button link type="danger" @click="cancelOnboard(row)">取消</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button link type="primary" @click="openEditOnboard(row)">编辑</el-button>
          <el-button link type="success" @click="confirmOnboard(row)">确认入职</el-button>
          <el-button link type="danger" @click="cancelOnboard(row)">取消</el-button>
        </template>
      </TableOrCards>
    </el-card>

    <TableOrCards :data="filtered" :loading="loading" :columns="empCols" empty-text="暂无在册员工，请点击「新建员工」办理入职">
      <el-table
        ref="empTableRef"
        :data="filtered"
        border
        stripe
        class="emp-table"
        empty-text="暂无员工"
        row-key="id"
        @selection-change="onEmpSelectionChange"
      >
        <el-table-column type="selection" width="48" :selectable="(row: Row) => !!String(row.badge_code || '').trim()" />
        <el-table-column prop="emp_no" label="工号" width="110" />
        <el-table-column prop="name" label="姓名" min-width="110">
          <template #default="{ row }">
            <div class="name-cell">
              <span class="name">{{ row.name || '—' }}</span>
              <span v-if="row.id" class="id-hint">#{{ row.id }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="login_name" label="登录账号" width="120">
          <template #default="{ row }">
            <span :class="{ muted: !row.login_name }">{{ row.login_name || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="用工类型" min-width="140" align="center">
          <template #default="{ row }">
            <el-tag size="small" effect="plain" :type="empTypeTagType(row.emp_type)">{{ row.emp_type_display || empTypeDisplay(row) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="mobile" label="手机" width="120" />
        <el-table-column label="部门" min-width="140">
          <template #default="{ row }">
            <span :class="{ muted: !row.dept_name }">{{ row.dept_name || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="bank_account" label="银行卡" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">
            <span :class="{ muted: !row.bank_account }">{{ row.bank_account || '未填写' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="empStatusTagType(row.status)">{{ row.status_label || empStatusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="账号" width="90" align="center">
          <template #default="{ row }">
            <el-tag size="small" effect="plain" :type="hasAccount(row) ? 'success' : 'info'">{{ row.account_label }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link @click="openBadge(row)">工牌</el-button>
            <el-button v-if="!hasAccount(row)" link type="success" @click="openAccount(row)">开户</el-button>
            <el-button v-if="row.status === 'active'" link type="danger" @click="deactivate(row)">停用</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #field-emp_type_display="{ row }">
        <el-tag size="small" effect="plain" :type="empTypeTagType(row.emp_type)">{{ row.emp_type_display }}</el-tag>
      </template>
      <template #field-status_label="{ row }">
        <el-tag size="small" :type="empStatusTagType(row.status)">{{ row.status_label }}</el-tag>
      </template>
      <template #field-account_label="{ row }">
        <el-tag size="small" effect="plain" :type="hasAccount(row) ? 'success' : 'info'">{{ row.account_label }}</el-tag>
      </template>
      <template #actions="{ row }">
        <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
        <el-button link @click="openBadge(row)">工牌</el-button>
        <el-button v-if="!hasAccount(row)" link type="success" @click="openAccount(row)">开户</el-button>
        <el-button v-if="row.status === 'active'" link type="danger" @click="deactivate(row)">停用</el-button>
      </template>
    </TableOrCards>

    <OnboardFormDialog
      v-model="onboardDlg"
      :onboard-id="editingOnboardId"
      @saved="load"
    />

    <el-dialog v-model="dlg" title="编辑员工" width="540px" destroy-on-close>
      <el-form label-width="100px">
        <el-form-item label="工号">
          <span class="badge-readonly">{{ form.emp_no }}</span>
        </el-form-item>
        <el-form-item label="姓名" required>
          <el-input v-model="form.name" placeholder="真实姓名" maxlength="40" />
        </el-form-item>
        <el-form-item label="身份证号" required>
          <el-input v-model="form.id_card_no" placeholder="15 或 18 位" maxlength="18" />
        </el-form-item>
        <el-form-item label="手机" required>
          <el-input v-model="form.mobile" placeholder="11 位手机号" maxlength="11" />
        </el-form-item>
        <el-form-item label="用工类型">
          <EnumSelect v-model="form.emp_type" :options="EMP_TYPE_OPTIONS" :clearable="false" style="width:100%" />
          <p class="form-tip-inline">影响默认角色。临时工可计件或按天。</p>
        </el-form-item>
        <el-form-item v-if="form.emp_type === 'temp'" label="计薪方式">
          <EnumSelect v-model="form.pay_type" :options="TEMP_PAY_TYPE_OPTIONS" :clearable="false" style="width:100%" />
        </el-form-item>
        <el-form-item v-if="form.emp_type === 'temp' && form.pay_type === 'daily'" label="日工资">
          <el-input-number v-model="form.daily_rate" :min="0" :step="10" :precision="2" controls-position="right" style="width:100%" />
        </el-form-item>
        <el-form-item label="所属部门">
          <el-select
            v-model="form.dept_ids"
            multiple
            filterable
            collapse-tags
            collapse-tags-tooltip
            placeholder="可选择多个部门"
            style="width:100%"
          >
            <el-option v-for="opt in deptOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
          <p class="form-tip-inline">员工可同时归属多个部门（含车间节点），权限为全部所属部门有效权限的并集。</p>
        </el-form-item>
        <el-form-item label="部门基础角色">
          <div v-if="deptBaseRoles.length" class="role-readonly">
            <el-tag v-for="r in deptBaseRoles" :key="'db'+r.id" size="small" type="info">{{ r.name || r.code }}</el-tag>
          </div>
          <p v-else class="form-tip-inline">所选部门暂无基础角色，请到「公司架构」配置。</p>
        </el-form-item>
        <el-form-item v-if="editingUserId" label="个人额外角色">
          <el-select v-model="extraRoleIds" multiple filterable collapse-tags placeholder="可选，部门权限之外" style="width:100%">
            <el-option v-for="r in roles" :key="'er'+r.id" :label="`${r.name || r.code}`" :value="Number(r.id)" />
          </el-select>
          <p class="form-tip-inline">开户后可改；数据范围跟角色走，不按人单独配。</p>
        </el-form-item>
        <el-form-item v-if="form.dept_ids.length > 1" label="主部门">
          <el-select v-model="form.primary_dept_id" placeholder="报表/调动默认部门" style="width:100%">
            <el-option
              v-for="id in form.dept_ids"
              :key="id"
              :label="deptMap[id] || `#${id}`"
              :value="id"
            />
          </el-select>
        </el-form-item>
        <el-form-item v-else-if="form.dept_ids.length === 1" label="主部门">
          <span class="badge-readonly">{{ deptMap[form.dept_ids[0]] || form.dept_ids[0] }}</span>
        </el-form-item>
        <el-divider content-position="left">工资发放（与财务工人信息同源）</el-divider>
        <el-form-item label="银行卡">
          <el-input v-model="form.bank_account" placeholder="工资卡号，可选" maxlength="64" show-word-limit />
        </el-form-item>
        <el-form-item label="税号">
          <el-input v-model="form.tax_no" placeholder="可选" maxlength="64" />
        </el-form-item>
        <el-form-item label="工种备注">
          <el-input v-model="form.job_title" placeholder="选填，如 去皮工；不影响权限与计件" />
        </el-form-item>
        <el-form-item v-if="form.badge_code" label="工牌">
          <span class="badge-readonly">{{ form.badge_code }}</span>
          <el-button link type="primary" style="margin-left:8px" @click="openBadge({ id: editingId, ...form })">预览</el-button>
        </el-form-item>
        <el-form-item label="状态">
          <EnumSelect v-model="form.status" :options="EMP_STATUS_OPTIONS" :clearable="false" style="width:100%" />
        </el-form-item>
        <el-divider content-position="left">
          <el-button link type="primary" @click="showOrgAdvanced = !showOrgAdvanced">
            {{ showOrgAdvanced ? '收起班组设置' : '高级：班组' }}
          </el-button>
        </el-divider>
        <template v-if="showOrgAdvanced">
          <el-form-item label="班组">
            <TeamSelect
              v-model="form.team_id"
              :dept-id="formWorkshopDeptId"
              allow-zero
              zero-label="未设置"
              style="width:100%"
            />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importDlg" title="导入员工 CSV" width="720px" destroy-on-close>
      <p class="desc">必填：姓名、手机、身份证。用工类型可填计件工/临时工/固定工/职能。失败行会回执行号和原因，成功行会写入员工档案。</p>
      <div class="row" style="margin-bottom:8px">
        <el-button size="small" @click="downloadImportTemplate">下载模板</el-button>
        <el-button size="small" @click="importText = importTemplate">填入模板</el-button>
        <label class="el-button el-button--small">
          选择文件
          <input type="file" accept=".csv,text/csv" hidden @change="onImportFile" />
        </label>
      </div>
      <el-input v-model="importText" type="textarea" :rows="10" placeholder="粘贴 CSV" />
      <el-table v-if="importErrors.length" :data="importErrors" size="small" style="margin-top:12px">
        <el-table-column prop="line" label="行号" width="70" />
        <el-table-column prop="name" label="姓名" width="100" />
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="error" label="原因" min-width="180" />
      </el-table>
      <template #footer>
        <el-button @click="importDlg = false">关闭</el-button>
        <el-button type="primary" :loading="importBusy" @click="submitImport">开始导入</el-button>
      </template>
    </el-dialog>

    <BadgePrintSheet
      v-model="printSheetOpen"
      :employees="printRows"
      :auto-print="printAuto"
      :allow-regenerate="printRows.length === 1"
      @regenerate="regenerateBadge"
    />

    <el-dialog v-model="accountDlg" title="开通登录账号" width="480px" destroy-on-close>
      <el-form label-width="100px">
        <el-form-item label="登录名"><el-input v-model="accountForm.login_name" /></el-form-item>
        <el-form-item label="初始密码">
          <el-input v-model="accountForm.password" placeholder="留空则用身份证后 6 位" />
        </el-form-item>
        <el-form-item label="个人额外角色">
          <el-select v-model="accountForm.role_ids" multiple filterable style="width:100%">
            <el-option v-for="r in roles" :key="String(r.id)" :label="`${r.name || r.code || r.id}`" :value="Number(r.id)" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="accountDlg = false">取消</el-button>
        <el-button type="primary" @click="saveAccount">开通</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.emp { background: #fff; padding: 16px 18px; border-radius: 10px; border: 1px solid #e2e8ee; }
.page-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 4px; }
.title { margin: 0 0 4px; font-size: 18px; font-weight: 600; color: #1f2a33; }
.desc { color: #5c6b75; font-size: 13px; margin: 0 0 12px; line-height: 1.5; max-width: 640px; }
.head-meta { flex-shrink: 0; padding-top: 2px; }
.meta-pill {
  display: inline-block;
  padding: 4px 10px;
  border-radius: 999px;
  background: #eef6f1;
  color: #2f6b4f;
  font-size: 12px;
  font-weight: 500;
}
.row { display: flex; gap: 8px; margin-bottom: 14px; flex-wrap: wrap; align-items: center; }
.search-input { width: 260px; max-width: 100%; }
.stats { display: grid; grid-template-columns: repeat(5, minmax(96px, 1fr)); gap: 10px; margin-bottom: 14px; }
.stat { background: #f6f8fa; border: 1px solid #e8eef2; border-radius: 8px; padding: 10px 12px; }
.stat.ok { background: #eef6f1; border-color: #d5eade; }
.stat.warn { background: #fff7f0; border-color: #f0e0d0; }
.stat .label { font-size: 12px; color: #6b7a85; }
.stat .value { font-size: 20px; font-weight: 600; font-variant-numeric: tabular-nums; color: #1f2a33; }
.muted { color: #98a2a8; }
.center { text-align: center; }
.name-cell { display: flex; align-items: baseline; gap: 8px; }
.name { font-weight: 500; color: #1f2a33; }
.id-hint { font-size: 12px; color: #98a2a8; }
.emp-table :deep(.el-table__header th) { background: #f6f8fa; color: #4a5a66; font-weight: 600; }
.badge-readonly { font-size: 13px; font-weight: 600; }
.form-tip { margin: 0 0 12px; font-size: 13px; color: #5c6b75; background: #f6f8fa; padding: 8px 10px; border-radius: 6px; }
.form-tip-inline { margin: 6px 0 0; font-size: 12px; color: #8a9aa3; line-height: 1.5; }
.role-readonly { display: flex; flex-wrap: wrap; gap: 6px; }
.draft-card { margin-bottom: 14px; border: 1px solid #e8eef2; }
.draft-head { display: flex; flex-direction: column; gap: 2px; }
.draft-head small { font-size: 12px; color: #8a9aa3; font-weight: 400; }
@media (max-width: 720px) {
  .stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
