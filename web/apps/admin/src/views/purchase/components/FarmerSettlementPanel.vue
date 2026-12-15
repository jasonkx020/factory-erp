<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { purchaseApi, bizApi, financeApi, getApiBase } from '@erp/shared'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'

type Row = Record<string, unknown>

const props = withDefaults(defineProps<{ compact?: boolean }>(), { compact: false })
const route = useRoute()

const statusLabel: Record<string, string> = {
  settle_pending: '待支付',
  pending: '待支付',
  open: '待处理',
  settle_paid: '已支付',
  paid: '已支付',
}

function settlementStatusLabel(st: unknown): string {
  const k = String(st || '').trim().toLowerCase()
  return statusLabel[k] || (k ? String(st) : '-')
}

const cols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '结算单', primary: true },
  { prop: 'farmer_name', label: '农户' },
  { prop: 'biz_date', label: '业务日' },
  { prop: 'amount', label: '应付合计' },
  { prop: 'status', label: '状态', format: (v) => settlementStatusLabel(v) },
]

function isPending(row: Row): boolean {
  const st = String(row.status || '')
  return st === 'settle_pending' || st === 'open'
}

function isFieldPaid(row: Row): boolean {
  return String(row.pay_source || '') === 'field_app'
}

function payChannelLabel(row: Row): string {
  const ch = String(row.pay_channel || '').toLowerCase()
  if (ch === 'cash') return '现金'
  if (ch === 'wechat_transfer') return '微信转账'
  if (ch === 'bank_transfer') return '银行转账'
  if (!ch) return '-'
  return ch
}

function paySourceLabel(row: Row): string {
  const s = String(row.pay_source || '')
  if (s === 'field_app') return 'App 现场'
  if (s === 'admin_finance') return 'Admin 财务'
  return s || '-'
}

