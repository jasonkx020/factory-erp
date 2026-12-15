<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { purchaseApi } from '@erp/shared'
import ConfirmSnapshotCompare from '../../../components/closed-loop/ConfirmSnapshotCompare.vue'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import SupplierDetailDrawer from './SupplierDetailDrawer.vue'
import {
  WEIGH_PHASE_FILTERS,
  canConfirmWeigh,
  canGotoSettlement,
  canRepushWeigh,
  settlementStatusShort,
  weighTicketStatusLabel,
  type WeighRow,
} from './weighStatus'

type Row = WeighRow

const emit = defineEmits<{ refreshed: [] }>()

const router = useRouter()
const loading = ref(false)
const list = ref<Row[]>([])
const total = ref(0)
const pageNum = ref(1)
const pageSize = ref(20)
const filter = reactive({
  process_phase: '',
  q: '',
  biz_date_from: '',
  biz_date_to: '',
})

const cols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'farmer_name', label: '农户' },
  { prop: 'variety', label: '品种' },
  { prop: 'net_weight', label: '净重' },
  { prop: 'status_label', label: '阶段' },
  { prop: 'settle_amount', label: '结算金额' },
]

const confirmDlg = ref(false)
const confirmTicket = ref<Row | null>(null)
const confirmModel = ref<Record<string, unknown>>({})
const labelPreview = ref<Row | null>(null)
const labelDlg = ref(false)
const supplierDrawerOpen = ref(false)
const supplierDrawerId = ref<number | null>(null)

function dateStr(v: unknown): string {
  return typeof v === 'string' ? v : ''
}

function displayFarmer(row: Row): string {
  return String(row.farmer_name || row.party_name || '-')
}

async function loadList() {
  loading.value = true
  try {
    const qs = new URLSearchParams()
    qs.set('page_num', String(pageNum.value))
    qs.set('page_size', String(pageSize.value))
    const from = dateStr(filter.biz_date_from)
    const to = dateStr(filter.biz_date_to)
    if (from) qs.set('biz_date_from', from)
    if (to) qs.set('biz_date_to', to)
    // 未选日期时放宽到近 31 天，避免运营台默认只看 3 天漏单
    if (!from && !to) {
      const end = new Date()
      const start = new Date()
      start.setDate(end.getDate() - 30)
      const fmt = (d: Date) => d.toISOString().slice(0, 10)
      qs.set('biz_date_from', fmt(start))
      qs.set('biz_date_to', fmt(end))
    }
    if (filter.process_phase) qs.set('process_phase', filter.process_phase)
    if (filter.q.trim()) qs.set('q', filter.q.trim())
    const res = await purchaseApi.weighTickets(qs.toString())
    if (res.code !== 1) return ElMessage.error(res.msg)
    const data = res.data as { list?: Row[]; total?: number }
    list.value = (data?.list || []).map((row) => ({
      ...row,
      status_label: weighTicketStatusLabel(row),
    }))
    total.value = Number(data?.total || list.value.length)
  } finally {
    loading.value = false
  }
}

function onFilterChange() {
  pageNum.value = 1
  void loadList()
}

function openConfirm(row: Row) {
  confirmTicket.value = row
  confirmModel.value = {
    gross_weight: row.gross_weight,
    deduct_rate: row.deduct_rate,
    deduct_weight: row.deduct_weight,
    net_weight: row.net_weight,
  }
  confirmDlg.value = true
}

