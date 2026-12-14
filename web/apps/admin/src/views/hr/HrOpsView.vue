<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { hrApi, LEAVE_TYPE_OPTIONS, OVERTIME_BIZ_OPTIONS } from '@erp/shared'
import { EmployeeSelect, WorkshopSelect, CustomerSelect, EnumSelect } from '../../components/select'
import TableOrCards from '../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../components/mobile/MobileDataCards.vue'
import GeofenceEditorDialog from '../../components/hr/GeofenceEditorDialog.vue'

type Row = Record<string, unknown>
const props = defineProps<{ module: string }>()

const HR_STATUS_ZH: Record<string, string> = {
  active: '启用',
  inactive: '停用',
  draft: '草稿',
  pending: '待审批',
  approved: '已批准',
  rejected: '已驳回',
  cancelled: '已撤销',
  canceled: '已撤销',
  open: '进行中',
  done: '已完成',
  left: '已离职',
}

const HR_SOURCE_ZH: Record<string, string> = {
  punch: '打卡',
  patch: '补卡',
  manual: '手工',
}

function hrStatusLabel(v: unknown): string {
  const s = String(v ?? '').trim()
  if (!s) return '—'
  return HR_STATUS_ZH[s] || s
}

function hrSourceLabel(v: unknown): string {
  const s = String(v ?? '').trim()
  if (!s) return '—'
  return HR_SOURCE_ZH[s] || s
}

const offboardCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'id', label: '单号' },
  { prop: 'offboard_date', label: '离职日' },
  { prop: 'emp_no', label: '工号' },
  { prop: 'reason', label: '原因' },
  { prop: 'revoke_permission', label: '收回权限' },
  { prop: 'status_label', label: '状态' },
]
const shiftCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'code', label: '编码' },
  { prop: 'slots_label', label: '时段' },
  { prop: 'late_minutes', label: '迟到(分)' },
  { prop: 'early_minutes', label: '早退(分)' },
  { prop: 'is_default_label', label: '默认班次' },
  { prop: 'geofence_label', label: '打卡范围' },
  { prop: 'require_geofence_label', label: '围栏打卡' },
  { prop: 'workshop_dept_id', label: '车间' },
  { prop: 'status_label', label: '状态' },
]

function shiftSlotsLabel(row: Row): string {
  const amS = String(row.am_start || row.start_time || '').slice(0, 5)
  const amE = String(row.am_end || '').slice(0, 5)
  const restS = String(row.rest_start || '').slice(0, 5)
  const restE = String(row.rest_end || '').slice(0, 5)
  const pmS = String(row.pm_start || '').slice(0, 5)
  const pmE = String(row.pm_end || row.end_time || '').slice(0, 5)
  const parts: string[] = []
  if (amS && amE) parts.push(`${amS}-${amE}`)
  else if (amS) parts.push(amS)
  if (restS && restE) parts.push(`休 ${restS}-${restE}`)
  if (pmS && pmE) parts.push(`${pmS}-${pmE}`)
  else if (!amE && row.end_time) parts.push(String(row.end_time).slice(0, 5))
  return parts.join(' / ') || '-'
}
const attRecordCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'check_in_at', label: '上班' },
  { prop: 'check_out_at', label: '下班' },
  { prop: 'shift_id', label: '班次' },
  { prop: 'exception_label', label: '异常' },
  { prop: 'source_label', label: '来源' },
]
const leaveCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'name', label: '姓名' },
  { prop: 'leave_type', label: '类型' },
  { prop: 'days', label: '天数' },
  { prop: 'start_at', label: '开始' },
  { prop: 'end_at', label: '结束' },
  { prop: 'status_label', label: '状态' },
]
const otCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'name', label: '姓名' },
  { prop: 'biz_type', label: '类型' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'minutes', label: '分钟' },
  { prop: 'status_label', label: '状态' },
  { prop: 'remark', label: '备注' },
]
const monthStatCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'year', label: '年' },
  { prop: 'month', label: '月' },
  { prop: 'work_days', label: '出勤天' },
  { prop: 'late_times', label: '迟到次' },
  { prop: 'early_times', label: '早退次' },
  { prop: 'ot_hours', label: '加班时' },
  { prop: 'leave_days', label: '请假天' },
]
const schemeCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'id', label: 'ID' },
  { prop: 'status_label', label: '状态' },
]

