<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  purchaseApi,
  bizApi,
  getApiBase,
  CURRENCY_OPTIONS,
  SETTLE_METHOD_OPTIONS,
  SUPPLIER_RATING_OPTIONS,
  LICENSE_TYPE_OPTIONS,
} from '@erp/shared'
import { EnumSelect, ProductSelect, WarehouseSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import {
  isMediaChangeField,
  supplierApiError,
  supplierPartyKindLabel,
  supplierStatusLabel,
  validateSupplierKycForm,
} from './supplierKyc'

type Row = Record<string, unknown>

const props = withDefaults(defineProps<{
  modelValue: boolean
  supplierId?: number | null
  defaultPartyKind?: 'person' | 'enterprise'
  initialTab?: string
}>(), {
  supplierId: null,
  defaultPartyKind: 'enterprise',
  initialTab: 'profile',
})

const emit = defineEmits<{
  'update:modelValue': [boolean]
  saved: []
}>()

const licenseCols: MobileCardColumn[] = [
  { prop: 'license_type', label: '类型', primary: true },
  { prop: 'license_no', label: '号码' },
  { prop: 'expire_date', label: '到期日' },
  { prop: 'attachment_url', label: '附件' },
]

const supplyCols: MobileCardColumn[] = [
  { prop: 'product_id', label: '物料', primary: true },
  { prop: 'is_preferred', label: '首选' },
  { prop: 'moq', label: 'MOQ' },
  { prop: 'lead_time_days', label: '交期' },
  { prop: 'last_price', label: '最近价' },
]

const priceCols: MobileCardColumn[] = [
  { prop: 'product_id', label: '物料', primary: true },
  { prop: 'price', label: '价格' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'source_doc_id', label: '来源入库' },
]

const actionLabel: Record<string, string> = {
  create: '新建',
  update: '修改档案',
  qualify: '准入',
  freeze: '冻结',
  blacklist: '拉黑',
  activate: '解冻/激活',
  delete: '删除',
}

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

const saving = ref(false)
const uploading = ref(false)
const detailTab = ref('profile')
const currentId = ref<number | null>(null)
const form = reactive<Row>({})
const licenses = ref<Row[]>([])
const supplyItems = ref<Row[]>([])
const originAddrs = ref<Row[]>([])
const originDraft = ref('')
const originSaving = ref(false)
const prices = ref<Row[]>([])
const changeLogs = ref<Row[]>([])
const perf = ref<Row | null>(null)
const previewUrl = ref('')
const previewVisible = ref(false)

const editing = computed(() => currentId.value != null)
const isPerson = computed(() => String(form.party_kind || 'enterprise') === 'person')
const dialogTitle = computed(() => {
  const kind = supplierPartyKindLabel(form.party_kind || props.defaultPartyKind)
  if (editing.value) {
    const name = String(form.name || '').trim()
    return name ? `供应商详情 · ${kind} · ${name}` : `供应商详情 · ${kind}`
  }
  return `新建供应商 · ${kind}`
})

function mediaUrl(path: unknown): string {
  const p = String(path || '').trim()
  if (!p) return ''
  if (/^https?:\/\//i.test(p)) return p
  const origin = getApiBase().replace(/\/api\/v1\/?$/, '')
  return p.startsWith('/') ? `${origin}${p}` : `${origin}/${p}`
}

function openPreview(path: unknown) {
  const u = mediaUrl(path)
  if (!u) return
  previewUrl.value = u
  previewVisible.value = true
}

function emptyForm(partyKind: string): Row {
  return {
    code: `SUP${Date.now().toString().slice(-6)}`,
    name: '',
    short_name: '',
    mnemonic: '',
    supplier_type: 'raw',
    status: 'potential',
    rating: 'B',
    is_preferred: false,
    settle_method: 'monthly',
    payment_days: 30,
    currency: 'CNY',
    uscc: '',
    legal_person: '',
    register_address: '',
    invoice_title: '',
    tax_no: '',
    bank_name: '',
    bank_account: '',
    credit_limit: 0,
    tax_rate: 0,
    lead_time_days: 3,
    moq: 0,
    default_warehouse_id: 1,
    remark: '',
    party_kind: partyKind,
    mobile: '',
    legal_mobile: '',
    id_card_no: '',
    id_card_front_url: '',
    id_card_back_url: '',
    bank_card_front_url: '',
    license_copy_url: '',
    origin: '',
    default_unit_price: 0,
    contact_json: [{ name: '', mobile: '', is_primary: true }],
    created_at: '',
    updated_at: '',
  }
}

function resetForm() {
  Object.assign(form, emptyForm(props.defaultPartyKind))
  licenses.value = []
  supplyItems.value = []
  originAddrs.value = []
  originDraft.value = ''
  prices.value = []
  changeLogs.value = []
  perf.value = null
  detailTab.value = props.initialTab || 'profile'
}

async function loadChangeLogs() {
  if (!currentId.value) {
    changeLogs.value = []
    return
  }
  const res = await purchaseApi.supplierChangeLogs(currentId.value, 'page_num=1&page_size=50')
  if (res.code !== 1) {
    changeLogs.value = []
    return
  }
  changeLogs.value = ((res.data as { list?: Row[] })?.list) || []
}

async function loadDetailTabs() {
  if (!currentId.value) return
  const id = currentId.value
  const [lic, items, ph, pf, ch, oa] = await Promise.all([
    purchaseApi.licenses(id),
    purchaseApi.supplyItems(id),
    purchaseApi.priceHistories(`supplier_id=${id}&page_size=50`),
    purchaseApi.performance(id),
    purchaseApi.supplierChangeLogs(id, 'page_num=1&page_size=50'),
    purchaseApi.originAddresses(id),
  ])
  licenses.value = ((lic.data as { list?: Row[] })?.list) || []
  supplyItems.value = ((items.data as { list?: Row[] })?.list) || []
  prices.value = ((ph.data as { list?: Row[] })?.list) || []
  perf.value = (pf.data as Row) || null
  changeLogs.value = ((ch.data as { list?: Row[] })?.list) || []
  originAddrs.value = ((oa.data as { list?: Row[] })?.list) || []
}

async function addOriginAddr(asDefault = false) {
  if (!currentId.value) return
  const addr = originDraft.value.trim() || String(form.origin || '').trim()
  if (!addr) {
    ElMessage.warning('请填写产地地址')
    return
  }
  originSaving.value = true
  try {
    const res = await purchaseApi.addOriginAddress(currentId.value, {
      address: addr,
      is_default: asDefault,
    })
    if (res.code !== 1) {
      ElMessage.error(res.msg || '保存失败')
      return
    }
    originAddrs.value = ((res.data as { list?: Row[] })?.list) || originAddrs.value
    originDraft.value = ''
    if (asDefault) form.origin = addr
    ElMessage.success('已保存产地关联')
  } finally {
    originSaving.value = false
  }
}

async function setDefaultOrigin(row: Row) {
  if (!currentId.value) return
  const addr = String(row.address || '').trim()
  if (!addr) return
  const res = await purchaseApi.addOriginAddress(currentId.value, { address: addr, is_default: true })
  if (res.code !== 1) {
    ElMessage.error(res.msg || '设置失败')
    return
  }
  originAddrs.value = ((res.data as { list?: Row[] })?.list) || originAddrs.value
  form.origin = addr
  ElMessage.success('已设为默认产地')
}

async function removeOriginAddr(row: Row) {
  if (!currentId.value) return
  const addrId = Number(row.id || 0)
  if (addrId <= 0) {
    ElMessage.warning('档案产地请在保存档案时清空，或先新增为关联后再删')
    return
  }
  const res = await purchaseApi.removeOriginAddress(currentId.value, addrId)
  if (res.code !== 1) {
    ElMessage.error(res.msg || '删除失败')
    return
  }
  originAddrs.value = ((res.data as { list?: Row[] })?.list) || []
  ElMessage.success('已删除')
}

async function onDetailTabChange(name: string | number) {
  if (String(name) === 'changes') await loadChangeLogs()
}

async function openInternal() {
  resetForm()
  currentId.value = props.supplierId != null && Number(props.supplierId) > 0
    ? Number(props.supplierId)
    : null
  detailTab.value = props.initialTab || 'profile'
  if (!currentId.value) return
  const res = await purchaseApi.getSupplier(currentId.value)
  if (res.code !== 1) {
    ElMessage.error(res.msg)
    return
  }
  Object.assign(form, emptyForm(props.defaultPartyKind), res.data || {})
  if (!Array.isArray(form.contact_json)) {
    form.contact_json = [{ name: '', mobile: '', is_primary: true }]
  }
  await loadDetailTabs()
}

watch(
  () => [props.modelValue, props.supplierId, props.initialTab] as const,
  async ([open]) => {
    if (open) await openInternal()
  },
)

async function uploadOnly(file: File): Promise<string> {
  const res = await bizApi.upload(file)
  if (res.code !== 1) throw new Error(res.msg || '上传失败')
  const data = res.data as { url?: string; file_url?: string } | undefined
  const url = String(data?.url || data?.file_url || '').trim()
  if (!url) throw new Error('上传未返回 URL')
  return url
}

async function onUploadMedia(
  file: File,
  field: 'id_card_front_url' | 'id_card_back_url' | 'license_copy_url' | 'bank_card_front_url',
  ocr?: 'id-front' | 'id-back' | 'license',
) {
  uploading.value = true
  try {
    const url = await uploadOnly(file)
    form[field] = url
    if (ocr === 'id-front' || ocr === 'id-back') {
      const side = ocr === 'id-front' ? 'front' : 'back'
      const ocrRes = await purchaseApi.ocrIdCard(file, side)
      if (ocrRes.code !== 1) {
        ElMessage.warning(`已上传，OCR 失败：${ocrRes.msg}`)
        return false
      }
      const d = ocrRes.data || {}
      if (d.name && !String(form.name || '').trim()) form.name = d.name
      if (d.id_card_no) form.id_card_no = d.id_card_no
      if (d.address && !String(form.register_address || '').trim()) form.register_address = d.address
      ElMessage.success('已上传并识别')
    } else if (ocr === 'license') {
      const ocrRes = await purchaseApi.ocrBusinessLicense(file)
      if (ocrRes.code !== 1) {
        ElMessage.warning(`已上传，OCR 失败：${ocrRes.msg}`)
        return false
      }
      const d = ocrRes.data || {}
      if (d.name) form.name = d.name
      if (d.uscc) form.uscc = d.uscc
      if (d.legal_person) form.legal_person = d.legal_person
      if (d.address) form.register_address = d.address
      if (d.name && !String(form.invoice_title || '').trim()) form.invoice_title = d.name
      ElMessage.success('已上传并识别')
    } else {
      ElMessage.success('已上传')
    }
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '上传失败')
  } finally {
    uploading.value = false
  }
  return false
}

async function onUploadLicenseAttachment(file: File, row: Row) {
  uploading.value = true
  try {
    row.attachment_url = await uploadOnly(file)
    ElMessage.success('附件已上传')
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '上传失败')
  } finally {
    uploading.value = false
  }
  return false
}