async function doConfirm() {
  const id = Number(confirmTicket.value?.id)
  const m = confirmModel.value
  const res = await purchaseApi.confirmWeighTicket(id, {
    gross_weight: Number(m.gross_weight),
    deduct_rate: Number(m.deduct_rate),
    deduct_weight: Number(m.deduct_weight),
    net_weight: Number(m.net_weight),
    confirmed: true,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已确认出码 ${(res.data as Row)?.trace_code || ''}`)
  confirmDlg.value = false
  const label = await purchaseApi.labelWeighTicket(id)
  if (label.code === 1) {
    labelPreview.value = (label.data as Row) || null
    labelDlg.value = true
  }
  await loadList()
  emit('refreshed')
}

async function repush(row: Row) {
  openConfirm(row)
}

function gotoSettlement(row: Row) {
  const q = String(row.settlement_doc_no || row.doc_no || '').trim()
  router.push({
    path: '/purchase/hub/settlements',
    query: q ? { q } : undefined,
  })
}

function openSupplier(row: Row) {
  const id = Number(row.supplier_id || row.farmer_id || 0)
  if (!id) return ElMessage.warning('无关联供应商')
  supplierDrawerId.value = id
  supplierDrawerOpen.value = true
}

onMounted(loadList)

defineExpose({ refresh: loadList })
</script>

<template>
  <div class="weigh-ops" v-loading="loading">
    <div class="toolbar">
      <el-select
        v-model="filter.process_phase"
        clearable
        placeholder="阶段"
        style="width:150px"
        @change="onFilterChange"
      >
        <el-option v-for="opt in WEIGH_PHASE_FILTERS" :key="opt.value" :label="opt.label" :value="opt.value" />
      </el-select>
      <el-date-picker
        v-model="filter.biz_date_from"
        type="date"
        value-format="YYYY-MM-DD"
        placeholder="业务日起"
        style="width:140px"
        @change="onFilterChange"
      />
      <el-date-picker
        v-model="filter.biz_date_to"
        type="date"
        value-format="YYYY-MM-DD"
        placeholder="业务日止"
        style="width:140px"
        @change="onFilterChange"
      />
      <el-input
        v-model="filter.q"
        clearable
        placeholder="单号 / 批号 / 农户 / 手机"
        style="width:220px"
        @keyup.enter="onFilterChange"
        @clear="onFilterChange"
      />
      <el-button type="primary" @click="onFilterChange">查询</el-button>
      <el-button @click="loadList">刷新</el-button>
      <span class="muted">共 {{ total }} 单</span>
    </div>

    <TableOrCards :data="list" :loading="loading" :columns="cols">
      <el-table :data="list" size="small" border stripe>
        <el-table-column prop="doc_no" label="单号" width="140" />
        <el-table-column label="农户" min-width="100">
          <template #default="{ row }">{{ displayFarmer(row) }}</template>
        </el-table-column>
        <el-table-column prop="variety" label="品种" width="90" />
        <el-table-column prop="net_weight" label="净重" width="80" />
        <el-table-column label="结算模式" width="90">
          <template #default="{ row }">
            <el-tag v-if="String(row.settle_mode || '') === 'field_first'" size="small" type="warning" effect="plain">先结后入</el-tag>
            <span v-else class="muted">到厂后结</span>
          </template>
        </el-table-column>
        <el-table-column label="阶段" width="130">
          <template #default="{ row }">
            <el-tag
              size="small"
              :type="canRepushWeigh(row) ? 'danger' : (canGotoSettlement(row) ? 'warning' : 'info')"
            >
              {{ weighTicketStatusLabel(row) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="settle_amount" label="结算金额" width="90" />
        <el-table-column label="结算状态" width="90">
          <template #default="{ row }">{{ settlementStatusShort(row) }}</template>
        </el-table-column>
        <el-table-column prop="settlement_doc_no" label="结算单" min-width="120" />
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button v-if="canConfirmWeigh(row)" link type="primary" @click="openConfirm(row)">对照确认出码</el-button>
            <el-button v-if="canRepushWeigh(row)" link type="danger" @click="repush(row)">重新推仓管</el-button>
            <el-button v-if="canGotoSettlement(row)" link type="success" @click="gotoSettlement(row)">去结算</el-button>
            <el-button
              v-if="Number(row.supplier_id || row.farmer_id || 0) > 0"
              link
              type="primary"
              @click="openSupplier(row)"
            >供应商</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #field-status_label="{ row }">{{ weighTicketStatusLabel(row) }}</template>
      <template #actions="{ row }">
        <el-button v-if="canConfirmWeigh(row)" link type="primary" @click="openConfirm(row)">确认出码</el-button>
        <el-button v-if="canRepushWeigh(row)" link type="danger" @click="repush(row)">再推</el-button>
        <el-button v-if="canGotoSettlement(row)" link type="success" @click="gotoSettlement(row)">结算</el-button>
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

    <el-dialog v-model="confirmDlg" :title="canRepushWeigh(confirmTicket || {}) ? '重新推仓管' : '原图与数值并排确认'" width="860px">
      <ConfirmSnapshotCompare
        v-model="confirmModel"
        :image-url="String(confirmTicket?.image_url || '')"
        :draft="null"
        :fields="[
          { key: 'gross_weight', label: '毛重', highlight: true },
          { key: 'deduct_rate', label: '扣损率' },
          { key: 'deduct_weight', label: '扣损重' },
          { key: 'net_weight', label: '净重', highlight: true },
        ]"
      />
      <template #footer>
        <el-button @click="confirmDlg = false">取消</el-button>
        <el-button type="primary" @click="doConfirm">
          {{ canRepushWeigh(confirmTicket || {}) ? '确认并重新推仓管' : '确认无误并出码' }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="labelDlg" title="标签预览" width="480px" @closed="labelPreview = null">
      <pre style="white-space:pre-wrap;font-size:12px">{{ labelPreview }}</pre>
    </el-dialog>

    <SupplierDetailDrawer
      v-model="supplierDrawerOpen"
      :supplier-id="supplierDrawerId"
      default-party-kind="person"
    />
  </div>
</template>

<style scoped>
.mb { margin-bottom: 12px; }
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-bottom: 12px; }
.toolbar .muted { margin-left: auto; color: #5c6b75; font-size: 13px; }
.muted { color: #8a97a0; font-size: 12px; }
.pager { display: flex; justify-content: flex-end; margin-top: 12px; }
</style>