function mediaUrl(path: unknown): string {
  const p = String(path || '').trim()
  if (!p) return ''
  if (/^https?:\/\//i.test(p)) return p
  const origin = getApiBase().replace(/\/api\/v1\/?$/, '')
  return p.startsWith('/') ? `${origin}${p}` : `${origin}/${p}`
}

function money(v: unknown): string {
  const n = Number(v || 0)
  return Number.isFinite(n) ? n.toFixed(2) : '0.00'
}

const loading = ref(false)
const list = ref<Row[]>([])
const total = ref(0)
const pageNum = ref(1)
const pageSize = ref(20)
const filter = reactive({
  status: 'settle_pending' as string,
  q: '',
  biz_date_from: '',
  biz_date_to: '',
})
const board = reactive({
  pending_count: 0,
  pending_amount: 0,
  paid_count: 0,
  paid_amount: 0,
})
const farmerSummary = ref<Row[]>([])

const detailOpen = ref(false)
const detail = ref<Row | null>(null)
const pricing = reactive({
  unit_price: 0,
  freight_fee: 0,
  loading_fee: 0,
  weigh_fee: 0,
  remark: '',
})
const pricingSaving = ref(false)

const previewUrl = ref('')
const previewVisible = ref(false)

const payDlg = ref(false)
const payRow = ref<Row | null>(null)
const fundAccounts = ref<Row[]>([])
const payForm = reactive({
  fund_account_id: 0,
  transfer_no: '',
  pay_evidence_url: '',
})

const correctDlg = ref(false)
const correctForm = reactive({ id: 0, reason: '', unit_price: '' })

const pricingTotal = computed(() => {
  const net = Number(detail.value?.net_weight || 0)
  const goods = net * Number(pricing.unit_price || 0)
  return goods + Number(pricing.freight_fee || 0) + Number(pricing.loading_fee || 0) + Number(pricing.weigh_fee || 0)
})
const pricingGoods = computed(() => Number(detail.value?.net_weight || 0) * Number(pricing.unit_price || 0))

function dateStr(v: unknown): string {
  return typeof v === 'string' ? v : ''
}

async function loadBoard() {
  const qs = new URLSearchParams()
  if (dateStr(filter.biz_date_from)) qs.set('biz_date_from', dateStr(filter.biz_date_from))
  if (dateStr(filter.biz_date_to)) qs.set('biz_date_to', dateStr(filter.biz_date_to))
  const res = await purchaseApi.farmerSettlementSummary(qs.toString())
  if (res.code !== 1) return
  const data = (res.data || {}) as Row
  board.pending_count = Number(data.pending_count || 0)
  board.pending_amount = Number(data.pending_amount || 0)
  board.paid_count = Number(data.paid_count || 0)
  board.paid_amount = Number(data.paid_amount || 0)
  farmerSummary.value = ((data.list as Row[]) || []).slice(0, 8)
}

async function loadList() {
  loading.value = true
  try {
    const qs = new URLSearchParams()
    qs.set('page_num', String(pageNum.value))
    qs.set('page_size', String(pageSize.value))
    if (filter.status) qs.set('status', filter.status)
    if (filter.q.trim()) qs.set('q', filter.q.trim())
    if (dateStr(filter.biz_date_from)) qs.set('biz_date_from', dateStr(filter.biz_date_from))
    if (dateStr(filter.biz_date_to)) qs.set('biz_date_to', dateStr(filter.biz_date_to))
    const res = await purchaseApi.farmerSettlements(qs.toString())
    if (res.code !== 1) return ElMessage.error(res.msg)
    const data = res.data as { list?: Row[]; total?: number }
    list.value = (data?.list || []).map((row) => ({
      ...row,
      status_label: settlementStatusLabel(row.status),
    }))
    total.value = Number(data?.total || list.value.length)
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await Promise.all([loadBoard(), loadList()])
}

function onFilterChange() {
  pageNum.value = 1
  void refresh()
}

function openPreview(path: unknown) {
  const u = mediaUrl(path)
  if (!u) return
  previewUrl.value = u
  previewVisible.value = true
}

function fillPricing(row: Row) {
  pricing.unit_price = Number(row.unit_price || 0)
  pricing.freight_fee = Number(row.freight_fee || 0)
  pricing.loading_fee = Number(row.loading_fee || 0)
  pricing.weigh_fee = Number(row.weigh_fee || 0)
  pricing.remark = String(row.remark || '')
}

async function openDetail(row: Row, editPricing = false) {
  const res = await purchaseApi.getFarmerSettlement(Number(row.id))
  if (res.code !== 1) {
    detail.value = { ...row }
  } else {
    detail.value = (res.data as Row) || { ...row }
  }
  fillPricing(detail.value)
  detailOpen.value = true
  if (editPricing && !isPending(detail.value)) {
    ElMessage.warning('已支付单据不可核价')
  }
}

async function savePricing() {
  if (!detail.value || !isPending(detail.value)) return ElMessage.warning('仅待支付可核价')
  pricingSaving.value = true
  try {
    const res = await purchaseApi.updateFarmerSettlement(Number(detail.value.id), {
      unit_price: pricing.unit_price,
      freight_fee: pricing.freight_fee,
      loading_fee: pricing.loading_fee,
      weigh_fee: pricing.weigh_fee,
      remark: pricing.remark,
    })
    if (res.code !== 1) return ElMessage.error(res.msg)
    detail.value = (res.data as Row) || detail.value
    fillPricing(detail.value)
    ElMessage.success('核价已保存')
    await refresh()
  } finally {
    pricingSaving.value = false
  }
}

async function loadFundAccounts() {
  try {
    const r = await financeApi.fundAccounts()
    fundAccounts.value = ((r.data as { list?: Row[] })?.list) || []
    if (!payForm.fund_account_id && fundAccounts.value[0]) {
      payForm.fund_account_id = Number(fundAccounts.value[0].id)
    }
  } catch {
    fundAccounts.value = []
  }
}

async function openPay(row: Row) {
  const res = await purchaseApi.getFarmerSettlement(Number(row.id))
  payRow.value = res.code === 1 ? ((res.data as Row) || row) : { ...row }
  payForm.transfer_no = ''
  payForm.pay_evidence_url = ''
  payForm.fund_account_id = fundAccounts.value[0] ? Number(fundAccounts.value[0].id) : 0
  fillPricing(payRow.value)
  payDlg.value = true
  void loadFundAccounts()
}

async function uploadPayEvidence(file: File) {
  const res = await bizApi.upload(file)
  if (res.code !== 1) {
    ElMessage.error(res.msg)
    return false
  }
  const url = String((res.data as Row)?.url || (res.data as Row)?.file_url || '')
  if (!url) {
    ElMessage.error('上传无返回地址')
    return false
  }
  payForm.pay_evidence_url = url
  ElMessage.success('支付凭证已上传')
  return false
}

async function doPay() {
  if (!payRow.value) return
  if (!payForm.transfer_no || !payForm.pay_evidence_url) return ElMessage.warning('转账单号与支付凭证必填')
  if (!payForm.fund_account_id) return ElMessage.warning('请选择资金账户')
  // 支付前先落核价，保证费用拆分与合计一致
  const upd = await purchaseApi.updateFarmerSettlement(Number(payRow.value.id), {
    unit_price: pricing.unit_price,
    freight_fee: pricing.freight_fee,
    loading_fee: pricing.loading_fee,
    weigh_fee: pricing.weigh_fee,
  })
  if (upd.code !== 1) return ElMessage.error(upd.msg || '核价保存失败')
  const res = await purchaseApi.payFarmerSettlement(Number(payRow.value.id), { ...payForm })
  if (res.code !== 1) {
    const msg = res.msg === 'PERIOD_CLOSED' ? '该期间已月结，不可入账'
      : res.msg === 'FUND_ACCOUNT_REQUIRED' ? '请选择资金账户'
        : res.msg
    return ElMessage.error(msg)
  }
  ElMessage.success(
    res.data && (res.data as Row).ticket_id
      ? `已支付关单，关联工单 #${(res.data as Row).ticket_id} 已办结`
      : '已支付关单',
  )
  payDlg.value = false
  detailOpen.value = false
  await refresh()
}

function openCorrect(row: Row) {
  correctForm.id = Number(row.id)
  correctForm.reason = ''
  correctForm.unit_price = String(row.unit_price ?? '')
  correctDlg.value = true
}

async function doCorrect() {
  if (!correctForm.reason) return ElMessage.warning('请填写纠错原因')
  if (correctForm.unit_price === '') return ElMessage.warning('请填写单价')
  const res = await bizApi.correct({
    biz_type: 'farmer_settlement',
    biz_id: correctForm.id,
    action: 'correct',
    reason: correctForm.reason,
    fields: { unit_price: Number(correctForm.unit_price) },
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已记录纠错审计')
  correctDlg.value = false
  await refresh()
}

function applyRouteQuery() {
  const q = String(route.query.q || '').trim()
  if (!q) return
  filter.q = q
  // 深链进结算台时放宽状态，避免默认「待支付」漏掉已结清核对
  if (!filter.status) filter.status = ''
  else if (filter.status === 'settle_pending') filter.status = ''
}

watch(() => [filter.status, filter.biz_date_from, filter.biz_date_to], () => onFilterChange())
watch(
  () => String(route.query.q || ''),
  () => {
    applyRouteQuery()
    onFilterChange()
  },
)

onMounted(() => {
  applyRouteQuery()
  void refresh()
})
</script>

<template>
  <div class="settle-panel" v-loading="loading">
    <el-alert
      type="info"
      show-icon
      :closable="false"
      class="mb"
      title="支付前核价确认；田间「先结后入」由 App 登记凭证结清；日常到厂单在此核价转账。凭证可回看。"
    />

    <div class="board">
      <div class="stat" data-tone="warning">
        <span class="stat-label">待支付</span>
        <strong class="stat-value">{{ board.pending_count }} 笔</strong>
        <span class="stat-sub">¥ {{ money(board.pending_amount) }}</span>
      </div>
      <div class="stat" data-tone="success">
        <span class="stat-label">已支付</span>
        <strong class="stat-value">{{ board.paid_count }} 笔</strong>
        <span class="stat-sub">¥ {{ money(board.paid_amount) }}</span>
      </div>
      <div v-if="!compact && farmerSummary.length" class="stat wide" data-tone="info">
        <span class="stat-label">按农户汇总（当前筛选口径）</span>
        <div class="sum-list">
          <span v-for="x in farmerSummary" :key="String(x.farmer_id)" class="sum-item">
            {{ x.farmer_name || ('#' + x.farmer_id) }} · {{ x.count }}笔 · ¥{{ money(x.amount) }}
          </span>
        </div>
      </div>
    </div>

    <div class="toolbar">
      <el-select v-model="filter.status" clearable placeholder="状态" style="width:120px" @change="onFilterChange">
        <el-option label="待支付" value="settle_pending" />
        <el-option label="已支付" value="settle_paid" />
      </el-select>
      <el-date-picker
        v-model="filter.biz_date_from"
        type="date"
        value-format="YYYY-MM-DD"
        placeholder="业务日起"
        style="width:140px"
      />
      <el-date-picker
        v-model="filter.biz_date_to"
        type="date"
        value-format="YYYY-MM-DD"
        placeholder="业务日止"
        style="width:140px"
      />
      <el-input
        v-model="filter.q"
        clearable
        placeholder="单号 / 农户 / 手机"
        style="width:200px"
        @keyup.enter="onFilterChange"
        @clear="onFilterChange"
      />
      <el-button type="primary" @click="onFilterChange">查询</el-button>
      <el-button @click="refresh">刷新</el-button>
      <span class="muted">共 {{ total }} 单</span>
    </div>

    <TableOrCards :data="list" :loading="loading" :columns="cols">
      <el-table :data="list" size="small" border stripe @row-dblclick="(row: Row) => openDetail(row)">
        <el-table-column prop="doc_no" label="结算单" width="150" />
        <el-table-column prop="farmer_name" label="农户" min-width="100" />
        <el-table-column prop="biz_date" label="业务日" width="110" />
        <el-table-column prop="net_weight" label="净重" width="80" />
        <el-table-column prop="unit_price" label="单价" width="80" />
        <el-table-column prop="goods_amount" label="货款" width="90" />
        <el-table-column prop="freight_fee" label="运费" width="70" />
        <el-table-column prop="loading_fee" label="装卸" width="70" />
        <el-table-column prop="weigh_fee" label="过磅费" width="70" />
        <el-table-column prop="amount" label="应付合计" width="100" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="isPending(row) ? 'warning' : 'success'">
              {{ settlementStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="支付来源" width="100">
          <template #default="{ row }">{{ paySourceLabel(row) }}</template>
        </el-table-column>
        <el-table-column label="渠道" width="90">
          <template #default="{ row }">{{ payChannelLabel(row) }}</template>
        </el-table-column>
        <el-table-column prop="transfer_no" label="转账单号" min-width="110" />
        <el-table-column prop="paid_at" label="支付时间" width="160" />
        <el-table-column label="凭证" width="70">
          <template #default="{ row }">
            <el-button
              v-if="row.pay_evidence_url"
              link
              type="primary"
              @click="previewUrl = mediaUrl(row.pay_evidence_url); previewVisible = true"
            >查看</el-button>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDetail(row)">详情</el-button>
            <el-button v-if="isPending(row)" link type="warning" @click="openDetail(row, true)">核价</el-button>
            <el-button v-if="isPending(row) && !isFieldPaid(row)" link type="success" @click="openPay(row)">支付关单</el-button>
            <el-tag v-if="isFieldPaid(row)" size="small" type="success" effect="plain">现场已付</el-tag>
            <el-button v-if="isPending(row)" link type="danger" @click="openCorrect(row)">纠错</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #field-status="{ row }">{{ settlementStatusLabel(row.status) }}</template>
      <template #actions="{ row }">
        <el-button link type="primary" @click="openDetail(row)">详情</el-button>
        <el-button v-if="isPending(row) && !isFieldPaid(row)" link type="success" @click="openPay(row)">支付关单</el-button>
      </template>
    </TableOrCards>

    <div class="pager">
      <el-pagination
        v-model:current-page="pageNum"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        background
        @current-change="loadList"
        @size-change="() => { pageNum = 1; loadList() }"
      />
    </div>

    <el-drawer v-model="detailOpen" size="520px" :title="detail ? `结算详情 · ${detail.doc_no}` : '结算详情'">
      <template v-if="detail">
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="农户">{{ detail.farmer_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="业务日">{{ detail.biz_date || '-' }}</el-descriptions-item>
          <el-descriptions-item label="关联过磅">
            <span v-if="detail.weigh_ticket_id">
              {{ detail.weigh_doc_no || ('#' + detail.weigh_ticket_id) }}
              <span class="muted"> (ID {{ detail.weigh_ticket_id }})</span>
            </span>
            <span v-else>-</span>
          </el-descriptions-item>
          <el-descriptions-item label="净重">{{ detail.net_weight }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag size="small" :type="isPending(detail) ? 'warning' : 'success'">
              {{ settlementStatusLabel(detail.status) }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>

        <div class="sub">费用拆分{{ isPending(detail) ? '（可核价）' : '' }}</div>
        <el-form label-width="90px" size="small" :disabled="!isPending(detail)">
          <el-form-item label="单价"><el-input-number v-model="pricing.unit_price" :min="0" :step="0.01" style="width:100%" /></el-form-item>
          <el-form-item label="运费"><el-input-number v-model="pricing.freight_fee" :min="0" :step="0.01" style="width:100%" /></el-form-item>
          <el-form-item label="装卸费"><el-input-number v-model="pricing.loading_fee" :min="0" :step="0.01" style="width:100%" /></el-form-item>
          <el-form-item label="过磅费"><el-input-number v-model="pricing.weigh_fee" :min="0" :step="0.01" style="width:100%" /></el-form-item>
          <el-form-item label="货款">¥ {{ money(pricingGoods) }}</el-form-item>
          <el-form-item label="应付合计"><strong>¥ {{ money(pricingTotal) }}</strong></el-form-item>
          <el-form-item label="备注"><el-input v-model="pricing.remark" type="textarea" :rows="2" /></el-form-item>
        </el-form>
        <div v-if="isPending(detail)" class="actions">
          <el-button type="primary" :loading="pricingSaving" @click="savePricing">保存核价</el-button>
          <el-button v-if="!isFieldPaid(detail)" type="success" @click="openPay(detail)">支付关单</el-button>
        </div>

        <template v-if="!isPending(detail)">
          <div class="sub">支付信息</div>
          <el-descriptions :column="1" border size="small">
            <el-descriptions-item label="支付来源">{{ paySourceLabel(detail) }}</el-descriptions-item>
            <el-descriptions-item label="渠道">{{ payChannelLabel(detail) }}</el-descriptions-item>
            <el-descriptions-item label="转账单号">{{ detail.transfer_no || '-' }}</el-descriptions-item>
            <el-descriptions-item label="支付时间">{{ detail.paid_at || '-' }}</el-descriptions-item>
            <el-descriptions-item label="支付凭证">
              <img
                v-if="detail.pay_evidence_url"
                class="thumb"
                :src="mediaUrl(detail.pay_evidence_url)"
                alt="凭证"
                @click="openPreview(detail.pay_evidence_url)"
              />
              <span v-else>-</span>
            </el-descriptions-item>
          </el-descriptions>
        </template>
      </template>
    </el-drawer>

    <el-dialog v-model="payDlg" title="财务支付关单" width="520px" destroy-on-close>
      <div v-if="payRow" class="pay-breakdown">
        <div><span>农户</span><strong>{{ payRow.farmer_name || '-' }}</strong></div>
        <div><span>结算单</span><strong>{{ payRow.doc_no }}</strong></div>
        <div><span>净重 × 单价</span><strong>{{ payRow.net_weight }} × {{ pricing.unit_price }} = ¥{{ money(pricingGoods) }}</strong></div>
        <div><span>运费 / 装卸 / 过磅</span><strong>{{ money(pricing.freight_fee) }} / {{ money(pricing.loading_fee) }} / {{ money(pricing.weigh_fee) }}</strong></div>
        <div class="total"><span>应付合计</span><strong>¥ {{ money(pricingTotal) }}</strong></div>
      </div>
      <el-form label-width="110px" style="margin-top:12px">
        <el-form-item label="单价"><el-input-number v-model="pricing.unit_price" :min="0" :step="0.01" style="width:100%" /></el-form-item>
        <el-form-item label="运费"><el-input-number v-model="pricing.freight_fee" :min="0" :step="0.01" style="width:100%" /></el-form-item>
        <el-form-item label="装卸费"><el-input-number v-model="pricing.loading_fee" :min="0" :step="0.01" style="width:100%" /></el-form-item>
        <el-form-item label="过磅费"><el-input-number v-model="pricing.weigh_fee" :min="0" :step="0.01" style="width:100%" /></el-form-item>
        <el-form-item label="资金账户" required>
          <el-select v-model="payForm.fund_account_id" style="width:100%" placeholder="付款账户">
            <el-option
              v-for="f in fundAccounts"
              :key="String(f.id)"
              :label="`${f.name}（余额 ${f.balance}）`"
              :value="Number(f.id)"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="转账单号" required><el-input v-model="payForm.transfer_no" /></el-form-item>
        <el-form-item label="支付凭证" required>
          <el-upload :show-file-list="false" :http-request="(opt: any) => uploadPayEvidence(opt.file)" accept="image/*">
            <el-button type="primary" plain>上传回单</el-button>
          </el-upload>
          <div v-if="payForm.pay_evidence_url" style="margin-top:8px">
            <el-image :src="mediaUrl(payForm.pay_evidence_url)" style="width:160px;height:100px" fit="contain" />
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="payDlg = false">取消</el-button>
        <el-button type="primary" @click="doPay">确认已付</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="correctDlg" title="纠错（审计必填原因）" width="480px">
      <el-form label-width="100px">
        <el-form-item label="原因" required><el-input v-model="correctForm.reason" type="textarea" /></el-form-item>
        <el-form-item label="单价" required><el-input v-model="correctForm.unit_price" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="correctDlg = false">取消</el-button>
        <el-button type="warning" @click="doCorrect">提交纠错</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="previewVisible" title="支付凭证" width="640px" append-to-body>
      <img v-if="previewUrl" :src="previewUrl" alt="preview" style="max-width:100%;display:block;margin:0 auto" />
    </el-dialog>
  </div>
</template>

<style scoped>
.mb { margin-bottom: 12px; }
.board {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 10px;
  margin-bottom: 12px;
}
.stat {
  background: #fff;
  border: 1px solid #d5dde3;
  border-radius: 8px;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.stat[data-tone='warning'] { border-color: #f5c26b; background: #fffaf0; }
.stat[data-tone='success'] { border-color: #95d475; background: #f0f9eb; }
.stat[data-tone='info'] { border-color: #a0cfff; background: #ecf5ff; }
.stat.wide { grid-column: 1 / -1; }
.stat-label { color: #5c6b75; font-size: 12px; }
.stat-value { font-size: 18px; }
.stat-sub { color: #303133; font-size: 13px; }
.sum-list { display: flex; flex-wrap: wrap; gap: 8px 14px; }
.sum-item { font-size: 12px; color: #303133; }
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-bottom: 12px; }
.toolbar .muted { margin-left: auto; color: #5c6b75; font-size: 13px; }
.pager { display: flex; justify-content: flex-end; margin-top: 12px; }
.sub { font-weight: 600; margin: 16px 0 8px; }
.actions { display: flex; gap: 8px; margin-top: 8px; }
.thumb {
  width: 120px; height: 80px; object-fit: cover; border-radius: 6px;
  border: 1px solid #d5dde3; cursor: pointer; background: #f5f7fa;
}
.pay-breakdown {
  background: #f6f8fb; border-radius: 8px; padding: 10px 12px;
  display: flex; flex-direction: column; gap: 6px; font-size: 13px;
}
.pay-breakdown > div { display: flex; justify-content: space-between; gap: 12px; }
.pay-breakdown .total { border-top: 1px dashed #d5dde3; padding-top: 6px; margin-top: 2px; }
.muted { color: #5c6b75; font-size: 12px; }
</style>