async function save() {
  if (!String(form.name || '').trim()) {
    return ElMessage.warning('请填写名称')
  }
  const kycMsg = validateSupplierKycForm(form)
  if (kycMsg) {
    detailTab.value = 'profile'
    return ElMessage.warning(kycMsg)
  }
  saving.value = true
  try {
    const body = { ...form }
    let res
    if (editing.value && currentId.value) {
      res = await purchaseApi.updateSupplier(currentId.value, body)
    } else {
      res = await purchaseApi.createSupplier(body)
    }
    if (res.code !== 1) return ElMessage.error(supplierApiError(res.msg))
    ElMessage.success('已保存')
    currentId.value = Number((res.data as Row)?.id || currentId.value)
    Object.assign(form, res.data || form)
    await loadDetailTabs()
    emit('saved')
  } finally {
    saving.value = false
  }
}

function addContact() {
  const arr = Array.isArray(form.contact_json) ? [...(form.contact_json as Row[])] : []
  arr.push({ name: '', mobile: '', is_primary: false })
  form.contact_json = arr
}

function addLicense() {
  licenses.value.push({ license_type: 'business', license_no: '', expire_date: '', attachment_url: '' })
}

async function saveLicenses() {
  if (!currentId.value) return ElMessage.warning('请先保存供应商档案')
  const res = await purchaseApi.saveLicenses(currentId.value, licenses.value)
  if (res.code !== 1) return ElMessage.error(res.msg)
  licenses.value = ((res.data as { list?: Row[] })?.list) || licenses.value
  ElMessage.success('证照已保存')
  emit('saved')
}

