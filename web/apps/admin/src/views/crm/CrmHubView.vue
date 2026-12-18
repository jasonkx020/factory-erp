<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { crmApi, useAuthStore } from '@erp/shared'
import { CustomerSelect, UserSelect, ProductSelect } from '../../components/select'
import TableOrCards from '../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../components/mobile/MobileDataCards.vue'
import { PageShell, FilterBar, ListPageLayout } from '../../components/layout'
import CustomerView from './CustomerView.vue'
import CustomerDetailDrawer from './components/CustomerDetailDrawer.vue'

type Row = Record<string, unknown>

const oppCols: MobileCardColumn[] = [
  { prop: 'title', label: '标题', primary: true },
  { prop: 'customer_name', label: '客户' },
  { prop: 'stage', label: '阶段' },
  { prop: 'amount', label: '金额' },
  { prop: 'status', label: '状态' },
  { prop: 'converted_order_id', label: '订单ID' },
]
const followCols: MobileCardColumn[] = [
  { prop: 'customer_name', label: '客户', primary: true },
  { prop: 'follow_type', label: '方式' },
  { prop: 'follow_at', label: '时间' },
  { prop: 'content', label: '内容' },
  { prop: 'next_remind_at', label: '下次提醒' },
]
const assignCols: MobileCardColumn[] = [
  { prop: 'customer_name', label: '客户', primary: true },
  { prop: 'from_user_id', label: '原归属' },
  { prop: 'to_user_id', label: '新归属' },
  { prop: 'assigned_at', label: '时间' },
  { prop: 'lock_flag', label: '锁定' },
  { prop: 'remark', label: '备注' },
]
const protectCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'protect_days', label: '天数' },
  { prop: 'status', label: '状态' },
  { prop: 'release_rule_json', label: '规则' },
]
const releaseCols: MobileCardColumn[] = [
  { prop: 'customer_name', label: '客户', primary: true },
  { prop: 'released_at', label: '时间' },
  { prop: 'from_user_id', label: '原归属' },
  { prop: 'reason', label: '原因' },
]
const inquiryCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '询价单号', primary: true },
  { prop: 'customer_name', label: '客户' },
  { prop: 'status', label: '状态' },
  { prop: 'source', label: '来源' },
  { prop: 'expire_at', label: '有效期' },
  { prop: 'created_at', label: '创建时间' },
]
const importCols: MobileCardColumn[] = [
  { prop: 'file_name', label: '文件', primary: true },
  { prop: 'imported_at', label: '时间' },
  { prop: 'success_count', label: '成功' },
  { prop: 'fail_count', label: '失败' },
  { prop: 'fail_detail_json', label: '失败明细' },
]
const reminderCols: MobileCardColumn[] = [
  { prop: 'content', label: '内容', primary: true },
  { prop: 'remind_at', label: '提醒时间' },
  { prop: 'user_id', label: '用户' },
  { prop: 'ref_id', label: '关联ID' },
  { prop: 'status', label: '状态' },
]

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const drawerOpen = ref(false)
const drawerId = ref<number | null>(null)
const oppStageFilter = ref('')
const seaCustomers = ref<Row[]>([])

const MODULE_MAP: Record<string, string> = {
  客户档案: 'profile',
  商机管理: 'opportunities',
  客户跟进: 'follow-ups',
  资源分配: 'assigns',
  保护机制: 'protect',
  释放机制: 'releases',
  询价管理: 'inquiries',
  导入客户: 'imports',
  线索锁定: 'locks',
  线索隐藏: 'hides',
  任务提醒: 'reminders',
}

const TITLE_MAP: Record<string, string> = {
  customers: '客户档案',
  opportunities: '商机管理',
  profile: '客户档案',
  'follow-ups': '客户跟进',
  assigns: '资源分配',
  protect: '保护机制',
  releases: '释放机制',
  inquiries: '询价管理',
  imports: '导入客户',
  locks: '线索锁定',
  hides: '线索隐藏',
  reminders: '任务提醒',
}

