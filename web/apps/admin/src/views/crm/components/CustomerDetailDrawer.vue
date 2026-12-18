<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  crmApi,
  bizApi,
  getApiBase,
  CUSTOMER_SOURCE_OPTIONS,
  SETTLE_METHOD_OPTIONS,
} from '@erp/shared'
import { EnumSelect, ProductSelect, UserSelect } from '../../../components/select'

type Row = Record<string, unknown>

const props = withDefaults(defineProps<{
  modelValue: boolean
  customerId?: number | null
  initialTab?: string
  defaultPartyKind?: 'person' | 'enterprise'
}>(), {
  customerId: null,
  initialTab: 'profile',
  defaultPartyKind: 'enterprise',
})

const emit = defineEmits<{
  'update:modelValue': [boolean]
  saved: []
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

const saving = ref(false)
const uploading = ref(false)
const detailTab = ref('profile')
const currentId = ref<number | null>(null)
const form = reactive<Row>({})
const shipAddrs = ref<Row[]>([])
const shipDraft = reactive({ address: '', contact_name: '', mobile: '', is_default: false })
const shipSaving = ref(false)
const changeLogs = ref<Row[]>([])
const credit = ref<Row | null>(null)
const followUps = ref<Row[]>([])
const opportunities = ref<Row[]>([])
const orders = ref<Row[]>([])
const inquiries = ref<Row[]>([])
const followDraft = reactive({ follow_type: 'visit', content: '', next_remind_at: '' })
const oppDraft = reactive({ title: '', stage: 'lead', amount: 0, expected_date: '' })
const convertDlg = ref(false)
const convertOppId = ref(0)
const convertForm = reactive({ product_id: 0, qty: 100, price: 0 })
const router = useRouter()
const previewUrl = ref('')
const previewVisible = ref(false)

const editing = computed(() => currentId.value != null)
const isPerson = computed(() => String(form.party_kind || 'enterprise') === 'person')
const dialogTitle = computed(() => {
  if (editing.value) {
    const name = String(form.name || '').trim()
    return name ? `客户详情 · ${name}` : '客户详情'
  }
  return '新建客户'
})

const statusLabel: Record<string, string> = {
  active: '正常',
  inactive: '停用',
  frozen: '冻结',
  blacklist: '黑名单',
}

const actionLabel: Record<string, string> = {
  create: '新建',
  update: '修改档案',
  profile: '保存档案',
  freeze: '冻结',
  unfreeze: '解冻',
  blacklist: '拉黑',
  activate: '激活',
  hide: '隐藏',
  unhide: '取消隐藏',
  lock: '锁定',
  unlock: '解锁',
  delete: '删除',
}

function mediaUrl(path: unknown): string {
  const p = String(path || '').trim()
  if (!p) return ''
  if (/^https?:\/\//i.test(p)) return p
  const origin = getApiBase().replace(/\/api\/v1\/?$/, '')
  return p.startsWith('/') ? `${origin}${p}` : `${origin}/${p}`
}

function emptyForm(partyKind = props.defaultPartyKind): Row {
  return {
    code: '',
    name: '',
    short_name: '',
    party_kind: partyKind,
    contact_name: '',
    mobile: '',
    address: '',
    level: 'B',
    source: 'phone',
    status: 'active',
    owner_user_id: null,
    is_public_sea: false,
    settle_method: 'monthly',
    payment_days: 30,
    credit_limit: 0,
    logistics_remark: '',
    remark: '',
    uscc: '',
    legal_person: '',
    register_address: '',
    invoice_title: '',
    tax_no: '',
    bank_name: '',
    bank_account: '',
    license_copy_url: '',
    contact_json: [{ name: '', mobile: '', is_primary: true }],
    portal_bound: false,
  }
}

function resetForm() {
  Object.assign(form, emptyForm(props.defaultPartyKind))
  shipAddrs.value = []
  changeLogs.value = []
  credit.value = null
  followUps.value = []
  opportunities.value = []
  orders.value = []
  inquiries.value = []
  followDraft.follow_type = 'visit'
  followDraft.content = ''
  followDraft.next_remind_at = ''
  oppDraft.title = ''
  oppDraft.stage = 'lead'
  oppDraft.amount = 0
  oppDraft.expected_date = ''
  shipDraft.address = ''
  shipDraft.contact_name = ''
  shipDraft.mobile = ''
  shipDraft.is_default = false
  detailTab.value = props.initialTab || 'profile'
}

function parseContacts(raw: unknown): Row[] {
  if (Array.isArray(raw)) return raw as Row[]
  if (typeof raw === 'string' && raw.trim()) {
    try {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) return parsed
    } catch { /* ignore */ }
  }
  return [{ name: '', mobile: '', is_primary: true }]
}

async function loadExtras() {
  if (!currentId.value) return
  const id = currentId.value
  const [prof, ships, logs, cred] = await Promise.all([
    crmApi.getProfile(id),
    crmApi.shipAddresses(id),
    crmApi.customerChangeLogs(id, 'page_num=1&page_size=50'),
    crmApi.customerCredit(id),
  ])
  if (prof.code === 1 && prof.data) {
    const d = prof.data as Row
    followUps.value = (d.follow_ups as Row[]) || []
    opportunities.value = (d.opportunities as Row[]) || []
    orders.value = (d.orders as Row[]) || []
    if (d.credit) credit.value = d.credit as Row
  }
  shipAddrs.value = ((ships.data as { list?: Row[] })?.list) || []
  changeLogs.value = ((logs.data as { list?: Row[] })?.list) || []
  if (cred.code === 1) credit.value = (cred.data as Row) || credit.value
  const inq = await crmApi.inquiries(`customer_id=${id}&page_size=50`)
  inquiries.value = ((inq.data as { list?: Row[] })?.list) || []
}

async function addFollow() {
  if (!currentId.value) return
  if (!followDraft.content.trim()) return ElMessage.warning('请填写跟进内容')
  const res = await crmApi.createFollowUp({
    customer_id: currentId.value,
    follow_type: followDraft.follow_type,
    content: followDraft.content,
    next_remind_at: followDraft.next_remind_at || undefined,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('跟进已记录')
  followDraft.content = ''
  followDraft.next_remind_at = ''
  await loadExtras()
}

async function addOpportunity() {
  if (!currentId.value) return
  if (!oppDraft.title.trim()) return ElMessage.warning('请填写商机标题')
  const res = await crmApi.createOpportunity({
    customer_id: currentId.value,
    title: oppDraft.title,
    stage: oppDraft.stage,
    amount: oppDraft.amount,
    expected_date: oppDraft.expected_date,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('商机已创建')
  oppDraft.title = ''
  await loadExtras()
}

function openConvert(id: number) {
  convertOppId.value = id
  convertForm.product_id = 0
  convertForm.qty = 100
  convertForm.price = 0
  convertDlg.value = true
}

async function confirmConvert() {
  if (!convertForm.product_id) return ElMessage.warning('请选择产品')
  if (!(convertForm.qty > 0)) return ElMessage.warning('请填写数量')
  const body: Record<string, unknown> = { product_id: convertForm.product_id, qty: convertForm.qty }
  if (convertForm.price > 0) body.price = convertForm.price
  const res = await crmApi.convertOpportunity(convertOppId.value, body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  const order = (res.data as Row)?.order as Row | undefined
  ElMessage.success(`已转化订单 ${order?.doc_no || ''}`)
  convertDlg.value = false
  visible.value = false
  void router.push('/sales/hub/orders')
}

function goOrders() {
  visible.value = false
  void router.push('/sales/hub/orders')
}

function goInquiries() {
  visible.value = false
  void router.push('/sales/hub/inquiries')
}

async function openInternal() {
  resetForm()
  currentId.value = props.customerId != null && Number(props.customerId) > 0
    ? Number(props.customerId)
    : null
  detailTab.value = props.initialTab || 'profile'
  if (!currentId.value) return
  const res = await crmApi.getCustomer(currentId.value)
  if (res.code !== 1) {
    ElMessage.error(res.msg)
    return
  }
  Object.assign(form, emptyForm(props.defaultPartyKind), res.data || {})
  form.contact_json = parseContacts(form.contact_json)
  await loadExtras()
}

watch(
  () => [props.modelValue, props.customerId, props.initialTab] as const,
  async ([open]) => {
    if (open) await openInternal()
  },
)

function addContact() {
  const list = parseContacts(form.contact_json)
  list.push({ name: '', mobile: '', is_primary: false })
  form.contact_json = list
}

async function save() {
  if (!String(form.name || '').trim()) {
    ElMessage.warning('请填写客户名称')
    return
  }
  saving.value = true
  try {
    const body = { ...form, contact_json: parseContacts(form.contact_json) }
    let res
    if (currentId.value) {
      res = await crmApi.updateCustomer(currentId.value, body)
    } else {
      res = await crmApi.createCustomer(body)
    }
    if (res.code !== 1) {
      ElMessage.error(res.msg || '保存失败')
      return
    }
    const data = (res.data as Row) || {}
    currentId.value = Number(data.id || currentId.value)
    Object.assign(form, emptyForm(), data)
    form.contact_json = parseContacts(form.contact_json)
    ElMessage.success('已保存')
    emit('saved')
    if (currentId.value) await loadExtras()
  } finally {
    saving.value = false
  }
}

async function runStatus(action: 'freeze' | 'unfreeze' | 'blacklist' | 'activate' | 'lock' | 'unlock' | 'hide' | 'unhide') {
  if (!currentId.value) return
  const labels: Record<string, string> = {
    freeze: '冻结该客户？冻结后不可下单。',
    unfreeze: '解冻并恢复可交易？',
    blacklist: '拉黑该客户？拉黑后不可下单。',
    activate: '激活为可交易状态？',
    lock: '锁定线索（禁止再分配）？',
    unlock: '解锁线索？',
    hide: '隐藏该客户？',
    unhide: '取消隐藏？',
  }
  await ElMessageBox.confirm(labels[action], '确认')
  const id = currentId.value
  const map: Record<string, () => Promise<{ code: number; msg: string; data?: unknown }>> = {
    freeze: () => crmApi.freezeCustomer(id),
    unfreeze: () => crmApi.unfreezeCustomer(id),
    blacklist: () => crmApi.blacklistCustomer(id),
    activate: () => crmApi.activateCustomer(id),
    lock: () => crmApi.lockCustomer(id),
    unlock: () => crmApi.unlockCustomer(id),
    hide: () => crmApi.hideCustomer(id),
    unhide: () => crmApi.unhideCustomer(id),
  }
  const res = await map[action]()
  if (res.code !== 1) return ElMessage.error(res.msg)
  Object.assign(form, res.data || {})
  form.contact_json = parseContacts(form.contact_json)
  ElMessage.success('已更新')
  emit('saved')
  await loadExtras()
}

async function addShipAddr() {
  if (!currentId.value) return
  const addr = shipDraft.address.trim()
  if (!addr) {
    ElMessage.warning('请填写收货地址')
    return
  }
  shipSaving.value = true
  try {
    const res = await crmApi.addShipAddress(currentId.value, {
      address: addr,
      contact_name: shipDraft.contact_name.trim(),
      mobile: shipDraft.mobile.trim(),
      is_default: shipDraft.is_default,
    })
    if (res.code !== 1) {
      ElMessage.error(res.msg || '保存失败')
      return
    }
    shipAddrs.value = ((res.data as { list?: Row[] })?.list) || shipAddrs.value
    shipDraft.address = ''
    shipDraft.contact_name = ''
    shipDraft.mobile = ''
    shipDraft.is_default = false
    ElMessage.success('已保存收货地址')
  } finally {
    shipSaving.value = false
  }
}

async function setDefaultShip(row: Row) {
  if (!currentId.value) return
  const addr = String(row.address || '').trim()
  if (!addr) return
  const res = await crmApi.addShipAddress(currentId.value, {
    address: addr,
    contact_name: String(row.contact_name || ''),
    mobile: String(row.mobile || ''),
    is_default: true,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  shipAddrs.value = ((res.data as { list?: Row[] })?.list) || shipAddrs.value
  form.address = addr
  ElMessage.success('已设为默认地址')
}

async function removeShip(row: Row) {
  if (!currentId.value) return
  const addrId = Number(row.id || 0)
  if (addrId <= 0) {
    ElMessage.warning('档案地址请在保存档案时清空，或先新增为关联后再删')
    return
  }
  const res = await crmApi.removeShipAddress(currentId.value, addrId)
  if (res.code !== 1) return ElMessage.error(res.msg)
  shipAddrs.value = ((res.data as { list?: Row[] })?.list) || []
  ElMessage.success('已删除')
}

async function uploadLicense(file: File) {
  uploading.value = true
  try {
    const res = await bizApi.upload(file)
    if (res.code !== 1) throw new Error(res.msg || '上传失败')
    const data = res.data as { url?: string; file_url?: string } | undefined
    const url = String(data?.url || data?.file_url || '').trim()
    if (!url) throw new Error('上传未返回 URL')
    form.license_copy_url = url
    ElMessage.success('执照已上传')
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '上传失败')
  } finally {
    uploading.value = false
  }
  return false
}

function openPreview(path: unknown) {
  const u = mediaUrl(path)
  if (!u) return
  previewUrl.value = u
  previewVisible.value = true
}
</script>

<template>
  <el-dialog v-model="visible" :title="dialogTitle" width="var(--drawer-xl)" top="4vh" destroy-on-close>
    <el-alert
      v-if="form.portal_bound"
      type="info"
      :closable="false"
      show-icon
      title="该客户已绑定门户账号，主档变更将影响客户自助端可见信息。"
      style="margin-bottom:12px"
    />
    <div v-if="editing" class="toolbar">
      <el-tag :type="form.status === 'active' ? 'success' : form.status === 'frozen' ? 'warning' : 'danger'" effect="dark">
        {{ statusLabel[String(form.status)] || form.status }}
      </el-tag>
      <el-tag v-if="form.is_public_sea" type="warning" size="small">公海</el-tag>
      <el-tag v-if="form.is_locked" type="danger" size="small">锁定</el-tag>
      <el-tag v-if="form.is_hidden" type="info" size="small">隐藏</el-tag>
      <span class="spacer" />
      <el-button v-if="form.status === 'active'" size="small" @click="runStatus('freeze')">冻结</el-button>
      <el-button v-if="form.status === 'frozen'" size="small" type="success" @click="runStatus('unfreeze')">解冻</el-button>
      <el-button v-if="form.status !== 'blacklist'" size="small" type="danger" plain @click="runStatus('blacklist')">拉黑</el-button>
      <el-button v-if="form.status === 'blacklist' || form.status === 'inactive'" size="small" type="primary" @click="runStatus('activate')">激活</el-button>
      <el-button size="small" @click="runStatus(form.is_locked ? 'unlock' : 'lock')">{{ form.is_locked ? '解锁' : '锁定' }}</el-button>
      <el-button size="small" @click="runStatus(form.is_hidden ? 'unhide' : 'hide')">{{ form.is_hidden ? '取消隐藏' : '隐藏' }}</el-button>
    </div>

    <el-tabs v-model="detailTab">
      <el-tab-pane label="档案" name="profile">
        <el-form label-width="96px" size="small">
          <el-row :gutter="12">
            <el-col :span="12"><el-form-item label="名称" required><el-input v-model="form.name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="简称"><el-input v-model="form.short_name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="编码"><el-input v-model="form.code" :disabled="editing" placeholder="空则自动生成" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="主体">
              <el-select v-model="form.party_kind" style="width:100%">
                <el-option label="企业" value="enterprise" />
                <el-option label="个人" value="person" />
              </el-select>
            </el-form-item></el-col>
            <el-col :span="12"><el-form-item label="联系人"><el-input v-model="form.contact_name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="手机"><el-input v-model="form.mobile" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="等级">
              <el-select v-model="form.level" style="width:100%">
                <el-option label="A" value="A" /><el-option label="B" value="B" /><el-option label="C" value="C" />
              </el-select>
            </el-form-item></el-col>
            <el-col :span="12"><el-form-item label="来源"><EnumSelect v-model="form.source" :options="CUSTOMER_SOURCE_OPTIONS" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="归属"><UserSelect v-model="form.owner_user_id" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="公海"><el-switch v-model="form.is_public_sea" :disabled="editing" /></el-form-item></el-col>
            <el-col :span="24"><el-form-item label="默认地址"><el-input v-model="form.address" placeholder="可空；多地址请到「收货地址」" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="结算"><EnumSelect v-model="form.settle_method" :options="SETTLE_METHOD_OPTIONS" :clearable="false" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="账期天"><el-input-number v-model="form.payment_days" :min="0" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="信用额"><el-input-number v-model="form.credit_limit" :min="0" :step="1000" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="物流备注"><el-input v-model="form.logistics_remark" /></el-form-item></el-col>
            <el-col :span="24"><el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item></el-col>
          </el-row>
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="开票银行" name="invoice">
        <el-form label-width="96px" size="small">
          <el-row :gutter="12">
            <el-col v-if="!isPerson" :span="12"><el-form-item label="信用代码"><el-input v-model="form.uscc" /></el-form-item></el-col>
            <el-col v-if="!isPerson" :span="12"><el-form-item label="法人"><el-input v-model="form.legal_person" /></el-form-item></el-col>
            <el-col :span="24"><el-form-item label="注册地址"><el-input v-model="form.register_address" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="发票抬头"><el-input v-model="form.invoice_title" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="税号"><el-input v-model="form.tax_no" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="开户行"><el-input v-model="form.bank_name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="银行账号"><el-input v-model="form.bank_account" /></el-form-item></el-col>
            <el-col v-if="!isPerson" :span="24">
              <el-form-item label="执照副本">
                <div class="media-field">
                  <el-input v-model="form.license_copy_url" placeholder="影像 URL" />
                  <el-upload :show-file-list="false" accept="image/*,.pdf" :before-upload="uploadLicense">
                    <el-button size="small" :loading="uploading">上传</el-button>
                  </el-upload>
                  <img v-if="form.license_copy_url" class="thumb" :src="mediaUrl(form.license_copy_url)" alt="执照" @click="openPreview(form.license_copy_url)" />
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="联系人" name="contacts">
        <div v-for="(c, i) in (form.contact_json as Row[])" :key="i" class="contact-row">
          <el-input v-model="c.name" placeholder="姓名" />
          <el-input v-model="c.mobile" placeholder="手机" />
          <el-switch v-model="c.is_primary" active-text="主" />
        </div>
        <el-button size="small" @click="addContact">加联系人</el-button>
      </el-tab-pane>

      <el-tab-pane label="收货地址" name="ships" :disabled="!editing">
        <p class="muted">可关联多条收货地址；发货时可下拉选用，手输新地址会自动记住。</p>
        <div class="ship-add">
          <el-input v-model="shipDraft.address" placeholder="收货地址" />
          <el-input v-model="shipDraft.contact_name" placeholder="联系人" style="width:120px" />
          <el-input v-model="shipDraft.mobile" placeholder="手机" style="width:130px" />
          <el-checkbox v-model="shipDraft.is_default">默认</el-checkbox>
          <el-button type="primary" :loading="shipSaving" @click="addShipAddr">添加</el-button>
        </div>
        <el-empty v-if="!shipAddrs.length" description="暂无收货地址（允许为空）" />
        <el-table v-else :data="shipAddrs" size="small" border style="margin-top:8px">
          <el-table-column prop="address" label="地址" min-width="200" />
          <el-table-column prop="contact_name" label="联系人" width="100" />
          <el-table-column prop="mobile" label="手机" width="120" />
          <el-table-column label="默认" width="70" align="center">
            <template #default="{ row }">
              <el-tag v-if="row.is_default" type="success" size="small">默认</el-tag>
              <span v-else class="muted">-</span>
            </template>
          </el-table-column>
          <el-table-column prop="use_count" label="使用" width="70" align="center" />
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="{ row }">
              <el-button v-if="!row.is_default && Number(row.id||0) > 0" link type="primary" @click="setDefaultShip(row)">设默认</el-button>
              <el-button v-if="Number(row.id||0) > 0" link type="danger" @click="removeShip(row)">删除</el-button>
              <span v-else class="muted">档案</span>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="跟进" name="follow" :disabled="!editing">
        <div class="ship-add">
          <el-select v-model="followDraft.follow_type" style="width:100px">
            <el-option label="拜访" value="visit" />
            <el-option label="电话" value="call" />
            <el-option label="微信" value="wechat" />
          </el-select>
          <el-input v-model="followDraft.content" placeholder="跟进内容" />
          <el-date-picker v-model="followDraft.next_remind_at" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="下次提醒" style="width:190px" />
          <el-button type="primary" @click="addFollow">登记跟进</el-button>
        </div>
        <el-table :data="followUps" size="small" border empty-text="暂无跟进" style="margin-top:8px">
          <el-table-column prop="follow_at" label="时间" width="160" />
          <el-table-column prop="follow_type" label="方式" width="80" />
          <el-table-column prop="content" label="内容" />
          <el-table-column prop="next_remind_at" label="下次提醒" width="160" />
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="商机" name="opps" :disabled="!editing">
        <div class="ship-add">
          <el-input v-model="oppDraft.title" placeholder="商机标题" />
          <el-select v-model="oppDraft.stage" style="width:110px">
            <el-option label="线索" value="lead" />
            <el-option label="意向" value="interest" />
            <el-option label="报价" value="proposal" />
            <el-option label="谈判" value="negotiation" />
          </el-select>
          <el-input-number v-model="oppDraft.amount" :min="0" :step="1000" />
          <el-button type="primary" @click="addOpportunity">新建商机</el-button>
        </div>
        <el-table :data="opportunities" size="small" border empty-text="暂无商机" style="margin-top:8px">
          <el-table-column prop="title" label="标题" />
          <el-table-column prop="stage" label="阶段" width="90" />
          <el-table-column prop="amount" label="金额" width="100" />
          <el-table-column prop="status" label="状态" width="80" />
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status !== 'won'" link type="primary" @click="openConvert(Number(row.id))">转订单</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="订单" name="orders" :disabled="!editing">
        <el-button link type="primary" @click="goOrders">打开销售订单</el-button>
        <el-table :data="orders" size="small" border empty-text="暂无订单" style="margin-top:8px">
          <el-table-column prop="doc_no" label="单号" width="140" />
          <el-table-column prop="status" label="状态" width="90" />
          <el-table-column prop="total_amount" label="金额" width="100" />
          <el-table-column prop="created_at" label="时间" />
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="询价" name="inquiries" :disabled="!editing">
        <el-button link type="primary" @click="goInquiries">打开销售询价</el-button>
        <el-table :data="inquiries" size="small" border empty-text="暂无询价" style="margin-top:8px">
          <el-table-column prop="doc_no" label="询价单号" width="150" />
          <el-table-column prop="status" label="状态" width="100" />
          <el-table-column prop="source" label="来源" width="90" />
          <el-table-column prop="expire_at" label="有效期" width="160" />
          <el-table-column prop="created_at" label="创建时间" />
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="信用/360" name="credit" :disabled="!editing">
        <el-descriptions v-if="credit" :column="2" border size="small" style="margin-bottom:12px">
          <el-descriptions-item label="信用额">{{ credit.unlimited ? '不限额' : credit.credit_limit }}</el-descriptions-item>
          <el-descriptions-item label="已占用">{{ credit.occupied }}</el-descriptions-item>
          <el-descriptions-item label="未完成订单">{{ credit.open_orders }}</el-descriptions-item>
          <el-descriptions-item label="未结应收预警">{{ credit.unpaid_ar }}</el-descriptions-item>
          <el-descriptions-item label="可用">
            <span :class="{ danger: credit.exceeded }">{{ credit.unlimited ? '—' : credit.available }}</span>
          </el-descriptions-item>
        </el-descriptions>
        <div class="sub">最近跟进</div>
        <el-table :data="followUps" size="small" border empty-text="无">
          <el-table-column prop="follow_at" label="时间" width="160" />
          <el-table-column prop="follow_type" label="方式" width="80" />
          <el-table-column prop="content" label="内容" />
        </el-table>
        <div class="sub">商机</div>
        <el-table :data="opportunities" size="small" border empty-text="无">
          <el-table-column prop="title" label="标题" />
          <el-table-column prop="stage" label="阶段" width="90" />
          <el-table-column prop="amount" label="金额" width="100" />
        </el-table>
        <div class="sub">订单</div>
        <el-table :data="orders" size="small" border empty-text="无">
          <el-table-column prop="doc_no" label="单号" width="140" />
          <el-table-column prop="status" label="状态" width="90" />
          <el-table-column prop="total_amount" label="金额" width="100" />
          <el-table-column prop="created_at" label="时间" />
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="变更记录" name="changes" :disabled="!editing">
        <el-empty v-if="!changeLogs.length" description="暂无变更记录" />
        <el-timeline v-else>
          <el-timeline-item v-for="log in changeLogs" :key="String(log.id)" :timestamp="String(log.created_at || '')" placement="top">
            <strong>{{ actionLabel[String(log.action)] || log.action }}</strong>
            <span class="muted"> · {{ log.actor_name || ('用户#' + (log.actor_user_id || '-')) }}</span>
            <ul v-if="Array.isArray(log.changes) && (log.changes as Row[]).length" class="chg-list">
              <li v-for="(ch, idx) in (log.changes as Row[])" :key="idx">
                {{ ch.label || ch.field }}：{{ ch.before }} → {{ ch.after }}
              </li>
            </ul>
          </el-timeline-item>
        </el-timeline>
      </el-tab-pane>
    </el-tabs>

    <template #footer>
      <el-button @click="visible = false">关闭</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="convertDlg" title="商机转订单" width="420px" append-to-body destroy-on-close>
    <el-form label-width="80px" size="small">
      <el-form-item label="产品" required>
        <ProductSelect v-model="convertForm.product_id" :clearable="false" style="width:100%" />
      </el-form-item>
      <el-form-item label="数量" required>
        <el-input-number v-model="convertForm.qty" :min="0.01" :step="1" style="width:100%" />
      </el-form-item>
      <el-form-item label="单价">
        <el-input-number v-model="convertForm.price" :min="0" :step="0.01" style="width:100%" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="convertDlg = false">取消</el-button>
      <el-button type="primary" @click="confirmConvert">确认转化</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="previewVisible" title="预览" width="640px" append-to-body>
    <img v-if="previewUrl" :src="previewUrl" alt="preview" style="max-width:100%;display:block;margin:0 auto" />
  </el-dialog>
</template>

<style scoped>
.toolbar { display:flex; flex-wrap:wrap; gap:8px; align-items:center; margin-bottom:12px; }
.spacer { flex:1; }
.muted { color:#5c6b75; font-size:13px; }
.sub { font-weight:600; margin:12px 0 8px; }
.contact-row { display:grid; grid-template-columns:1fr 1fr auto; gap:8px; margin-bottom:8px; }
.ship-add { display:flex; flex-wrap:wrap; gap:8px; align-items:center; }
.ship-add .el-input { flex:1; min-width:180px; }
.media-field { display:flex; flex-direction:column; gap:6px; width:100%; }
.thumb { width:96px; height:72px; object-fit:cover; border-radius:6px; border:1px solid #d5dde3; cursor:pointer; }
.chg-list { margin:4px 0 0; padding-left:18px; font-size:13px; }
.danger { color:#c0392b; font-weight:600; }
</style>
