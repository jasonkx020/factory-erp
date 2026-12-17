<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { inventoryApi, productApi } from '@erp/shared'
import { WarehouseSelect, StockTxnSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './inventorySectionStyles.css'

const props = defineProps<{ section: string }>()

const hitCols: MobileCardColumn[] = [
  { prop: 'product_id', label: '物料', primary: true },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'qty', label: '结存' },
  { prop: 'min_qty', label: '下限' },
  { prop: 'max_qty', label: '上限' },
]
const alertRuleCols: MobileCardColumn[] = [
  { prop: 'id', label: 'ID', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'min_qty', label: '下限' },
  { prop: 'max_qty', label: '上限' },
  { prop: 'is_enabled', label: '启用' },
]
const inboundQcCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'qty_check', label: '抽检' },
  { prop: 'qty_pass', label: '合格' },
  { prop: 'qty_fail', label: '不合格' },
  { prop: 'result', label: '结果' },
  { prop: 'status', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const hits = ref<Row[]>([])
const products = ref<Row[]>([])

const alertForm = reactive({
  product_id: 0 as number,
  warehouse_id: 0 as number,
  min_qty: 100,
  max_qty: 10000,
})
const qcForm = reactive({ product_id: 1, qty_check: 100, stock_txn_id: 0 as number, remark: '' })

async function loadMeta() {
  const p = await productApi.list()
  products.value = ((p.data as { list?: Row[] })?.list) || []
  if (products.value[0]) {
    const pid = Number(products.value[0].id)
    alertForm.product_id = pid
    qcForm.product_id = pid
  }
}

async function refresh() {
  loading.value = true
  hits.value = []
  try {
    let res
    if (props.section === 'shortage') {
      res = await inventoryApi.alertShortage()
      hits.value = ((res.data as { hits?: Row[] })?.hits) || []
    } else if (props.section === 'excess') {
      res = await inventoryApi.alertExcess()
      hits.value = ((res.data as { hits?: Row[] })?.hits) || []
    } else {
      res = await inventoryApi.inboundQcs()
    }
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function saveAlert() {
  const body = {
    product_id: alertForm.product_id || undefined,
    warehouse_id: alertForm.warehouse_id || undefined,
    min_qty: alertForm.min_qty,
    max_qty: alertForm.max_qty,
  }
  const res =
    props.section === 'shortage'
      ? await inventoryApi.upsertAlertShortage(body)
      : await inventoryApi.upsertAlertExcess(body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('规则已保存')
  await refresh()
}

async function createQc() {
  const res = await inventoryApi.createInboundQc({ ...qcForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`质检单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function passQc(id: number) {
  const res = await inventoryApi.passInboundQc(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检通过')
  await refresh()
}

async function failQc(id: number) {
  const res = await inventoryApi.failInboundQc(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已判不合格')
  await refresh()
}

watch(() => props.section, () => refresh())
onMounted(async () => {
  await loadMeta()
  await refresh()
})
</script>

<template>
  <div class="inventory-section" v-loading="loading">
    <template v-if="section === 'shortage' || section === 'excess'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="物料">
                <el-select v-model="alertForm.product_id" style="width:160px" clearable filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="仓库">
                <WarehouseSelect v-model="alertForm.warehouse_id" allow-zero zero-label="全部" />
              </el-form-item>
              <el-form-item v-if="section==='shortage'" label="下限"><el-input-number v-model="alertForm.min_qty" :min="0" /></el-form-item>
              <el-form-item v-else label="上限"><el-input-number v-model="alertForm.max_qty" :min="0" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="saveAlert">保存规则</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <h4 class="sec-title">当前命中</h4>
        <TableOrCards :data="hits" :loading="loading" :columns="hitCols" class="mb">
          <el-table :data="hits" size="small">
            <el-table-column prop="warehouse_id" label="仓" width="80" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="qty" label="结存" width="100" />
            <el-table-column prop="min_qty" label="下限" width="100" />
            <el-table-column prop="max_qty" label="上限" width="100" />
          </el-table>
        </TableOrCards>
        <h4 class="sec-title">规则列表</h4>
        <TableOrCards :data="list" :loading="loading" :columns="alertRuleCols">
          <el-table :data="list" size="small">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="warehouse_id" label="仓" width="80" />
            <el-table-column prop="min_qty" label="下限" width="100" />
            <el-table-column prop="max_qty" label="上限" width="100" />
            <el-table-column prop="is_enabled" label="启用" width="80" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'inbound-qc'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="物料">
                <el-select v-model="qcForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="抽检量"><el-input-number v-model="qcForm.qty_check" :min="0" /></el-form-item>
              <el-form-item label="库存流水"><StockTxnSelect v-model="qcForm.stock_txn_id" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createQc">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="inboundQcCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="qty_check" label="抽检" width="90" />
            <el-table-column prop="qty_pass" label="合格" width="90" />
            <el-table-column prop="qty_fail" label="不合格" width="90" />
            <el-table-column prop="result" label="结果" width="80" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="160">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="success" @click="passQc(Number(row.id))">通过</el-button>
                <el-button v-if="row.status==='draft'" link type="danger" @click="failQc(Number(row.id))">不合格</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="success" @click="passQc(Number(row.id))">通过</el-button>
            <el-button v-if="row.status==='draft'" link type="danger" @click="failQc(Number(row.id))">不合格</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>