function withStatusLabel(rows: Row[]): Row[] {
  return rows.map((r) => ({
    ...r,
    status_label: hrStatusLabel(r.status),
    source_label: hrSourceLabel(r.source),
  }))
}
const perfResultCols: MobileCardColumn[] = [
  { prop: 'period', label: '周期', primary: true },
  { prop: 'scheme_id', label: '方案' },
  { prop: 'employee_id', label: '员工ID' },
  { prop: 'score', label: '得分' },
  { prop: 'amount', label: '金额' },
]
const attPerfCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'period', label: '周期' },
  { prop: 'attendance_score', label: '考勤分' },
  { prop: 'perf_score', label: '绩效分' },
  { prop: 'summary_json', label: '摘要' },
]
const visitCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'customer_id', label: '客户ID' },
  { prop: 'visit_at', label: '时间' },
  { prop: 'location', label: '地点' },
  { prop: 'content', label: '内容' },
]
const memoCols: MobileCardColumn[] = [
  { prop: 'title', label: '标题', primary: true },
  { prop: 'biz_date', label: '日期' },
  { prop: 'content', label: '内容' },
]
const journalCols: MobileCardColumn[] = [
  { prop: 'name', label: '姓名', primary: true },
  { prop: 'emp_no', label: '工号' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'content', label: '内容' },
  { prop: 'created_at', label: '创建时间' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const shifts = ref<Row[]>([])
const geofenceOptions = ref<Row[]>([])
const schemes = ref<Row[]>([])
const stats = ref<Row | null>(null)
const summary = ref<Row>({})
const monthSummary = ref<Row>({})

async function loadGeofenceOptions() {
  try {
    const res = await hrApi.geofences()
    geofenceOptions.value = ((res.data as { list?: Row[] })?.list) || []
  } catch {
    geofenceOptions.value = []
  }
}

const geoCreateDlg = ref(false)

function openCreateGeofenceFromShift() {
  geoCreateDlg.value = true
}

async function onGeofenceCreatedFromShift(payload: { id: number; name: string; created: boolean }) {
  await loadGeofenceOptions()
  const id = Number(payload.id)
  if (!Number.isFinite(id) || id <= 0) return
  const cur = Array.isArray(form.geofence_ids)
    ? (form.geofence_ids as unknown[]).map((x) => Number(x)).filter((x) => x > 0)
    : []
  if (!cur.includes(id)) {
    form.geofence_ids = [...cur, id]
  }
}

const form = reactive<Row>({})
const dlg = ref(false)
const editingId = ref<number | null>(null)

function today() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function shiftName(id: unknown) {
  const s = shifts.value.find((x) => Number(x.id) === Number(id))
  return s ? String(s.name) : String(id || '')
}

async function load() {
  loading.value = true
  try {
    const m = props.module
    if (m === '离职登记') {
      const res = await hrApi.offboards()
      list.value = withStatusLabel(((res.data as { list?: Row[] })?.list) || [])
      summary.value = ((res.data as { summary?: Row })?.summary) || {}
    } else if (m === '班次管理') {
      const [res] = await Promise.all([hrApi.shifts(), loadGeofenceOptions()])
      list.value = withStatusLabel(((res.data as { list?: Row[] })?.list) || []).map((r) => ({
        ...r,
        slots_label: shiftSlotsLabel(r),
        geofence_label: String(r.geofence_label || (Array.isArray(r.geofence_names) ? (r.geofence_names as string[]).join('、') : '') || '—'),
        require_geofence_label: r.require_geofence === true || r.require_geofence === 1 ? '已开启' : '未开启',
        is_default_label: r.is_default === true || r.is_default === 1 ? '是' : '否',
      }))
      shifts.value = list.value
    } else if (m === '考勤明细') {
      const [r, s] = await Promise.all([hrApi.attendanceRecords(), hrApi.shifts()])
      list.value = withStatusLabel(((r.data as { list?: Row[] })?.list) || [])
      shifts.value = ((s.data as { list?: Row[] })?.list) || []
    } else if (m === '请假管理') {
      const res = await hrApi.leaveRequests()
      list.value = withStatusLabel(((res.data as { list?: Row[] })?.list) || [])
    } else if (m === '加班补卡统计') {
      const [r, st] = await Promise.all([hrApi.overtimePatches(), hrApi.overtimeStats()])
      list.value = withStatusLabel(((r.data as { list?: Row[] })?.list) || [])
      stats.value = (st.data as Row) || null
    } else if (m === '考勤月度统计') {
      const res = await hrApi.monthStats()
      list.value = ((res.data as { list?: Row[] })?.list) || []
      monthSummary.value = ((res.data as { summary?: Row })?.summary) || {}
    } else if (m === '绩效管理') {
      const [sc, rs] = await Promise.all([hrApi.perfSchemes(), hrApi.perfResults()])
      schemes.value = withStatusLabel(((sc.data as { list?: Row[] })?.list) || [])
      list.value = ((rs.data as { list?: Row[] })?.list) || []
    } else if (m === '考勤绩效汇总') {
      const res = await hrApi.attPerfSummaries()
      list.value = ((res.data as { list?: Row[] })?.list) || []
    } else if (m === '外访明细') {
      const res = await hrApi.visits()
      list.value = ((res.data as { list?: Row[] })?.list) || []
    } else if (m === '备忘录管理') {
      const res = await hrApi.memos()
      list.value = ((res.data as { list?: Row[] })?.list) || []
    } else if (m === '员工日志') {
      const res = await hrApi.journals()
      list.value = ((res.data as { list?: Row[] })?.list) || []
    }
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  const m = props.module
  Object.keys(form).forEach((k) => delete form[k])
  if (m === '离职登记') Object.assign(form, { employee_id: null, offboard_date: today(), reason: '', revoke_permission: true })
  else if (m === '班次管理') {
    void loadGeofenceOptions()
    Object.assign(form, {
      code: `S${Date.now().toString().slice(-4)}`,
      name: '',
      am_start: '08:00',
      am_end: '12:00',
      rest_start: '12:00',
      rest_end: '13:30',
      pm_start: '13:30',
      pm_end: '18:00',
      start_time: '08:00',
      end_time: '18:00',
      late_minutes: 10,
      early_minutes: 10,
      is_default: false,
      geofence_ids: [] as number[],
      require_geofence: false,
      workshop_dept_id: 0,
    })
  }
  else if (m === '考勤明细') Object.assign(form, { employee_id: null, biz_date: today(), punch_type: 'in', punch_mode: 'punch', shift_id: shifts.value[0] ? Number(shifts.value[0].id) : null })
  else if (m === '请假管理') Object.assign(form, { employee_id: null, leave_type: 'annual', start_at: `${today()} 09:00:00`, end_at: `${today()} 18:00:00`, remark: '' })
  else if (m === '加班补卡统计') Object.assign(form, { employee_id: null, biz_type: 'overtime', biz_date: today(), minutes: 60, remark: '' })
  else if (m === '绩效管理') Object.assign(form, { mode: 'result', scheme_id: schemes.value[0] ? Number(schemes.value[0].id) : null, employee_id: null, period: today().slice(0, 7), score: 80, amount: 0, name: '', scheme_json: '{}' })
  else if (m === '外访明细') Object.assign(form, { employee_id: null, customer_id: null, visit_at: `${today()} 10:00:00`, content: '', location: '' })
  else if (m === '备忘录管理') Object.assign(form, { title: '', content: '', biz_date: today() })
  else if (m === '员工日志') Object.assign(form, { employee_id: null, biz_date: today(), content: '' })
  else if (m === '考勤月度统计' || m === '考勤绩效汇总') Object.assign(form, { period: today().slice(0, 7) })
  dlg.value = true
}

function openEdit(row: Row) {
  editingId.value = Number(row.id)
  Object.keys(form).forEach((k) => delete form[k])
  Object.assign(form, { ...row })
  if (props.module === '班次管理') {
    void loadGeofenceOptions()
    const amS = String(row.am_start || row.start_time || '08:00').slice(0, 5)
    const amE = String(row.am_end || (row.pm_end ? '12:00' : row.end_time) || '12:00').slice(0, 5)
    form.am_start = amS
    form.am_end = amE
    form.rest_start = row.rest_start ? String(row.rest_start).slice(0, 5) : ''
    form.rest_end = row.rest_end ? String(row.rest_end).slice(0, 5) : ''
    form.pm_start = row.pm_start ? String(row.pm_start).slice(0, 5) : ''
    form.pm_end = row.pm_end ? String(row.pm_end).slice(0, 5) : ''
    form.geofence_ids = Array.isArray(row.geofence_ids)
      ? (row.geofence_ids as unknown[]).map((x) => Number(x)).filter((x) => x > 0)
      : []
    form.require_geofence = row.require_geofence === true || row.require_geofence === 1
    form.late_minutes = Number(row.late_minutes ?? 10)
    form.early_minutes = Number(row.early_minutes ?? 10)
    form.is_default = row.is_default === true || row.is_default === 1
  }
  dlg.value = true
}

async function save() {
  const m = props.module
  let res
  if (m === '离职登记') res = await hrApi.createOffboard({ ...form })
  else if (m === '班次管理') {
    if (editingId.value) res = await hrApi.updateShift(editingId.value, { ...form })
    else res = await hrApi.createShift({ ...form })
  } else if (m === '考勤明细') {
    const mode = String(form.punch_mode || 'punch')
    const body: Record<string, unknown> = {
      employee_id: form.employee_id,
      biz_date: form.biz_date,
      punch_type: form.punch_type,
      shift_id: form.shift_id,
    }
    if (mode === 'punch') {
      try {
        const pos = await new Promise<GeolocationPosition>((resolve, reject) => {
          if (!navigator.geolocation) return reject(new Error('浏览器不支持定位'))
          navigator.geolocation.getCurrentPosition(resolve, reject, {
            enableHighAccuracy: true,
            timeout: 12000,
            maximumAge: 0,
          })
        })
        body.lat = pos.coords.latitude
        body.lng = pos.coords.longitude
        body.accuracy_m = pos.coords.accuracy
      } catch {
        // 定位失败仍提交；若基础设置开启「打卡须在围栏内」则由服务端拒绝
      }
      res = await hrApi.punch(body)
    } else {
      res = await hrApi.patchAttendance(body)
    }
    if (res && res.code !== 1) {
      const msg = String(res.msg || '')
      if (msg.includes('OUT_OF_GEOFENCE')) return ElMessage.error('不在可打卡范围内')
      if (msg.includes('LOCATION_REQUIRED')) return ElMessage.error('缺少定位（可在班次关闭「围栏打卡」，或改用补卡）')
      if (msg.includes('GEOFENCE_NOT_CONFIGURED')) return ElMessage.error('未配置可打卡范围（可在班次关闭「围栏打卡」或关联围栏）')
    }
  } else if (m === '请假管理') res = await hrApi.createLeave({ ...form })
  else if (m === '加班补卡统计') res = await hrApi.createOvertimePatch({ ...form })
  else if (m === '绩效管理') {
    if (form.mode === 'scheme') res = await hrApi.createPerfScheme({ name: form.name, scheme_json: form.scheme_json })
    else res = await hrApi.createPerfResult({ ...form })
  } else if (m === '外访明细') {
    if (editingId.value) res = await hrApi.updateVisit(editingId.value, { ...form })
    else res = await hrApi.createVisit({ ...form })
  } else if (m === '备忘录管理') {
    if (editingId.value) res = await hrApi.updateMemo(editingId.value, { ...form })
    else res = await hrApi.createMemo({ ...form })
  } else if (m === '员工日志') res = await hrApi.createJournal({ ...form })
  else if (m === '考勤月度统计') {
    const p = String(form.period || '')
    const [y, mo] = p.split('-').map(Number)
    res = await hrApi.recalcMonthStats({ year: y, month: mo })
  } else if (m === '考勤绩效汇总') res = await hrApi.recalcAttPerf({ period: form.period })
  else return
  if (!res || res.code !== 1) {
    const msg = String(res?.msg || '')
    if (msg.includes('LAST_DEFAULT_SHIFT')) return ElMessage.error('至少保留一条默认打卡班次')
    if (msg.includes('INVALID_LEAVE_RANGE')) return ElMessage.error('请假结束时间不能早于开始时间')
    return ElMessage.error(res?.msg || '失败')
  }
  ElMessage.success(m === '考勤月度统计' ? '已重算' : '已保存')
  dlg.value = false
  await load()
}

async function confirmOffboard(row: Row, force = false) {
  if (!force) await ElMessageBox.confirm('确认离职？将冻结账号并收回权限（若勾选）。未归还工具将拦截。', '离职确认')
  const res = await hrApi.confirmOffboard(Number(row.id), force ? { force: true } : {})
  if (res.code !== 1) {
    const msg = String(res.msg || '')
    if (msg.startsWith('OPEN_TOOLS:')) {
      const n = msg.split(':')[1]
      try {
        await ElMessageBox.confirm(`该员工仍有 ${n} 笔未归还工具，是否强制确认离职？`, '工具未还')
        return confirmOffboard(row, true)
      } catch {
        return
      }
    }
    return ElMessage.error(res.msg)
  }
  ElMessage.success('已确认离职')
  await load()
}

async function cancelLeave(row: Row) {
  const res = await hrApi.cancelLeave(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已撤销')
  await load()
}

async function approveLeave(row: Row) {
  const res = await hrApi.approveLeave(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已批准')
  await load()
}

async function rejectLeave(row: Row) {
  const res = await hrApi.rejectLeave(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已驳回')
  await load()
}

async function approveOT(row: Row) {
  const res = await hrApi.approveOvertime(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已批准')
  await load()
}

async function rejectOT(row: Row) {
  const res = await hrApi.rejectOvertime(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已驳回')
  await load()
}

async function cancelOT(row: Row) {
  const res = await hrApi.cancelOvertime(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已撤销')
  await load()
}

async function removeShift(row: Row) {
  await ElMessageBox.confirm('停用该班次？', '提示')
  const res = await hrApi.removeShift(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  await load()
}

async function removeMemo(row: Row) {
  await ElMessageBox.confirm('删除该备忘？', '提示')
  const res = await hrApi.removeMemo(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  await load()
}

const primaryBtn = () => {
  if (props.module === '考勤月度统计') return '重算月统'
  if (props.module === '考勤绩效汇总') return '重算汇总'
  if (props.module === '考勤明细') return '打卡或补卡'
  return '新建'
}

watch(() => props.module, load)
onMounted(load)
</script>

<template>
  <div v-loading="loading" class="hr-ops">
    <h2 class="title">{{ module }}</h2>
    <p class="desc">工厂人事工作台：迟到/早退阈值在「班次管理」配置；请假/加班可审批，月统按班次阈值与日历天汇总。</p>

    <div v-if="module === '离职登记' && summary" class="stats">
      <div class="stat"><div class="label">草稿</div><div class="value">{{ summary.draft ?? 0 }}</div></div>
      <div class="stat ok"><div class="label">已确认</div><div class="value">{{ summary.confirmed ?? 0 }}</div></div>
    </div>
    <div v-if="module === '加班补卡统计' && stats" class="stats">
      <div class="stat ok"><div class="label">已批准(时)</div><div class="value">{{ Number(stats.approved_hours ?? stats.total_hours ?? 0).toFixed(1) }}</div></div>
      <div class="stat"><div class="label">待审(时)</div><div class="value">{{ Number(stats.pending_hours || 0).toFixed(1) }}</div></div>
    </div>
    <div v-if="module === '考勤月度统计' && monthSummary && monthSummary.work_days != null" class="stats month-stats">
      <div class="stat"><div class="label">出勤天</div><div class="value">{{ monthSummary.work_days ?? 0 }}</div></div>
      <div class="stat"><div class="label">迟到次</div><div class="value">{{ monthSummary.late_times ?? 0 }}</div></div>
      <div class="stat"><div class="label">早退次</div><div class="value">{{ monthSummary.early_times ?? 0 }}</div></div>
      <div class="stat ok"><div class="label">加班时</div><div class="value">{{ Number(monthSummary.ot_hours || 0).toFixed(1) }}</div></div>
      <div class="stat"><div class="label">请假天</div><div class="value">{{ monthSummary.leave_days ?? 0 }}</div></div>
      <div class="stat"><div class="label">缺卡天</div><div class="value">{{ monthSummary.missing_punch_days ?? 0 }}</div></div>
    </div>

    <div class="row">
      <el-button type="primary" @click="openCreate">{{ primaryBtn() }}</el-button>
      <el-button @click="load">刷新</el-button>
    </div>

    <TableOrCards v-if="module === '离职登记'" :data="list" :loading="loading" :columns="offboardCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="id" label="单号" width="70" />
        <el-table-column prop="offboard_date" label="离职日" width="110" />
        <el-table-column prop="emp_no" label="工号" width="110" />
        <el-table-column prop="name" label="姓名" />
        <el-table-column prop="reason" label="原因" />
        <el-table-column label="收回权限" width="90">
          <template #default="{ row }">{{ row.revoke_permission ? '是' : '否' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">{{ row.status_label || hrStatusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="110">
          <template #default="{ row }">
            <el-button v-if="row.status === 'draft'" link type="danger" @click="confirmOffboard(row)">确认离职</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #actions="{ row }">
        <el-button v-if="row.status === 'draft'" link type="danger" @click="confirmOffboard(row)">确认离职</el-button>
      </template>
    </TableOrCards>

    <TableOrCards v-else-if="module === '班次管理'" :data="list" :loading="loading" :columns="shiftCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="code" label="编码" width="100" />
        <el-table-column prop="name" label="名称" width="120" />
        <el-table-column label="时段" min-width="220">
          <template #default="{ row }">{{ shiftSlotsLabel(row) }}</template>
        </el-table-column>
        <el-table-column prop="late_minutes" label="迟到(分)" width="90" align="center" />
        <el-table-column prop="early_minutes" label="早退(分)" width="90" align="center" />
        <el-table-column label="默认" width="80" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.is_default === true || row.is_default === 1" size="small" type="success">默认</el-tag>
            <span v-else class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="打卡范围" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">{{ row.geofence_label || '—' }}</template>
        </el-table-column>
        <el-table-column label="围栏打卡" width="100" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="row.require_geofence === true || row.require_geofence === 1 ? 'success' : 'info'">
              {{ row.require_geofence === true || row.require_geofence === 1 ? '已开启' : '未开启' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="workshop_dept_id" label="车间" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">{{ row.status_label || hrStatusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="removeShift(row)">停用</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #actions="{ row }">
        <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
        <el-button link type="danger" @click="removeShift(row)">停用</el-button>
      </template>
    </TableOrCards>

    <TableOrCards v-else-if="module === '考勤明细'" :data="list" :loading="loading" :columns="attRecordCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="biz_date" label="日期" width="110" />
        <el-table-column prop="check_in_at" label="上班" />
        <el-table-column prop="check_out_at" label="下班" />
        <el-table-column label="班次" width="100">
          <template #default="{ row }">{{ shiftName(row.shift_id) }}</template>
        </el-table-column>
        <el-table-column label="异常" min-width="120">
          <template #default="{ row }">
            <el-tag v-if="row.exception_label" size="small" type="warning">{{ row.exception_label }}</el-tag>
            <span v-else class="muted">正常</span>
          </template>
        </el-table-column>
        <el-table-column label="来源" width="90">
          <template #default="{ row }">{{ row.source_label || hrSourceLabel(row.source) }}</template>
        </el-table-column>
      </el-table>
    </TableOrCards>

    <TableOrCards v-else-if="module === '请假管理'" :data="list" :loading="loading" :columns="leaveCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="doc_no" label="单号" width="140" />
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="leave_type" label="类型" width="90" />
        <el-table-column prop="days" label="天数" width="70" align="center" />
        <el-table-column prop="start_at" label="开始" />
        <el-table-column prop="end_at" label="结束" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">{{ row.status_label || hrStatusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <template v-if="row.status === 'pending' || row.status === 'draft'">
              <el-button link type="success" @click="approveLeave(row)">批准</el-button>
              <el-button link type="warning" @click="rejectLeave(row)">驳回</el-button>
              <el-button link type="danger" @click="cancelLeave(row)">撤销</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>
      <template #actions="{ row }">
        <template v-if="row.status === 'pending' || row.status === 'draft'">
          <el-button link type="success" @click="approveLeave(row)">批准</el-button>
          <el-button link type="warning" @click="rejectLeave(row)">驳回</el-button>
          <el-button link type="danger" @click="cancelLeave(row)">撤销</el-button>
        </template>
      </template>
    </TableOrCards>

    <TableOrCards v-else-if="module === '加班补卡统计'" :data="list" :loading="loading" :columns="otCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="doc_no" label="单号" width="140" />
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="biz_type" label="类型" width="90" />
        <el-table-column prop="biz_date" label="日期" width="110" />
        <el-table-column prop="minutes" label="分钟" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">{{ row.status_label || hrStatusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" />
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <template v-if="row.status === 'pending' || row.status === 'draft'">
              <el-button link type="success" @click="approveOT(row)">批准</el-button>
              <el-button link type="warning" @click="rejectOT(row)">驳回</el-button>
              <el-button link type="danger" @click="cancelOT(row)">撤销</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>
      <template #actions="{ row }">
        <template v-if="row.status === 'pending' || row.status === 'draft'">
          <el-button link type="success" @click="approveOT(row)">批准</el-button>
          <el-button link type="warning" @click="rejectOT(row)">驳回</el-button>
          <el-button link type="danger" @click="cancelOT(row)">撤销</el-button>
        </template>
      </template>
    </TableOrCards>

    <TableOrCards v-else-if="module === '考勤月度统计'" :data="list" :loading="loading" :columns="monthStatCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="year" label="年" width="70" />
        <el-table-column prop="month" label="月" width="60" />
        <el-table-column prop="work_days" label="出勤天" width="90" />
        <el-table-column prop="late_times" label="迟到次" width="90" />
        <el-table-column prop="early_times" label="早退次" width="90" />
        <el-table-column prop="ot_hours" label="加班时" width="90" />
        <el-table-column prop="leave_days" label="请假天" width="90" />
      </el-table>
    </TableOrCards>

    <template v-else-if="module === '绩效管理'">
      <h3 class="sub">绩效方案</h3>
      <TableOrCards :data="schemes" :loading="loading" :columns="schemeCols" style="margin-bottom:12px">
        <el-table :data="schemes" border size="small">
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column prop="name" label="名称" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">{{ row.status_label || hrStatusLabel(row.status) }}</template>
          </el-table-column>
        </el-table>
      </TableOrCards>
      <h3 class="sub">绩效结果</h3>
      <TableOrCards :data="list" :loading="loading" :columns="perfResultCols">
        <el-table :data="list" border stripe>
          <el-table-column prop="scheme_id" label="方案" width="80" />
          <el-table-column prop="employee_id" label="员工ID" width="80" />
          <el-table-column prop="period" label="周期" width="100" />
          <el-table-column prop="score" label="得分" width="80" />
          <el-table-column prop="amount" label="金额" width="100" />
        </el-table>
      </TableOrCards>
    </template>

    <TableOrCards v-else-if="module === '考勤绩效汇总'" :data="list" :loading="loading" :columns="attPerfCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="period" label="周期" width="110" />
        <el-table-column prop="attendance_score" label="考勤分" width="100" />
        <el-table-column prop="perf_score" label="绩效分" width="100" />
        <el-table-column prop="summary_json" label="摘要" />
      </el-table>
    </TableOrCards>

    <TableOrCards v-else-if="module === '外访明细'" :data="list" :loading="loading" :columns="visitCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="customer_id" label="客户ID" width="90" />
        <el-table-column prop="visit_at" label="时间" width="160" />
        <el-table-column prop="location" label="地点" width="120" />
        <el-table-column prop="content" label="内容" />
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #actions="{ row }">
        <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
      </template>
    </TableOrCards>

    <TableOrCards v-else-if="module === '备忘录管理'" :data="list" :loading="loading" :columns="memoCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="biz_date" label="日期" width="110" />
        <el-table-column prop="content" label="内容" />
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="removeMemo(row)">删</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #actions="{ row }">
        <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
        <el-button link type="danger" @click="removeMemo(row)">删</el-button>
      </template>
    </TableOrCards>

    <TableOrCards v-else-if="module === '员工日志'" :data="list" :loading="loading" :columns="journalCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="emp_no" label="工号" width="100" />
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="biz_date" label="日期" width="110" />
        <el-table-column prop="content" label="内容" />
        <el-table-column prop="created_at" label="创建时间" width="160" />
      </el-table>
    </TableOrCards>

    <el-dialog v-model="dlg" :title="editingId ? `编辑 · ${module}` : module" width="520px">
      <el-form label-width="100px">
        <template v-if="module === '离职登记'">
          <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
          <el-form-item label="离职日"><el-date-picker v-model="form.offboard_date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
          <el-form-item label="原因"><el-input v-model="form.reason" /></el-form-item>
          <el-form-item label="收回权限"><el-switch v-model="form.revoke_permission" /></el-form-item>
        </template>
        <template v-else-if="module === '班次管理'">
          <el-form-item v-if="!editingId" label="编码"><el-input v-model="form.code" /></el-form-item>
          <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
          <el-form-item label="上午上班" required>
            <div class="time-pair">
              <el-time-picker v-model="form.am_start" value-format="HH:mm" format="HH:mm" placeholder="开始" style="width:100%" />
              <span class="sep">至</span>
              <el-time-picker v-model="form.am_end" value-format="HH:mm" format="HH:mm" placeholder="结束" style="width:100%" />
            </div>
          </el-form-item>
          <el-form-item label="休息">
            <div class="time-pair">
              <el-time-picker v-model="form.rest_start" value-format="HH:mm" format="HH:mm" placeholder="开始" clearable style="width:100%" />
              <span class="sep">至</span>
              <el-time-picker v-model="form.rest_end" value-format="HH:mm" format="HH:mm" placeholder="结束" clearable style="width:100%" />
            </div>
            <div class="hint">仅标注，不参与迟到/早退</div>
          </el-form-item>
          <el-form-item label="下午上班">
            <div class="time-pair">
              <el-time-picker v-model="form.pm_start" value-format="HH:mm" format="HH:mm" placeholder="开始" clearable style="width:100%" />
              <span class="sep">至</span>
              <el-time-picker v-model="form.pm_end" value-format="HH:mm" format="HH:mm" placeholder="结束" clearable style="width:100%" />
            </div>
          </el-form-item>
          <el-form-item label="打卡范围">
            <div class="geofence-pick">
              <el-select
                v-model="form.geofence_ids"
                multiple
                clearable
                filterable
                placeholder="选择关联的打卡范围（可多选）"
                style="flex:1;min-width:0"
              >
                <el-option
                  v-for="g in geofenceOptions"
                  :key="String(g.id)"
                  :label="String(g.name)"
                  :value="Number(g.id)"
                />
              </el-select>
              <el-button type="primary" plain @click="openCreateGeofenceFromShift">新建范围</el-button>
            </div>
            <div class="hint">没有合适范围时可点「新建范围」，在本页绘制保存后会自动勾选</div>
          </el-form-item>
          <el-form-item label="迟到阈值">
            <el-input-number v-model="form.late_minutes" :min="0" />
            <div class="hint">超过上班开始时间该分钟数计为迟到</div>
          </el-form-item>
          <el-form-item label="早退阈值">
            <el-input-number v-model="form.early_minutes" :min="0" />
            <div class="hint">早于下班结束时间该分钟数计为早退</div>
          </el-form-item>
          <el-form-item label="默认班次">
            <el-switch v-model="form.is_default" active-text="是" inactive-text="否" />
            <div class="hint">打卡未指定班次时使用；全局仅一条默认</div>
          </el-form-item>
          <el-form-item label="围栏打卡">
            <el-switch v-model="form.require_geofence" active-text="开启" inactive-text="关闭" />
            <div class="hint">开启后，该班次正常打卡须在关联围栏内（补卡不受影响）</div>
          </el-form-item>
          <el-form-item label="车间"><WorkshopSelect v-model="form.workshop_dept_id" style="width:100%" /></el-form-item>
          <el-form-item v-if="editingId" label="状态"><el-select v-model="form.status" style="width:100%"><el-option label="启用" value="active" /><el-option label="停用" value="inactive" /></el-select></el-form-item>
        </template>
        <template v-else-if="module === '考勤明细'">
          <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
          <el-form-item label="日期"><el-date-picker v-model="form.biz_date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
          <el-form-item label="班次"><el-select v-model="form.shift_id" clearable style="width:100%"><el-option v-for="s in shifts" :key="String(s.id)" :label="String(s.name)" :value="Number(s.id)" /></el-select></el-form-item>
          <el-form-item label="类型"><el-select v-model="form.punch_type" style="width:100%"><el-option label="上班打卡" value="in" /><el-option label="下班打卡" value="out" /></el-select></el-form-item>
          <el-form-item label="方式">
            <el-radio-group v-model="form.punch_mode">
              <el-radio label="punch">正常打卡（是否强制围栏见班次「围栏打卡」开关）</el-radio>
              <el-radio label="patch">补卡（不校验围栏）</el-radio>
            </el-radio-group>
          </el-form-item>
        </template>
        <template v-else-if="module === '请假管理'">
          <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
          <el-form-item label="类型"><EnumSelect v-model="form.leave_type" :options="LEAVE_TYPE_OPTIONS" :clearable="false" style="width:100%" /></el-form-item>
          <el-form-item label="开始"><el-date-picker v-model="form.start_at" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" style="width:100%" /></el-form-item>
          <el-form-item label="结束"><el-date-picker v-model="form.end_at" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" style="width:100%" /></el-form-item>
          <el-form-item label="备注"><el-input v-model="form.remark" /></el-form-item>
          <div class="hint">天数按起止日历日计算（含首尾）；批准后计入月统请假天</div>
        </template>
        <template v-else-if="module === '加班补卡统计'">
          <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
          <el-form-item label="类型"><EnumSelect v-model="form.biz_type" :options="OVERTIME_BIZ_OPTIONS" :clearable="false" style="width:100%" /></el-form-item>
          <el-form-item label="日期"><el-date-picker v-model="form.biz_date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
          <el-form-item label="分钟"><el-input-number v-model="form.minutes" :min="0" /></el-form-item>
          <el-form-item label="备注"><el-input v-model="form.remark" /></el-form-item>
          <div class="hint">仅「已批准」且类型为加班的分钟计入月统加班时；待审单独统计</div>
        </template>
        <template v-else-if="module === '考勤月度统计'">
          <el-form-item label="年月"><el-date-picker v-model="form.period" type="month" value-format="YYYY-MM" style="width:100%" /></el-form-item>
        </template>
        <template v-else-if="module === '考勤绩效汇总'">
          <el-form-item label="周期"><el-date-picker v-model="form.period" type="month" value-format="YYYY-MM" style="width:100%" /></el-form-item>
        </template>
        <template v-else-if="module === '绩效管理'">
          <el-form-item label="录入类型"><el-radio-group v-model="form.mode"><el-radio label="result">结果</el-radio><el-radio label="scheme">方案</el-radio></el-radio-group></el-form-item>
          <template v-if="form.mode === 'scheme'">
            <el-form-item label="方案名"><el-input v-model="form.name" /></el-form-item>
          </template>
          <template v-else>
            <el-form-item label="方案"><el-select v-model="form.scheme_id" style="width:100%"><el-option v-for="s in schemes" :key="String(s.id)" :label="String(s.name)" :value="Number(s.id)" /></el-select></el-form-item>
            <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
            <el-form-item label="周期"><el-date-picker v-model="form.period" type="month" value-format="YYYY-MM" style="width:100%" /></el-form-item>
            <el-form-item label="得分"><el-input-number v-model="form.score" :min="0" :max="100" /></el-form-item>
            <el-form-item label="金额"><el-input-number v-model="form.amount" :min="0" /></el-form-item>
          </template>
        </template>
        <template v-else-if="module === '外访明细'">
          <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
          <el-form-item label="客户"><CustomerSelect v-model="form.customer_id" style="width:100%" /></el-form-item>
          <el-form-item label="时间"><el-date-picker v-model="form.visit_at" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" style="width:100%" /></el-form-item>
          <el-form-item label="地点"><el-input v-model="form.location" /></el-form-item>
          <el-form-item label="内容"><el-input v-model="form.content" type="textarea" /></el-form-item>
        </template>
        <template v-else-if="module === '备忘录管理'">
          <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
          <el-form-item label="日期"><el-date-picker v-model="form.biz_date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
          <el-form-item label="内容"><el-input v-model="form.content" type="textarea" /></el-form-item>
        </template>
        <template v-else-if="module === '员工日志'">
          <el-form-item label="员工"><EmployeeSelect v-model="form.employee_id" style="width:100%" /></el-form-item>
          <el-form-item label="日期"><el-date-picker v-model="form.biz_date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
          <el-form-item label="内容"><el-input v-model="form.content" type="textarea" /></el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">取消</el-button>
        <el-button type="primary" @click="save">确定</el-button>
      </template>
    </el-dialog>

    <GeofenceEditorDialog
      v-model="geoCreateDlg"
      mode="create"
      hide-shift-link
      @saved="onGeofenceCreatedFromShift"
    />
  </div>
</template>

<style scoped>
.time-pair { display: flex; align-items: center; gap: 8px; width: 100%; }
.time-pair .sep { flex-shrink: 0; color: #6b7a85; font-size: 13px; }
.geofence-pick { display: flex; align-items: center; gap: 8px; width: 100%; }
.hint { margin-top: 4px; font-size: 12px; color: #8a9aa3; line-height: 1.4; }
.hr-ops { background: #fff; padding: 16px; border-radius: 8px; border: 1px solid #d5dde3; }
.title { margin: 0 0 4px; }
.desc { color: #5c6b75; font-size: 13px; margin: 0 0 12px; }
.row { display: flex; gap: 8px; margin-bottom: 12px; }
.sub { margin: 8px 0; font-size: 14px; }
.stats { display: grid; grid-template-columns: repeat(2, 160px); gap: 10px; margin-bottom: 12px; }
.stats.month-stats { grid-template-columns: repeat(6, minmax(100px, 1fr)); }
.stat { background: #f4f7f9; border: 1px solid #e2e8ec; border-radius: 8px; padding: 10px; }
.stat.ok { background: #eef8f4; }
.muted { color: #8a9aa3; }
.stat .label { font-size: 12px; color: #5c6b75; }
.stat .value { font-size: 20px; font-weight: 600; }
</style>