const active = computed(() => {
  const section = String(route.params.section || '')
  return section || 'customers'
})

const title = computed(() => TITLE_MAP[active.value] || MODULE_MAP[active.value] || '客户档案')

const loading = ref(false)
const customers = ref<Row[]>([])
const list = ref<Row[]>([])
const convertDlg = ref(false)
const convertOppId = ref(0)
const convertForm = reactive({ product_id: 0 as number, qty: 100, price: 0 })
const importMode = ref<'csv' | 'json'>('csv')
const csvTemplate = '编码,名称,联系人,手机,地址,等级,来源,发票抬头,税号,信用代码,开户行,账号,主体,备注\nCUDEMO,示例客户,张三,13800000000,广西南宁,B,导入,示例客户,91450000MA0000000X,,,enterprise,'

const oppForm = reactive({
  customer_id: 1,
  title: '',
  stage: 'lead',
  amount: 10000,
  expected_date: '',
  remark: '',
})

const followForm = reactive({
  customer_id: 1,
  follow_type: 'visit',
  content: '',
  next_remind_at: '',
})

const assignForm = reactive({
  customer_id: 0 as number,
  to_user_id: 1,
  lock_flag: false,
  remark: '',
})

const protectForm = reactive({
  name: '默认保护规则',
  protect_days: 30,
  release_rule_json: '{"auto_release":true,"idle_days":30}',
})

const releaseForm = reactive({
  customer_id: 0 as number,
  reason: '保护期到期/手动回收',
})

const importText = ref(csvTemplate)

const reminderForm = reactive({
  user_id: 1,
  ref_type: 'customer',
  ref_id: 1,
  remind_at: '',
  content: '',
})

const customerListSections = new Set(['customers', 'profile', 'locks', 'hides'])

async function loadCustomersMeta() {
  const res = await crmApi.customers('page_size=200&tradable_only=0')
  customers.value = ((res.data as { list?: Row[] })?.list) || []
  if (customers.value[0]) {
    const id = Number(customers.value[0].id)
    if (!oppForm.customer_id) oppForm.customer_id = id
    if (!followForm.customer_id) followForm.customer_id = id
    if (!assignForm.customer_id) assignForm.customer_id = id
    if (!releaseForm.customer_id) releaseForm.customer_id = id
    if (!reminderForm.ref_id) reminderForm.ref_id = id
  }
}

