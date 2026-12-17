<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { purchaseApi, productApi } from '@erp/shared'
import {
  ProductSelect,
  SupplierSelect,
  WarehouseSelect,
  PurchaseInboundSelect,
} from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { PageShell, FilterBar, ListPageLayout, EntityDetailDrawer, JsonFallback } from '../../../components/layout'

type Row = Record<string, unknown>

const props = defineProps<{
  section: string
}>()

const DOCS_HINT =
  '原料收购：现场建单在 App；Admin「过磅收货」为运营队列（监控/退回再推/跳转结算）；「原料供应商查补」+「农户结算工作台」。工业品采购（申请→计划→入库过账→质检/退货）。仓管入库见「库存管理/仓管待入库」。'

const SECTION_META: Record<string, string> = {
  requests: '采购申请',
  plans: '采购计划单',
  inbounds: '采购入库',
  qcs: '来料质检',
  returns: '采购退货',
  analytics: '采购分析',
  prices: '历史价格查看',
}

const requestCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'title', label: '标题' },
  { prop: 'qty', label: '数量' },
  { prop: 'need_date', label: '需用日' },
  { prop: 'status', label: '状态' },
]
const planCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'plan_date', label: '计划日' },
  { prop: 'status', label: '状态' },
  { prop: 'remark', label: '备注' },
]
const inboundCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'supplier_id', label: '供应商' },
  { prop: 'warehouse_id', label: '仓库' },
  { prop: 'biz_date', label: '业务日' },
  { prop: 'status', label: '状态' },
]
const qcCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'qty_check', label: '抽检' },
  { prop: 'qty_pass', label: '合格' },
  { prop: 'qty_fail', label: '不合格' },
  { prop: 'result', label: '结果' },
  { prop: 'status', label: '状态' },
]
const returnCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'supplier_id', label: '供应商' },
  { prop: 'reason', label: '原因' },
  { prop: 'status', label: '状态' },
]
const priceCols: MobileCardColumn[] = [
  { prop: 'supplier_id', label: '供应商', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'price', label: '价格' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'source_doc_id', label: '来源入库单' },
]
const analyticsCols: MobileCardColumn[] = [
  { prop: 'supplier_name', label: '供应商', primary: true },
  { prop: '_kind', label: '类型' },
  { prop: 'supplier_code', label: '编码' },
  { prop: 'product_id', label: '物料' },
  { prop: 'purchase_qty', label: '采购量' },
  { prop: 'purchase_amount', label: '采购额' },
  { prop: 'avg_price', label: '均价' },
  { prop: 'pass_rate', label: '合格率' },
  { prop: 'return_rate', label: '退货率' },
]

const title = computed(() => SECTION_META[props.section] || '采购单据')

const loading = ref(false)
const list = ref<Row[]>([])
const detail = ref<Row | null>(null)
const detailOpen = ref(false)
const suppliers = ref<Row[]>([])
const products = ref<Row[]>([])

const reqForm = reactive({
  title: '原料采购申请',
  product_id: 1,
  qty: 1000,
  supplier_id: 1,
  need_date: new Date().toISOString().slice(0, 10),
  remark: '',
})
const planForm = reactive({
  product_id: 1,
  qty: 1000,
  supplier_id: 1,
  plan_date: new Date().toISOString().slice(0, 10),
  remark: '',
})
const inboundForm = reactive({
  supplier_id: 1,
  warehouse_id: 1,
  product_id: 1,
  qty: 1000,
  price: 1.85,
  batch_no: '',
  plan_id: 0 as number,
  remark: '',
})
const qcForm = reactive({
  supplier_id: 1,
  inbound_id: 0 as number,
  product_id: 1,
  qty_check: 1000,
  remark: '',
})
const returnForm = reactive({
  supplier_id: 1,
  inbound_id: 0 as number,
  warehouse_id: 1,
  product_id: 1,
  qty: 100,
  reason: '质量不合格',
})

async function loadMeta() {
  const [s, p] = await Promise.all([purchaseApi.suppliers('page_size=100'), productApi.list()])
  suppliers.value = ((s.data as { list?: Row[] })?.list) || []
  products.value = ((p.data as { list?: Row[] })?.list) || []
  if (suppliers.value[0]) {
    const id = Number(suppliers.value[0].id)
    reqForm.supplier_id = id
    planForm.supplier_id = id
    inboundForm.supplier_id = id
    qcForm.supplier_id = id
    returnForm.supplier_id = id
  }
  if (products.value[0]) {
    const pid = Number(products.value[0].id)
    reqForm.product_id = pid
    planForm.product_id = pid
    inboundForm.product_id = pid
    qcForm.product_id = pid
    returnForm.product_id = pid
  }
}