function addSupply() {
  supplyItems.value.push({ product_id: 1, is_preferred: false, moq: 0, lead_time_days: 3, last_price: 0 })
}

async function saveSupply() {
  if (!currentId.value) return ElMessage.warning('请先保存供应商档案')
  const res = await purchaseApi.saveSupplyItems(currentId.value, supplyItems.value)
  if (res.code !== 1) return ElMessage.error(res.msg)
  supplyItems.value = ((res.data as { list?: Row[] })?.list) || supplyItems.value
  ElMessage.success('可供物料已保存')
  emit('saved')
}

function formatChangeVal(field: unknown, val: unknown): string {
  const s = String(val ?? '')
  if (!s) return '-'
  if (isMediaChangeField(field)) {
    const short = s.length > 36 ? `${s.slice(0, 18)}…${s.slice(-12)}` : s
    return short
  }
  return s
}
</script>

<template>
  <el-dialog v-model="visible" :title="dialogTitle" width="var(--drawer-xl)" destroy-on-close>
    <el-tabs v-model="detailTab" @tab-change="onDetailTabChange">
      <el-tab-pane label="档案" name="profile">
        <el-form label-width="110px" v-loading="uploading">
          <el-row :gutter="12">
            <el-col :span="12"><el-form-item label="编码"><el-input v-model="form.code" :disabled="editing" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="名称"><el-input v-model="form.name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="简称"><el-input v-model="form.short_name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="助记码"><el-input v-model="form.mnemonic" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="主体">
              <div class="party-kind-row">
                <el-tag
                  size="default"
                  :type="isPerson ? 'success' : 'primary'"
                  effect="dark"
                >
                  {{ supplierPartyKindLabel(form.party_kind) }}
                </el-tag>
                <el-select
                  v-if="!editing"
                  v-model="form.party_kind"
                  style="flex:1"
                >
                  <el-option label="企业" value="enterprise" />
                  <el-option label="个人" value="person" />
                </el-select>
              </div>
            </el-form-item></el-col>
            <el-col :span="12"><el-form-item label="类型">
              <el-select v-model="form.supplier_type" style="width:100%">
                <el-option label="原料" value="raw" /><el-option label="辅料" value="aux" />
                <el-option label="包材" value="pack" /><el-option label="物流" value="logistics" />
                <el-option label="委外" value="outsource" /><el-option label="服务" value="service" />
              </el-select>
            </el-form-item></el-col>
            <el-col :span="12"><el-form-item label="等级"><EnumSelect v-model="form.rating" :options="SUPPLIER_RATING_OPTIONS" :clearable="false" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="首选"><el-switch v-model="form.is_preferred" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="默认产地">
              <el-input v-model="form.origin" placeholder="可空；多地址请到「产地关联」页签管理" />
            </el-form-item></el-col>
            <el-col :span="12"><el-form-item label="默认单价"><el-input-number v-model="form.default_unit_price" :min="0" :step="0.01" style="width:100%" /></el-form-item></el-col>
            <el-col v-if="editing" :span="12"><el-form-item label="状态">
              <el-input :model-value="supplierStatusLabel(form.status)" disabled />
            </el-form-item></el-col>
            <el-col v-if="editing" :span="12"><el-form-item label="创建时间">
              <el-input :model-value="String(form.created_at || '-')" disabled />
            </el-form-item></el-col>
            <el-col v-if="editing" :span="12"><el-form-item label="更新时间">
              <el-input :model-value="String(form.updated_at || '-')" disabled />
            </el-form-item></el-col>
          </el-row>

          <div class="sub">联系与 KYC（{{ isPerson ? '个人' : '企业' }}）</div>
          <el-row v-if="isPerson" :gutter="12">
            <el-col :span="12"><el-form-item label="手机" required><el-input v-model="form.mobile" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="身份证号"><el-input v-model="form.id_card_no" /></el-form-item></el-col>
            <el-col :span="24"><el-form-item label="住址"><el-input v-model="form.register_address" /></el-form-item></el-col>
          </el-row>
          <el-row v-else :gutter="12">
            <el-col :span="12"><el-form-item label="法人手机" required><el-input v-model="form.legal_mobile" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="备用手机"><el-input v-model="form.mobile" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="信用代码"><el-input v-model="form.uscc" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="法人"><el-input v-model="form.legal_person" /></el-form-item></el-col>
            <el-col :span="24"><el-form-item label="注册地址"><el-input v-model="form.register_address" /></el-form-item></el-col>
          </el-row>

          <div class="sub">证件影像（上传 / OCR，点图预览）</div>
          <el-row v-if="isPerson" :gutter="12">
            <el-col :span="12">
              <el-form-item label="身份证正" required>
                <div class="media-field">
                  <el-input v-model="form.id_card_front_url" placeholder="影像 URL" />
                  <div class="media-actions">
                    <el-upload :show-file-list="false" accept="image/*" :before-upload="(f: File) => onUploadMedia(f, 'id_card_front_url', 'id-front')">
                      <el-button size="small" type="primary" plain>上传并识别</el-button>
                    </el-upload>
                  </div>
                  <img v-if="form.id_card_front_url" class="thumb" :src="mediaUrl(form.id_card_front_url)" alt="正" @click="openPreview(form.id_card_front_url)" />
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="身份证反" required>
                <div class="media-field">
                  <el-input v-model="form.id_card_back_url" placeholder="影像 URL" />
                  <div class="media-actions">
                    <el-upload :show-file-list="false" accept="image/*" :before-upload="(f: File) => onUploadMedia(f, 'id_card_back_url', 'id-back')">
                      <el-button size="small" type="primary" plain>上传并识别</el-button>
                    </el-upload>
                  </div>
                  <img v-if="form.id_card_back_url" class="thumb" :src="mediaUrl(form.id_card_back_url)" alt="反" @click="openPreview(form.id_card_back_url)" />
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="银行卡正">
                <div class="media-field">
                  <el-input v-model="form.bank_card_front_url" placeholder="影像 URL" />
                  <div class="media-actions">
                    <el-upload :show-file-list="false" accept="image/*" :before-upload="(f: File) => onUploadMedia(f, 'bank_card_front_url')">
                      <el-button size="small">上传</el-button>
                    </el-upload>
                  </div>
                  <img v-if="form.bank_card_front_url" class="thumb" :src="mediaUrl(form.bank_card_front_url)" alt="银行卡" @click="openPreview(form.bank_card_front_url)" />
                </div>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row v-else :gutter="12">
            <el-col :span="12">
              <el-form-item label="执照副本" required>
                <div class="media-field">
                  <el-input v-model="form.license_copy_url" placeholder="影像 URL" />
                  <div class="media-actions">
                    <el-upload :show-file-list="false" accept="image/*" :before-upload="(f: File) => onUploadMedia(f, 'license_copy_url', 'license')">
                      <el-button size="small" type="primary" plain>上传并识别</el-button>
                    </el-upload>
                  </div>
                  <img v-if="form.license_copy_url" class="thumb" :src="mediaUrl(form.license_copy_url)" alt="执照" @click="openPreview(form.license_copy_url)" />
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="银行卡正">
                <div class="media-field">
                  <el-input v-model="form.bank_card_front_url" placeholder="影像 URL" />
                  <div class="media-actions">
                    <el-upload :show-file-list="false" accept="image/*" :before-upload="(f: File) => onUploadMedia(f, 'bank_card_front_url')">
                      <el-button size="small">上传</el-button>
                    </el-upload>
                  </div>
                  <img v-if="form.bank_card_front_url" class="thumb" :src="mediaUrl(form.bank_card_front_url)" alt="银行卡" @click="openPreview(form.bank_card_front_url)" />
                </div>
              </el-form-item>
            </el-col>
          </el-row>

          <div class="sub">结算与银行</div>
          <el-row :gutter="12">
            <el-col :span="12"><el-form-item label="结算方式"><EnumSelect v-model="form.settle_method" :options="SETTLE_METHOD_OPTIONS" :clearable="false" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="账期天"><el-input-number v-model="form.payment_days" :min="0" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="币种"><EnumSelect v-model="form.currency" :options="CURRENCY_OPTIONS" :clearable="false" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="默认仓库"><WarehouseSelect v-model="form.default_warehouse_id" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="开户行"><el-input v-model="form.bank_name" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="账号"><el-input v-model="form.bank_account" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="发票抬头"><el-input v-model="form.invoice_title" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="税号"><el-input v-model="form.tax_no" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="信用额度"><el-input-number v-model="form.credit_limit" :min="0" :step="100" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="税率%"><el-input-number v-model="form.tax_rate" :min="0" :max="100" :step="0.01" style="width:100%" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="交期天"><el-input-number v-model="form.lead_time_days" :min="0" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="主档 MOQ"><el-input-number v-model="form.moq" :min="0" style="width:100%" /></el-form-item></el-col>
            <el-col :span="24"><el-form-item label="备注"><el-input v-model="form.remark" type="textarea" /></el-form-item></el-col>
          </el-row>
          <div class="sub">联系人</div>
          <div v-for="(c,i) in (form.contact_json as Row[])" :key="i" class="contact-row">
            <el-input v-model="c.name" placeholder="姓名" />
            <el-input v-model="c.mobile" placeholder="手机" />
            <el-switch v-model="c.is_primary" active-text="主" />
          </div>
          <el-button size="small" @click="addContact">加联系人</el-button>
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="产地关联" name="origins" :disabled="!editing">
        <p class="muted" style="margin:0 0 8px">可关联多条产品产地；入库时可下拉选用。手输新地址会在过磅时自动记住。</p>
        <div class="origin-add-row">
          <el-input v-model="originDraft" placeholder="新增产地地址" clearable @keyup.enter="addOriginAddr(false)" />
          <el-button type="primary" :loading="originSaving" @click="addOriginAddr(false)">添加</el-button>
          <el-button :loading="originSaving" @click="addOriginAddr(true)">添加并设默认</el-button>
        </div>
        <el-empty v-if="!originAddrs.length" description="暂无关联产地（允许为空）" />
        <el-table v-else :data="originAddrs" size="small" border style="margin-top:8px">
          <el-table-column prop="address" label="产地地址" min-width="200" />
          <el-table-column label="默认" width="80" align="center">
            <template #default="{ row }">
              <el-tag v-if="row.is_default" type="success" size="small">默认</el-tag>
              <span v-else class="muted">-</span>
            </template>
          </el-table-column>
          <el-table-column prop="use_count" label="使用次数" width="90" align="center" />
          <el-table-column label="操作" width="160" fixed="right">
            <template #default="{ row }">
              <el-button v-if="!row.is_default && Number(row.id||0) > 0" link type="primary" @click="setDefaultOrigin(row)">设默认</el-button>
              <el-button v-if="Number(row.id||0) > 0" link type="danger" @click="removeOriginAddr(row)">删除</el-button>
              <span v-else class="muted">档案字段</span>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="证照" name="licenses" :disabled="!editing">
        <el-button size="small" @click="addLicense">新增</el-button>
        <el-button size="small" type="primary" @click="saveLicenses">保存证照</el-button>
        <TableOrCards :data="licenses" :columns="licenseCols" style="margin-top:8px">
          <el-table :data="licenses" size="small" border style="margin-top:8px">
            <el-table-column label="类型" min-width="140">
              <template #default="{ row }"><EnumSelect v-model="row.license_type" :options="LICENSE_TYPE_OPTIONS" style="width:100%" /></template>
            </el-table-column>
            <el-table-column label="号码" min-width="140">
              <template #default="{ row }"><el-input v-model="row.license_no" /></template>
            </el-table-column>
            <el-table-column label="到期日" width="160">
              <template #default="{ row }"><el-date-picker v-model="row.expire_date" type="date" value-format="YYYY-MM-DD" style="width:100%" /></template>
            </el-table-column>
            <el-table-column label="附件" min-width="180">
              <template #default="{ row }">
                <div class="media-field">
                  <el-upload :show-file-list="false" accept="image/*,.pdf" :before-upload="(f: File) => onUploadLicenseAttachment(f, row)">
                    <el-button size="small">上传</el-button>
                  </el-upload>
                  <img
                    v-if="row.attachment_url"
                    class="thumb"
                    :src="mediaUrl(row.attachment_url)"
                    alt="证照附件"
                    @click="openPreview(row.attachment_url)"
                  />
                </div>
              </template>
            </el-table-column>
          </el-table>
          <template #title="{ row }">
            <EnumSelect v-model="row.license_type" :options="LICENSE_TYPE_OPTIONS" style="width:100%" />
          </template>
          <template #field-license_no="{ row }"><el-input v-model="row.license_no" /></template>
          <template #field-expire_date="{ row }">
            <el-date-picker v-model="row.expire_date" type="date" value-format="YYYY-MM-DD" style="width:100%" />
          </template>
          <template #field-attachment_url="{ row }">
            <el-button v-if="row.attachment_url" link type="primary" @click="openPreview(row.attachment_url)">预览</el-button>
            <span v-else>-</span>
          </template>
        </TableOrCards>
      </el-tab-pane>

      <el-tab-pane label="可供物料" name="supply" :disabled="!editing">
        <el-button size="small" @click="addSupply">新增</el-button>
        <el-button size="small" type="primary" @click="saveSupply">保存</el-button>
        <TableOrCards :data="supplyItems" :columns="supplyCols" style="margin-top:8px">
          <el-table :data="supplyItems" size="small" border style="margin-top:8px">
            <el-table-column label="物料" width="180"><template #default="{row}"><ProductSelect v-model="row.product_id" :clearable="false" style="width:100%" /></template></el-table-column>
            <el-table-column label="首选" width="80"><template #default="{row}"><el-switch v-model="row.is_preferred" /></template></el-table-column>
            <el-table-column label="MOQ"><template #default="{row}"><el-input-number v-model="row.moq" :min="0" /></template></el-table-column>
            <el-table-column label="交期"><template #default="{row}"><el-input-number v-model="row.lead_time_days" :min="0" /></template></el-table-column>
            <el-table-column label="最近价"><template #default="{row}"><el-input-number v-model="row.last_price" :min="0" :step="0.01" /></template></el-table-column>
          </el-table>
          <template #title="{ row }">
            <ProductSelect v-model="row.product_id" :clearable="false" style="width:100%" />
          </template>
          <template #field-is_preferred="{ row }"><el-switch v-model="row.is_preferred" /></template>
          <template #field-moq="{ row }"><el-input-number v-model="row.moq" :min="0" /></template>
          <template #field-lead_time_days="{ row }"><el-input-number v-model="row.lead_time_days" :min="0" /></template>
          <template #field-last_price="{ row }"><el-input-number v-model="row.last_price" :min="0" :step="0.01" /></template>
        </TableOrCards>
      </el-tab-pane>

      <el-tab-pane label="价格历史" name="prices" :disabled="!editing">
        <TableOrCards :data="prices" :columns="priceCols">
          <el-table :data="prices" size="small" border>
            <el-table-column prop="product_id" label="物料" />
            <el-table-column prop="price" label="价格" />
            <el-table-column prop="biz_date" label="日期" />
            <el-table-column prop="source_doc_id" label="来源入库" />
          </el-table>
        </TableOrCards>
      </el-tab-pane>

      <el-tab-pane label="绩效" name="perf" :disabled="!editing">
        <el-descriptions v-if="perf" :column="2" border size="small">
          <el-descriptions-item label="采购额">{{ perf.purchase_amount }}</el-descriptions-item>
          <el-descriptions-item label="采购量">{{ perf.purchase_qty }}</el-descriptions-item>
          <el-descriptions-item label="合格率">{{ Number(perf.pass_rate||0).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="退货率">{{ Number(perf.return_rate||0).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="入库单数">{{ perf.inbound_count }}</el-descriptions-item>
          <el-descriptions-item label="最近采购">{{ perf.last_purchase_date || '-' }}</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane label="变更记录" name="changes" :disabled="!editing">
        <el-empty v-if="!changeLogs.length" description="暂无变更记录" />
        <el-timeline v-else>
          <el-timeline-item
            v-for="log in changeLogs"
            :key="String(log.id)"
            :timestamp="String(log.created_at || '')"
            placement="top"
          >
            <div class="chg-head">
              <strong>{{ actionLabel[String(log.action)] || log.action }}</strong>
              <span class="muted"> · {{ log.actor_name || ('用户#' + (log.actor_user_id || '-')) }}</span>
            </div>
            <ul v-if="Array.isArray(log.changes) && (log.changes as Row[]).length" class="chg-list">
              <li v-for="(ch, idx) in (log.changes as Row[])" :key="idx">
                <span class="chg-label">{{ ch.label || ch.field }}</span>：
                <template v-if="isMediaChangeField(ch.field)">
                  <a v-if="ch.before" href="javascript:;" @click.prevent="openPreview(ch.before)">前</a>
                  <span v-else>-</span>
                  →
                  <a v-if="ch.after" href="javascript:;" @click.prevent="openPreview(ch.after)">后</a>
                  <span v-else>-</span>
                  <span class="muted"> ({{ formatChangeVal(ch.field, ch.after || ch.before) }})</span>
                </template>
                <template v-else>
                  {{ formatChangeVal(ch.field, ch.before) }} → {{ formatChangeVal(ch.field, ch.after) }}
                </template>
              </li>
            </ul>
            <div v-if="log.remark" class="muted">备注：{{ log.remark }}</div>
          </el-timeline-item>
        </el-timeline>
      </el-tab-pane>
    </el-tabs>
    <template #footer>
      <el-button @click="visible = false">关闭</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存档案</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="previewVisible" title="证件预览" width="640px" append-to-body>
    <img v-if="previewUrl" :src="previewUrl" alt="preview" style="max-width:100%;display:block;margin:0 auto" />
  </el-dialog>
</template>

<style scoped>
.muted { color: #5c6b75; font-size: 13px; }
.party-kind-row { display: flex; align-items: center; gap: 8px; width: 100%; }
.sub { font-weight: 600; margin: 12px 0 8px; }
.contact-row { display: grid; grid-template-columns: 1fr 1fr auto; gap: 8px; margin-bottom: 8px; }
.media-field { display: flex; flex-direction: column; gap: 6px; width: 100%; }
.media-actions { display: flex; gap: 8px; flex-wrap: wrap; }
.thumb { width: 96px; height: 72px; object-fit: cover; border-radius: 6px; border: 1px solid #d5dde3; cursor: pointer; background: #f5f7fa; }
.chg-head { margin-bottom: 4px; }
.chg-list { margin: 0; padding-left: 18px; color: #303133; font-size: 13px; }
.chg-label { color: #606266; }
.origin-add-row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
.origin-add-row .el-input { flex: 1; min-width: 200px; }
</style>