async function refresh() {
  if (customerListSections.has(active.value)) return
  loading.value = true
  try {
    let res
    switch (active.value) {
      case 'opportunities': {
        const q = new URLSearchParams()
        q.set('page_size', '200')
        if (oppStageFilter.value) q.set('stage', oppStageFilter.value)
        res = await crmApi.opportunities(q.toString())
        break
      }
      case 'follow-ups':
        res = await crmApi.followUps('page_size=200')
        break
      case 'assigns':
        res = await crmApi.leadAssigns()
        break
      case 'protect':
        res = await crmApi.protectRules()
        break
      case 'releases': {
        res = await crmApi.releases()
        const sea = await crmApi.customers('is_public_sea=1&tradable_only=0&page_size=100')
        seaCustomers.value = ((sea.data as { list?: Row[] })?.list) || []
        break
      }
      case 'inquiries':
        res = await crmApi.inquiries()
        break
      case 'imports':
        res = await crmApi.imports()
        break
      case 'reminders':
        res = await crmApi.taskReminders('page_size=200')
        break
      default:
        list.value = []
        return
    }
    if (res && res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res?.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createOpp() {
  const res = await crmApi.createOpportunity({ ...oppForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('商机已创建')
  await refresh()
}

function openConvert(id: number) {
  convertOppId.value = id
  convertForm.product_id = 0
  convertForm.qty = 100
  convertForm.price = 0
  convertDlg.value = true
}

async function convertOppConfirm() {
  if (!convertForm.product_id) return ElMessage.warning('请选择产品')
  if (!(convertForm.qty > 0)) return ElMessage.warning('请填写数量')
  const body: Record<string, unknown> = {
    product_id: convertForm.product_id,
    qty: convertForm.qty,
  }
  if (convertForm.price > 0) body.price = convertForm.price
  const res = await crmApi.convertOpportunity(convertOppId.value, body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  const order = (res.data as Row)?.order as Row | undefined
  ElMessage.success(`已转化订单 ${order?.doc_no || ''}`)
  convertDlg.value = false
  await refresh()
  void router.push('/sales/hub/orders')
}

function openCustomer(id: number) {
  if (!id) return
  drawerId.value = id
  drawerOpen.value = true
}

async function openReminderTarget(row: Row) {
  const refType = String(row.ref_type || '')
  const refId = Number(row.ref_id || 0)
  if (refType === 'customer' && refId > 0) {
    openCustomer(refId)
    return
  }
  if (refType === 'follow_up' && refId > 0) {
    const fu = await crmApi.getFollowUp(refId)
    const cid = Number((fu.data as Row)?.customer_id || 0)
    if (cid > 0) openCustomer(cid)
    return
  }
  ElMessage.info('该提醒未关联客户')
}

async function claimSea(row: Row) {
  if (!auth.user?.id) await auth.fetchMe()
  const uid = Number(auth.user?.id || 0)
  if (!uid) return ElMessage.warning('未识别当前用户')
  const res = await crmApi.assignLead({
    customer_id: Number(row.id),
    to_user_id: uid,
    remark: '公海领取',
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已领取')
  await refresh()
}

async function createFollow() {
  const res = await crmApi.createFollowUp({ ...followForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('跟进已记录')
  await refresh()
}

async function assignLead() {
  if (!assignForm.customer_id) return ElMessage.warning('请选择客户')
  const res = await crmApi.assignLead({ ...assignForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('分配成功')
  await loadCustomersMeta()
  await refresh()
}

async function createProtect() {
  const res = await crmApi.createProtectRule({ ...protectForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('保护规则已保存')
  await refresh()
}

async function releaseLead() {
  if (!releaseForm.customer_id) return ElMessage.warning('请选择客户')
  await ElMessageBox.confirm('确认释放到公海？归属业务员将被清空。')
  const res = await crmApi.releaseLead({ ...releaseForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已释放公海')
  await loadCustomersMeta()
  await refresh()
}

async function autoRelease() {
  const res = await crmApi.releaseLead({ auto: true })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`自动释放 ${(res.data as Row)?.released_count || 0} 条`)
  await loadCustomersMeta()
  await refresh()
}

async function doImport() {
  const text = importText.value.trim()
  if (!text) return ElMessage.warning('请粘贴导入内容')
  let payload: Record<string, unknown>
  if (importMode.value === 'csv') {
    payload = { file_name: 'admin-import.csv', csv: text }
  } else {
    try {
      const rows = JSON.parse(text)
      if (!Array.isArray(rows)) throw new Error('not array')
      payload = { file_name: 'admin-import.json', rows }
    } catch {
      return ElMessage.error('导入内容须为 JSON 数组')
    }
  }
  const res = await crmApi.importCustomers(payload)
  if (res.code !== 1) return ElMessage.error(res.msg)
  const d = res.data as Row
  ElMessage.success(`成功 ${d.success_count} / 失败 ${d.fail_count}`)
  await loadCustomersMeta()
  await refresh()
}

function useCsvTemplate() {
  importMode.value = 'csv'
  importText.value = csvTemplate
}

async function createReminder() {
  if (!reminderForm.remind_at) return ElMessage.warning('请填写提醒时间')
  const res = await crmApi.createTaskReminder({ ...reminderForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('提醒已创建')
  await refresh()
}

async function doneReminder(id: number) {
  const res = await crmApi.updateTaskReminder(id, { status: 'done' })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已完成')
  await refresh()
}

watch(active, async () => {
  if (customerListSections.has(active.value)) return
  await loadCustomersMeta()
  await refresh()
})

onMounted(async () => {
  if (!reminderForm.remind_at) {
    const d = new Date()
    d.setDate(d.getDate() + 1)
    reminderForm.remind_at = d.toISOString().slice(0, 19).replace('T', ' ')
  }
  if (!customerListSections.has(active.value)) {
    await loadCustomersMeta()
    await refresh()
  }
})
</script>

<template>
  <div>
    <!-- 客户主档 / 档案 / 锁定 / 隐藏：对齐供应商「列表立户」 -->
    <CustomerView v-if="active === 'customers' || active === 'profile'" />
    <CustomerView v-else-if="active === 'locks'" mode="locks" />
    <CustomerView v-else-if="active === 'hides'" mode="hides" />

    <div v-else class="page" v-loading="loading">
    <PageShell
      :title="title"
      hint="客户档案 → 跟进/商机 → 分配保护公海 → 商机转销售订单。"
    />

    <!-- 商机 -->
    <template v-if="active === 'opportunities'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="客户"><CustomerSelect v-model="oppForm.customer_id" :clearable="false" /></el-form-item>
              <el-form-item label="标题"><el-input v-model="oppForm.title" placeholder="年供/询价意向" style="width:160px" /></el-form-item>
              <el-form-item label="阶段">
                <el-select v-model="oppForm.stage" style="width:110px">
                <el-option label="线索" value="lead" />
                <el-option label="意向" value="interest" />
                <el-option label="报价" value="proposal" />
                <el-option label="谈判" value="negotiation" />
                <el-option label="成交" value="won" />
                <el-option label="丢单" value="lost" />
              </el-select>
            </el-form-item>
            <el-form-item label="金额"><el-input-number v-model="oppForm.amount" :min="0" :step="1000" /></el-form-item>
            <el-form-item label="预计成交"><el-date-picker v-model="oppForm.expected_date" type="date" value-format="YYYY-MM-DD" style="width:140px" /></el-form-item>
            <el-form-item label="筛选阶段">
              <el-select v-model="oppStageFilter" clearable placeholder="全部阶段" style="width:120px" @change="refresh">
                <el-option label="线索" value="lead" />
                <el-option label="意向" value="interest" />
                <el-option label="报价" value="proposal" />
                <el-option label="谈判" value="negotiation" />
                <el-option label="成交" value="won" />
                <el-option label="丢单" value="lost" />
              </el-select>
            </el-form-item>
            </el-form>
            <template #actions>
              <el-button @click="refresh">刷新</el-button>
              <el-button type="primary" @click="createOpp">新建商机</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="oppCols">
          <el-table :data="list" size="small">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column label="客户" width="140">
              <template #default="{ row }">
                <el-button link type="primary" @click="openCustomer(Number(row.customer_id))">{{ row.customer_name }}</el-button>
              </template>
            </el-table-column>
            <el-table-column prop="title" label="标题" min-width="160" />
            <el-table-column prop="stage" label="阶段" width="100" />
            <el-table-column prop="amount" label="金额" width="100" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="converted_order_id" label="订单ID" width="90" />
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button v-if="row.status !== 'won'" link type="primary" @click="openConvert(Number(row.id))">转订单</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status !== 'won'" link type="primary" @click="openConvert(Number(row.id))">转订单</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 跟进 -->
    <template v-else-if="active === 'follow-ups'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="客户"><CustomerSelect v-model="followForm.customer_id" :clearable="false" /></el-form-item>
              <el-form-item label="方式">
                <el-select v-model="followForm.follow_type" style="width:100px">
                  <el-option label="拜访" value="visit" />
                  <el-option label="电话" value="call" />
                  <el-option label="微信" value="wechat" />
                </el-select>
              </el-form-item>
              <el-form-item label="内容"><el-input v-model="followForm.content" style="width:220px" /></el-form-item>
              <el-form-item label="下次提醒"><el-date-picker v-model="followForm.next_remind_at" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" style="width:180px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button @click="refresh">刷新</el-button>
              <el-button type="primary" @click="createFollow">登记跟进</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="followCols">
          <el-table :data="list" size="small">
            <el-table-column label="客户" width="140">
              <template #default="{ row }">
                <el-button link type="primary" @click="openCustomer(Number(row.customer_id))">{{ row.customer_name }}</el-button>
              </template>
            </el-table-column>
            <el-table-column prop="follow_type" label="方式" width="80" />
            <el-table-column prop="follow_at" label="时间" width="160" />
            <el-table-column prop="content" label="内容" min-width="200" />
            <el-table-column prop="next_remind_at" label="下次提醒" width="160" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 资源分配 -->
    <template v-else-if="active === 'assigns'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="客户"><CustomerSelect v-model="assignForm.customer_id" :clearable="false" style="width:220px" /></el-form-item>
              <el-form-item label="分配给"><UserSelect v-model="assignForm.to_user_id" :clearable="false" /></el-form-item>
              <el-form-item label="同时锁定"><el-switch v-model="assignForm.lock_flag" /></el-form-item>
              <el-form-item label="备注"><el-input v-model="assignForm.remark" style="width:140px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button @click="loadCustomersMeta()">刷新客户</el-button>
              <el-button type="primary" @click="assignLead">执行分配</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="assignCols">
          <el-table :data="list" size="small">
            <el-table-column prop="customer_name" label="客户" width="160" />
            <el-table-column prop="from_user_id" label="原归属" width="90" />
            <el-table-column prop="to_user_id" label="新归属" width="90" />
            <el-table-column prop="assigned_at" label="时间" width="160" />
            <el-table-column prop="lock_flag" label="锁定" width="80" />
            <el-table-column prop="remark" label="备注" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 保护 -->
    <template v-else-if="active === 'protect'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="名称"><el-input v-model="protectForm.name" style="width:140px" /></el-form-item>
              <el-form-item label="保护天数"><el-input-number v-model="protectForm.protect_days" :min="1" /></el-form-item>
              <el-form-item label="释放规则"><el-input v-model="protectForm.release_rule_json" style="width:240px" placeholder="JSON" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button @click="refresh">刷新</el-button>
              <el-button type="primary" @click="createProtect">新建规则</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="protectCols">
          <el-table :data="list" size="small">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="protect_days" label="天数" width="90" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="release_rule_json" label="规则" min-width="200" show-overflow-tooltip />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 释放 -->
    <template v-else-if="active === 'releases'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="客户"><CustomerSelect v-model="releaseForm.customer_id" :clearable="false" style="width:220px" /></el-form-item>
              <el-form-item label="原因"><el-input v-model="releaseForm.reason" style="width:200px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button @click="autoRelease">到期自动释放</el-button>
              <el-button type="warning" @click="releaseLead">释放到公海</el-button>
            </template>
          </FilterBar>
        </template>
        <div class="hint">公海客户可直接领取到自己名下。</div>
        <el-table :data="seaCustomers" size="small" border class="mb" empty-text="公海暂无客户">
          <el-table-column prop="code" label="编码" width="120" />
          <el-table-column prop="name" label="客户" min-width="140" />
          <el-table-column prop="mobile" label="手机" width="120" />
          <el-table-column label="操作" width="160">
            <template #default="{ row }">
              <el-button link type="primary" @click="openCustomer(Number(row.id))">详情</el-button>
              <el-button link type="success" @click="claimSea(row)">领取</el-button>
            </template>
          </el-table-column>
        </el-table>
        <TableOrCards :data="list" :loading="loading" :columns="releaseCols">
          <el-table :data="list" size="small">
            <el-table-column prop="customer_name" label="客户" width="160" />
            <el-table-column prop="released_at" label="时间" width="160" />
            <el-table-column prop="from_user_id" label="原归属" width="90" />
            <el-table-column prop="reason" label="原因" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 询价关联 -->
    <template v-else-if="active === 'inquiries'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint" style="margin:0">询价新建/审批在「销售管理」完成；此处按客户查看关联询价。</span>
            <template #actions>
              <el-button @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="inquiryCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="询价单号" width="150" />
            <el-table-column prop="customer_name" label="客户" width="160" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column prop="source" label="来源" width="90" />
            <el-table-column prop="expire_at" label="有效期" width="160" />
            <el-table-column prop="created_at" label="创建时间" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 导入 -->
    <template v-else-if="active === 'imports'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-radio-group v-model="importMode" size="small">
              <el-radio-button value="csv">CSV / Excel 粘贴</el-radio-button>
              <el-radio-button value="json">JSON 数组</el-radio-button>
            </el-radio-group>
            <template #actions>
              <el-button @click="useCsvTemplate">填入 CSV 模板</el-button>
              <el-button type="primary" @click="doImport">执行导入</el-button>
            </template>
          </FilterBar>
        </template>
        <el-input v-model="importText" type="textarea" :rows="6" class="mb" placeholder="粘贴 CSV 或 JSON 数组" />
        <p class="hint">支持列：编码/名称/联系人/手机/地址/等级/来源/发票抬头/税号等；重复编码/名称跳过；默认进公海。</p>
        <TableOrCards :data="list" :loading="loading" :columns="importCols">
          <el-table :data="list" size="small">
            <el-table-column prop="id" label="批次" width="80" />
            <el-table-column prop="file_name" label="文件" width="160" />
            <el-table-column prop="imported_at" label="时间" width="160" />
            <el-table-column prop="success_count" label="成功" width="80" />
            <el-table-column prop="fail_count" label="失败" width="80" />
            <el-table-column prop="fail_detail_json" label="失败明细" min-width="200" show-overflow-tooltip />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <!-- 任务提醒 -->
    <template v-else-if="active === 'reminders'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="用户"><UserSelect v-model="reminderForm.user_id" :clearable="false" /></el-form-item>
              <el-form-item label="关联客户"><CustomerSelect v-model="reminderForm.ref_id" :clearable="false" /></el-form-item>
              <el-form-item label="时间"><el-date-picker v-model="reminderForm.remind_at" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" style="width:180px" /></el-form-item>
              <el-form-item label="内容"><el-input v-model="reminderForm.content" style="width:200px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button @click="refresh">刷新</el-button>
              <el-button type="primary" @click="createReminder">新建提醒</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="reminderCols">
          <el-table :data="list" size="small">
            <el-table-column prop="remind_at" label="提醒时间" width="160" />
            <el-table-column prop="content" label="内容" min-width="200" />
            <el-table-column prop="user_id" label="用户" width="80" />
            <el-table-column prop="ref_type" label="关联" width="90" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="160" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="openReminderTarget(row)">打开客户</el-button>
                <el-button v-if="row.status === 'pending'" link type="primary" @click="doneReminder(Number(row.id))">完成</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openReminderTarget(row)">打开客户</el-button>
            <el-button v-if="row.status === 'pending'" link type="primary" @click="doneReminder(Number(row.id))">完成</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <el-dialog v-model="convertDlg" title="商机转订单" width="420px" destroy-on-close>
      <el-form label-width="80px" size="small">
        <el-form-item label="产品" required>
          <ProductSelect v-model="convertForm.product_id" :clearable="false" style="width:100%" />
        </el-form-item>
        <el-form-item label="数量" required>
          <el-input-number v-model="convertForm.qty" :min="0.01" :step="1" style="width:100%" />
        </el-form-item>
        <el-form-item label="单价">
          <el-input-number v-model="convertForm.price" :min="0" :step="0.01" style="width:100%" />
          <div class="hint">0 则按锁价/牌价自动取价</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="convertDlg = false">取消</el-button>
        <el-button type="primary" @click="convertOppConfirm">确认转化</el-button>
      </template>
    </el-dialog>
    </div>
    <CustomerDetailDrawer v-model="drawerOpen" :customer-id="drawerId" @saved="refresh" />
  </div>
</template>

<style scoped>
.page { padding: 0; display: flex; flex-direction: column; gap: 12px; }
.mb { margin-bottom: 12px; }
.hint { color: var(--muted); font-size: 13px; margin: 0 0 12px; }
</style>
