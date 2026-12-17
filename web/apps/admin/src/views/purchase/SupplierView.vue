<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { purchaseApi } from '@erp/shared'
import TableOrCards from '../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../components/mobile/MobileDataCards.vue'
import { PageShell, FilterBar, ListPageLayout } from '../../components/layout'
import SupplierDetailDrawer from './components/SupplierDetailDrawer.vue'
import {
  displaySupplierMobile,
  isSupplierKycComplete,
  SUPPLIER_STATUS_LABEL,
  supplierKycLabel,
  supplierPartyKindLabel,
  supplierStatusLabel,
  type SupplierRow,
} from './components/supplierKyc'

type Row = SupplierRow

const supplierCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'code', label: '编码' },
  { prop: 'party_kind', label: '主体' },
  { prop: 'mobile', label: '手机' },
  { prop: 'kyc', label: '证件' },
  { prop: 'supplier_type', label: '类型' },
  { prop: 'status', label: '状态' },
  { prop: 'rating', label: '等级' },
  { prop: 'settle_method', label: '结算' },
]

const analyticsCols: MobileCardColumn[] = [
  { prop: 'supplier_name', label: '供应商', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'qty', label: '数量' },
  { prop: 'amount', label: '金额' },
  { prop: 'avg_price', label: '均价' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const total = ref(0)
const filter = reactive({ status: '', supplier_type: '', party_kind: '', kyc: '', q: '' })
const alerts = ref<Row[]>([])
const alertsExpanded = ref(false)
const drawerOpen = ref(false)
const drawerId = ref<number | null>(null)
const drawerTab = ref('profile')
const drawerParty = ref<'person' | 'enterprise'>('enterprise')
const analytics = ref<Row[]>([])

const statusFilterOptions = [
  { value: 'potential', label: SUPPLIER_STATUS_LABEL.potential },
  { value: 'qualified', label: SUPPLIER_STATUS_LABEL.qualified },
  { value: 'frozen', label: SUPPLIER_STATUS_LABEL.frozen },
  { value: 'blacklist', label: SUPPLIER_STATUS_LABEL.blacklist },
  { value: 'eliminated', label: SUPPLIER_STATUS_LABEL.eliminated },
]

async function loadList() {
  loading.value = true
  try {
    const qs = new URLSearchParams()
    qs.set('page_num', '1')
    qs.set('page_size', '50')
    if (filter.status) qs.set('status', filter.status)
    if (filter.supplier_type) qs.set('supplier_type', filter.supplier_type)
    if (filter.party_kind) qs.set('party_kind', filter.party_kind)
    if (filter.kyc) qs.set('kyc', filter.kyc)
    if (filter.q) qs.set('q', filter.q)
    const res = await purchaseApi.suppliers(qs.toString())
    if (res.code !== 1) return ElMessage.error(res.msg)
    const data = res.data as { list?: Row[]; total?: number }
    list.value = data?.list || []
    total.value = data?.total || list.value.length
    const al = await purchaseApi.certificateAlerts(60)
    if (al.code === 1) alerts.value = ((al.data as { list?: Row[] })?.list) || []
    const vp = await purchaseApi.volumePrice()
    if (vp.code === 1) analytics.value = ((vp.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  drawerId.value = null
  drawerTab.value = 'profile'
  drawerParty.value = 'enterprise'
  drawerOpen.value = true
}

function openEdit(row: Row, tab = 'profile') {
  drawerId.value = Number(row.id)
  drawerTab.value = tab
  drawerParty.value = String(row.party_kind || 'enterprise') === 'person' ? 'person' : 'enterprise'
  drawerOpen.value = true
}

function openAlertSupplier(row: Row) {
  openEdit({ id: row.supplier_id }, 'licenses')
}

async function doAction(row: Row, act: 'qualify' | 'freeze' | 'blacklist' | 'activate') {
  const id = Number(row.id)
  const map = {
    qualify: purchaseApi.qualify,
    freeze: purchaseApi.freeze,
    blacklist: purchaseApi.blacklist,
    activate: purchaseApi.activate,
  }
  const res = await map[act](id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('状态已更新')
  await loadList()
}

async function removeRow(row: Row) {
  await ElMessageBox.confirm('确认淘汰/删除该供应商？', '提示')
  const res = await purchaseApi.removeSupplier(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已删除')
  await loadList()
}

onMounted(loadList)
</script>

<template>
  <div class="panel" v-loading="loading">
    <PageShell title="供应商管理" hint="主数据 · 证照 · 可供物料 · 历史价 · 绩效 · KYC 查补" />

    <el-alert
      v-if="alerts.length"
      type="warning"
      show-icon
      :closable="false"
      style="margin-bottom:12px"
      :title="`证照临期/过期 ${alerts.length} 条（60天内）`"
    >
      <template #default>
        <div class="alert-actions">
          <el-button link type="primary" @click="alertsExpanded = !alertsExpanded">
            {{ alertsExpanded ? '收起明细' : '展开明细' }}
          </el-button>
        </div>
        <el-table v-if="alertsExpanded" :data="alerts" size="small" border style="margin-top:8px">
          <el-table-column prop="supplier_code" label="编码" width="120" />
          <el-table-column prop="supplier_name" label="供应商" min-width="140" />
          <el-table-column prop="license_type" label="证照类型" width="120" />
          <el-table-column prop="license_no" label="号码" min-width="120" />
          <el-table-column prop="expire_date" label="到期日" width="120" />
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button link type="primary" @click="openAlertSupplier(row)">打开详情</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
    </el-alert>

    <ListPageLayout>
      <template #filter>
        <FilterBar>
          <el-select v-model="filter.status" clearable placeholder="状态" style="width:120px" @change="loadList">
            <el-option v-for="opt in statusFilterOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
          <el-select v-model="filter.supplier_type" clearable placeholder="类型" style="width:120px" @change="loadList">
            <el-option label="原料" value="raw" />
            <el-option label="辅料" value="aux" />
            <el-option label="包材" value="pack" />
            <el-option label="物流" value="logistics" />
            <el-option label="委外" value="outsource" />
            <el-option label="服务" value="service" />
          </el-select>
          <el-select v-model="filter.party_kind" clearable placeholder="主体" style="width:100px" @change="loadList">
            <el-option label="个人" value="person" />
            <el-option label="企业" value="enterprise" />
          </el-select>
          <el-select v-model="filter.kyc" clearable placeholder="KYC" style="width:110px" @change="loadList">
            <el-option label="齐备" value="complete" />
            <el-option label="缺件" value="incomplete" />
          </el-select>
          <el-input
            v-model="filter.q"
            placeholder="编码/名称/手机/证件号"
            clearable
            style="width:220px"
            @keyup.enter="loadList"
            @clear="loadList"
          />
          <span class="muted">共 {{ total }} 家</span>
          <template #actions>
            <el-button @click="loadList">刷新</el-button>
            <el-button type="primary" @click="openCreate">新建供应商</el-button>
          </template>
        </FilterBar>
      </template>
    <TableOrCards :data="list" :loading="loading" :columns="supplierCols">
      <el-table :data="list" border stripe>
        <el-table-column prop="code" label="编码" width="120" />
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column prop="party_kind" label="主体" width="80">
          <template #default="{ row }">
            <el-tag
              size="small"
              :type="String(row.party_kind || '') === 'person' ? 'success' : 'primary'"
              effect="plain"
            >
              {{ supplierPartyKindLabel(row) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="手机" width="120">
          <template #default="{ row }">{{ displaySupplierMobile(row) }}</template>
        </el-table-column>
        <el-table-column label="证件" width="120">
          <template #default="{ row }">
            <el-tag :type="isSupplierKycComplete(row) ? 'success' : 'warning'" size="small">
              {{ supplierKycLabel(row) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="supplier_type" label="类型" width="90" />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">{{ supplierStatusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column prop="rating" label="等级" width="70" />
        <el-table-column prop="settle_method" label="结算" width="90" />
        <el-table-column label="操作" width="320" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">详情</el-button>
            <el-button v-if="row.status==='potential'" link type="success" @click="doAction(row,'qualify')">准入</el-button>
            <el-button v-if="row.status==='qualified'" link type="warning" @click="doAction(row,'freeze')">冻结</el-button>
            <el-button v-if="row.status==='frozen'" link type="success" @click="doAction(row,'activate')">解冻</el-button>
            <el-button v-if="row.status!=='blacklist'" link type="danger" @click="doAction(row,'blacklist')">拉黑</el-button>
            <el-button link type="danger" @click="removeRow(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #field-mobile="{ row }">{{ displaySupplierMobile(row) }}</template>
      <template #field-party_kind="{ row }">{{ supplierPartyKindLabel(row) }}</template>
      <template #field-kyc="{ row }">{{ supplierKycLabel(row) }}</template>
      <template #field-status="{ row }">{{ supplierStatusLabel(row.status) }}</template>
      <template #actions="{ row }">
        <el-button link type="primary" @click="openEdit(row)">详情</el-button>
        <el-button v-if="row.status==='potential'" link type="success" @click="doAction(row,'qualify')">准入</el-button>
        <el-button v-if="row.status==='qualified'" link type="warning" @click="doAction(row,'freeze')">冻结</el-button>
        <el-button v-if="row.status==='frozen'" link type="success" @click="doAction(row,'activate')">解冻</el-button>
        <el-button v-if="row.status!=='blacklist'" link type="danger" @click="doAction(row,'blacklist')">拉黑</el-button>
        <el-button link type="danger" @click="removeRow(row)">删除</el-button>
      </template>
    </TableOrCards>
    </ListPageLayout>

    <el-card shadow="never" style="margin-top:16px">
      <template #header>量价分析（已过账入库）</template>
      <TableOrCards :data="analytics" :columns="analyticsCols">
        <el-table :data="analytics" size="small" border>
          <el-table-column prop="supplier_name" label="供应商" />
          <el-table-column prop="product_id" label="物料" width="80" />
          <el-table-column prop="qty" label="数量" width="100" />
          <el-table-column prop="amount" label="金额" width="100" />
          <el-table-column prop="avg_price" label="均价" width="100" />
        </el-table>
      </TableOrCards>
    </el-card>

    <SupplierDetailDrawer
      v-model="drawerOpen"
      :supplier-id="drawerId"
      :default-party-kind="drawerParty"
      :initial-tab="drawerTab"
      @saved="loadList"
    />
  </div>
</template>

<style scoped>
.panel { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
.muted { color: var(--muted); font-size: 13px; }
.alert-actions { margin-top: 4px; }
</style>