async function refresh() {
  loading.value = true
  detail.value = null
  detailOpen.value = false
  try {
    let res
    switch (props.section) {
      case 'requests':
        res = await purchaseApi.requests()
        break
      case 'plans':
        res = await purchaseApi.plans()
        break
      case 'inbounds':
        res = await purchaseApi.inbounds()
        break
      case 'qcs':
        res = await purchaseApi.qcs()
        break
      case 'returns':
        res = await purchaseApi.returns()
        break
      case 'prices':
        res = await purchaseApi.priceHistories()
        break
      case 'analytics': {
        const [vp, sp] = await Promise.all([
          purchaseApi.volumePrice(),
          purchaseApi.supplierPerformance(),
        ])
        const volume = ((vp.data as { list?: Row[] })?.list) || []
        const perf = ((sp.data as { list?: Row[] })?.list) || []
        list.value = [
          ...volume.map((r) => ({ ...r, _kind: '量价' })),
          ...perf.map((r) => ({ ...r, _kind: '绩效' })),
        ]
        return
      }
      default:
        res = await purchaseApi.requests()
    }
    if (res && res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res?.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createRequest() {
  const res = await purchaseApi.createRequest({ ...reqForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`申请 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function submitReq(id: number) {
  const res = await purchaseApi.submitRequest(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已提交')
  await refresh()
}

async function approveReq(id: number) {
  const res = await purchaseApi.approveRequest(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已批准')
  await refresh()
}

async function toPlan(id: number) {
  const res = await purchaseApi.requestToPlan(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已生成计划 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function createPlan() {
  const res = await purchaseApi.createPlan({ ...planForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`计划 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function submitPlan(id: number) {
  const res = await purchaseApi.submitPlan(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已提交')
  await refresh()
}

async function approvePlan(id: number) {
  const res = await purchaseApi.approvePlan(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已批准')
  await refresh()
}

async function toInbound(id: number) {
  const res = await purchaseApi.planToInbound(id, {
    supplier_id: planForm.supplier_id,
    warehouse_id: inboundForm.warehouse_id,
    price: inboundForm.price,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已生成入库单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function createInbound() {
  const body: Record<string, unknown> = {
    supplier_id: inboundForm.supplier_id,
    warehouse_id: inboundForm.warehouse_id,
    product_id: inboundForm.product_id,
    qty: inboundForm.qty,
    price: inboundForm.price,
    batch_no: inboundForm.batch_no,
    remark: inboundForm.remark,
  }
  if (inboundForm.plan_id) body.plan_id = inboundForm.plan_id
  const res = await purchaseApi.createInbound(body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`入库单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postInbound(id: number) {
  const res = await purchaseApi.postInbound(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已过账入库')
  await refresh()
}

async function createQc() {
  const body: Record<string, unknown> = { ...qcForm }
  if (!qcForm.inbound_id) delete body.inbound_id
  const res = await purchaseApi.createQc(body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`质检单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function passQc(id: number) {
  const res = await purchaseApi.passQc(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检通过')
  await refresh()
}

async function failQc(id: number) {
  const res = await purchaseApi.failQc(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检不合格')
  await refresh()
}

async function createReturn() {
  const body: Record<string, unknown> = { ...returnForm }
  if (!returnForm.inbound_id) delete body.inbound_id
  const res = await purchaseApi.createReturn(body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`退货单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postReturn(id: number) {
  const res = await purchaseApi.postReturn(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('退货已过账扣库存')
  await refresh()
}

async function openDetail(kind: string, id: number) {
  let res
  if (kind === 'request') res = await purchaseApi.getRequest(id)
  else if (kind === 'plan') res = await purchaseApi.getPlan(id)
  else if (kind === 'inbound') res = await purchaseApi.getInbound(id)
  else if (kind === 'return') res = await purchaseApi.getReturn(id)
  else return
  if (res.code !== 1) return ElMessage.error(res.msg)
  detail.value = (res.data as Row) || null
  detailOpen.value = true
}

watch(() => props.section, async () => {
  await refresh()
})

onMounted(async () => {
  await loadMeta()
  await refresh()
})
</script>

<template>
  <div v-loading="loading">
    <PageShell :title="title" :hint="DOCS_HINT">
      <template #actions>
        <el-button @click="refresh">刷新</el-button>
      </template>
    </PageShell>

    <template v-if="section === 'requests'">
      <ListPageLayout>
        <template #filter>
          <FilterBar dense>
            <el-form inline size="small" @submit.prevent="createRequest">
              <el-form-item label="标题"><el-input v-model="reqForm.title" /></el-form-item>
              <el-form-item label="物料"><ProductSelect v-model="reqForm.product_id" :clearable="false" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="reqForm.qty" :min="1" /></el-form-item>
              <el-form-item label="建议供应商"><SupplierSelect v-model="reqForm.supplier_id" :clearable="false" /></el-form-item>
              <el-form-item label="需用日"><el-date-picker v-model="reqForm.need_date" type="date" value-format="YYYY-MM-DD" style="width:150px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" @click="createRequest">新建申请</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="requestCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="title" label="标题" min-width="140" />
            <el-table-column prop="qty" label="数量" width="90" />
            <el-table-column prop="need_date" label="需用日" width="110" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column label="操作" width="320" fixed="right">
              <template #default="{ row }">
                <el-button link @click="openDetail('request', Number(row.id))">明细</el-button>
                <el-button v-if="row.status==='draft' || row.status==='rejected'" link type="primary" @click="submitReq(Number(row.id))">提交</el-button>
                <el-button v-if="row.status==='submitted'" link type="success" @click="approveReq(Number(row.id))">批准</el-button>
                <el-button v-if="row.status==='approved' || row.status==='submitted'" link type="warning" @click="toPlan(Number(row.id))">转计划</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link @click="openDetail('request', Number(row.id))">明细</el-button>
            <el-button v-if="row.status==='draft' || row.status==='rejected'" link type="primary" @click="submitReq(Number(row.id))">提交</el-button>
            <el-button v-if="row.status==='submitted'" link type="success" @click="approveReq(Number(row.id))">批准</el-button>
            <el-button v-if="row.status==='approved' || row.status==='submitted'" link type="warning" @click="toPlan(Number(row.id))">转计划</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'plans'">
      <ListPageLayout>
        <template #filter>
          <FilterBar dense>
            <el-form inline size="small" @submit.prevent="createPlan">
              <el-form-item label="物料"><ProductSelect v-model="planForm.product_id" :clearable="false" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="planForm.qty" :min="1" /></el-form-item>
              <el-form-item label="供应商"><SupplierSelect v-model="planForm.supplier_id" :clearable="false" /></el-form-item>
              <el-form-item label="计划日"><el-date-picker v-model="planForm.plan_date" type="date" value-format="YYYY-MM-DD" style="width:150px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" @click="createPlan">新建计划</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="planCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="plan_date" label="计划日" width="110" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column prop="remark" label="备注" min-width="160" />
            <el-table-column label="操作" width="340" fixed="right">
              <template #default="{ row }">
                <el-button link @click="openDetail('plan', Number(row.id))">明细</el-button>
                <el-button v-if="row.status==='draft' || row.status==='rejected'" link type="primary" @click="submitPlan(Number(row.id))">提交</el-button>
                <el-button v-if="row.status==='submitted'" link type="success" @click="approvePlan(Number(row.id))">批准</el-button>
                <el-button v-if="row.status==='approved' || row.status==='submitted'" link type="warning" @click="toInbound(Number(row.id))">转入库</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link @click="openDetail('plan', Number(row.id))">明细</el-button>
            <el-button v-if="row.status==='draft' || row.status==='rejected'" link type="primary" @click="submitPlan(Number(row.id))">提交</el-button>
            <el-button v-if="row.status==='submitted'" link type="success" @click="approvePlan(Number(row.id))">批准</el-button>
            <el-button v-if="row.status==='approved' || row.status==='submitted'" link type="warning" @click="toInbound(Number(row.id))">转入库</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'inbounds'">
      <ListPageLayout>
        <template #filter>
          <FilterBar dense>
            <el-form inline size="small" @submit.prevent="createInbound">
              <el-form-item label="供应商"><SupplierSelect v-model="inboundForm.supplier_id" :clearable="false" /></el-form-item>
              <el-form-item label="物料"><ProductSelect v-model="inboundForm.product_id" :clearable="false" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="inboundForm.qty" :min="0.01" /></el-form-item>
              <el-form-item label="单价"><el-input-number v-model="inboundForm.price" :min="0" :step="0.01" /></el-form-item>
              <el-form-item label="仓库"><WarehouseSelect v-model="inboundForm.warehouse_id" :clearable="false" /></el-form-item>
              <el-form-item label="批次"><el-input v-model="inboundForm.batch_no" style="width:120px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" @click="createInbound">新建入库</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="inboundCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="supplier_id" label="供应商" width="90" />
            <el-table-column prop="warehouse_id" label="仓库" width="80" />
            <el-table-column prop="biz_date" label="业务日" width="110" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="200">
              <template #default="{ row }">
                <el-button link @click="openDetail('inbound', Number(row.id))">明细</el-button>
                <el-button v-if="row.status==='draft'" link type="primary" @click="postInbound(Number(row.id))">过账入库</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link @click="openDetail('inbound', Number(row.id))">明细</el-button>
            <el-button v-if="row.status==='draft'" link type="primary" @click="postInbound(Number(row.id))">过账入库</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'qcs'">
      <ListPageLayout>
        <template #filter>
          <FilterBar dense>
            <el-form inline size="small" @submit.prevent="createQc">
              <el-form-item label="供应商"><SupplierSelect v-model="qcForm.supplier_id" :clearable="false" /></el-form-item>
              <el-form-item label="物料"><ProductSelect v-model="qcForm.product_id" :clearable="false" /></el-form-item>
              <el-form-item label="抽检量"><el-input-number v-model="qcForm.qty_check" :min="0" /></el-form-item>
              <el-form-item label="入库单"><PurchaseInboundSelect v-model="qcForm.inbound_id" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" @click="createQc">新建质检</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="qcCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="qty_check" label="抽检" width="90" />
            <el-table-column prop="qty_pass" label="合格" width="90" />
            <el-table-column prop="qty_fail" label="不合格" width="90" />
            <el-table-column prop="result" label="结果" width="90" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="160">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft' || row.status==='pending'" link type="success" @click="passQc(Number(row.id))">通过</el-button>
                <el-button v-if="row.status==='draft' || row.status==='pending'" link type="danger" @click="failQc(Number(row.id))">不合格</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft' || row.status==='pending'" link type="success" @click="passQc(Number(row.id))">通过</el-button>
            <el-button v-if="row.status==='draft' || row.status==='pending'" link type="danger" @click="failQc(Number(row.id))">不合格</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'returns'">
      <ListPageLayout>
        <template #filter>
          <FilterBar dense>
            <el-form inline size="small" @submit.prevent="createReturn">
              <el-form-item label="供应商"><SupplierSelect v-model="returnForm.supplier_id" :clearable="false" /></el-form-item>
              <el-form-item label="物料"><ProductSelect v-model="returnForm.product_id" :clearable="false" /></el-form-item>
              <el-form-item label="入库单"><PurchaseInboundSelect v-model="returnForm.inbound_id" /></el-form-item>
              <el-form-item label="仓库"><WarehouseSelect v-model="returnForm.warehouse_id" :clearable="false" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="returnForm.qty" :min="0.01" /></el-form-item>
              <el-form-item label="原因"><el-input v-model="returnForm.reason" style="width:160px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" @click="createReturn">新建退货</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="returnCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="supplier_id" label="供应商" width="90" />
            <el-table-column prop="reason" label="原因" min-width="140" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="180">
              <template #default="{ row }">
                <el-button link @click="openDetail('return', Number(row.id))">明细</el-button>
                <el-button v-if="row.status==='draft'" link type="warning" @click="postReturn(Number(row.id))">过账退货</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link @click="openDetail('return', Number(row.id))">明细</el-button>
            <el-button v-if="row.status==='draft'" link type="warning" @click="postReturn(Number(row.id))">过账退货</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'prices'">
      <ListPageLayout>
        <TableOrCards :data="list" :loading="loading" :columns="priceCols">
          <el-table :data="list" size="small">
            <el-table-column prop="supplier_id" label="供应商" width="100" />
            <el-table-column prop="product_id" label="物料" width="100" />
            <el-table-column prop="price" label="价格" width="100" />
            <el-table-column prop="biz_date" label="日期" width="120" />
            <el-table-column prop="source_doc_id" label="来源入库单" width="120" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'analytics'">
      <ListPageLayout>
        <TableOrCards :data="list" :loading="loading" :columns="analyticsCols">
          <el-table :data="list" size="small">
            <el-table-column prop="_kind" label="类型" width="80" />
            <el-table-column prop="supplier_name" label="供应商" min-width="140" />
            <el-table-column prop="supplier_code" label="编码" width="120" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="purchase_qty" label="采购量" width="100" />
            <el-table-column prop="purchase_amount" label="采购额" width="100" />
            <el-table-column prop="avg_price" label="均价" width="90" />
            <el-table-column prop="pass_rate" label="合格率" width="90" />
            <el-table-column prop="return_rate" label="退货率" width="90" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <EntityDetailDrawer v-model="detailOpen" title="单据明细" :with-footer="false">
      <JsonFallback v-if="detail" :data="detail" />
    </EntityDetailDrawer>
  </div>
</template>