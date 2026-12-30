<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { inventoryApi, productApi } from '@erp/shared'
import { WarehouseSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout, JsonFallback } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './inventorySectionStyles.css'

const props = defineProps<{ section: string }>()

const balanceCols: MobileCardColumn[] = [
  { prop: 'product_name', label: '名称', primary: true },
  { prop: 'warehouse_name', label: '仓库' },
  { prop: 'product_code', label: '料号' },
  { prop: 'batch_no', label: '批次' },
  { prop: 'qty', label: '结存' },
]
const availabilityCols: MobileCardColumn[] = [
  { prop: 'product_id', label: '物料', primary: true },
  { prop: 'warehouse_name', label: '仓' },
  { prop: 'stock_class', label: '类别' },
  { prop: 'on_hand', label: '在手' },
  { prop: 'reserved', label: '占用' },
  { prop: 'available', label: '可用' },
  { prop: 'sellable', label: '可售' },
]
const txnCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'doc_type', label: '类型' },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'status', label: '状态' },
  { prop: 'remark', label: '备注' },
]
const transitCols: MobileCardColumn[] = [
  { prop: 'id', label: 'ID', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'warehouse_id', label: '目标仓' },
  { prop: 'qty', label: '在途量' },
  { prop: 'transit_type', label: '类型' },
  { prop: 'source_doc_type', label: '来源' },
  { prop: 'status', label: '状态' },
]
const reservationCols: MobileCardColumn[] = [
  { prop: 'id', label: 'ID', primary: true },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'product_id', label: '物料' },
  { prop: 'qty', label: '占用' },
  { prop: 'source_doc_type', label: '来源类型' },
  { prop: 'source_doc_id', label: '来源ID' },
  { prop: 'status', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const detail = ref<Row | null>(null)
const products = ref<Row[]>([])

const txnForm = reactive({
  warehouse_id: 1,
  product_id: 1,
  qty: 100,
  direction: 'in',
  doc_type: 'adjust',
  remark: '',
})

async function loadMeta() {
  const p = await productApi.list()
  products.value = ((p.data as { list?: Row[] })?.list) || []
  if (products.value[0]) {
    txnForm.product_id = Number(products.value[0].id)
  }
}

async function refresh() {
  loading.value = true
  detail.value = null
  try {
    let res
    switch (props.section) {
      case 'balances':
        res = await inventoryApi.balances()
        break
      case 'availability':
        res = await inventoryApi.availability()
        break
      case 'stock-txns':
        res = await inventoryApi.listTxns()
        break
      case 'in-transits':
        res = await inventoryApi.inTransits()
        break
      case 'reservations':
        res = await inventoryApi.reservations()
        break
      default:
        res = await inventoryApi.balances()
    }
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createTxn() {
  const res = await inventoryApi.createTxn({
    warehouse_id: txnForm.warehouse_id,
    doc_type: txnForm.doc_type,
    remark: txnForm.remark,
    lines: [{ product_id: txnForm.product_id, qty: txnForm.qty, direction: txnForm.direction }],
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已建单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postTxn(id: number) {
  const res = await inventoryApi.postTxn(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已过账')
  await refresh()
}

async function cancelTxn(id: number) {
  const res = await inventoryApi.cancelTxn(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  const st = String((res.data as Row)?.status || '')
  ElMessage.success(st === 'reversed' ? '已冲销并回滚结存' : '已作废')
  await refresh()
}

async function openTxn(id: number) {
  const res = await inventoryApi.getTxn(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  detail.value = (res.data as Row) || null
}

async function releaseRsv(id: number) {
  const res = await inventoryApi.releaseReservation(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已释放占用')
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
    <template v-if="section === 'balances'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint">按仓库、料号、批次查看当前结存。</span>
            <template #actions>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="balanceCols">
          <el-table :data="list" size="small">
            <el-table-column prop="warehouse_name" label="仓库" width="120" />
            <el-table-column prop="product_code" label="料号" width="110" />
            <el-table-column prop="product_name" label="名称" min-width="160" />
            <el-table-column prop="batch_no" label="批次" width="100" />
            <el-table-column prop="qty" label="结存" width="100" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'availability'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint">可用 = 在手 − 占用；可售仅成品仓，发货只扣可售。</span>
            <template #actions>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="availabilityCols">
          <el-table :data="list" size="small">
            <el-table-column prop="warehouse_name" label="仓" min-width="100" />
            <el-table-column prop="stock_class" label="类别" width="90" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="on_hand" label="在手" width="100" />
            <el-table-column prop="reserved" label="占用" width="100" />
            <el-table-column prop="available" label="可用" width="100" />
            <el-table-column prop="sellable" label="可售" width="100" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'stock-txns'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="类型">
                <el-select v-model="txnForm.doc_type" style="width:140px">
                  <el-option label="调整" value="adjust" />
                  <el-option label="采购入库" value="purchase_in" />
                  <el-option label="销售出库" value="sales_out" />
                  <el-option label="生产入库" value="produce_in" />
                  <el-option label="领料出库" value="requisition_out" />
                </el-select>
              </el-form-item>
              <el-form-item label="仓库"><WarehouseSelect v-model="txnForm.warehouse_id" /></el-form-item>
              <el-form-item label="物料">
                <el-select v-model="txnForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="txnForm.qty" :min="0.01" /></el-form-item>
              <el-form-item label="方向">
                <el-select v-model="txnForm.direction" style="width:90px">
                  <el-option label="入" value="in" />
                  <el-option label="出" value="out" />
                </el-select>
              </el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createTxn">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="txnCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="160" />
            <el-table-column prop="doc_type" label="类型" width="120" />
            <el-table-column prop="warehouse_id" label="仓" width="70" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="remark" label="备注" min-width="140" />
            <el-table-column label="操作" width="220" fixed="right">
              <template #default="{ row }">
                <el-button link @click="openTxn(Number(row.id))">明细</el-button>
                <el-button v-if="row.status==='draft'" link type="primary" @click="postTxn(Number(row.id))">过账</el-button>
                <el-button v-if="row.status==='draft' || row.status==='posted'" link type="danger" @click="cancelTxn(Number(row.id))">{{ row.status==='posted' ? '冲销' : '作废' }}</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button link @click="openTxn(Number(row.id))">明细</el-button>
            <el-button v-if="row.status==='draft'" link type="primary" @click="postTxn(Number(row.id))">过账</el-button>
            <el-button v-if="row.status==='draft' || row.status==='posted'" link type="danger" @click="cancelTxn(Number(row.id))">{{ row.status==='posted' ? '冲销' : '作废' }}</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
      <JsonFallback v-if="detail" title="出入库单明细" :data="detail" class="mb" />
    </template>

    <template v-else-if="section === 'in-transits'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint">尚未入目标仓的在途数量（采购、调拨等）。</span>
            <template #actions>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="transitCols">
          <el-table :data="list" size="small">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="warehouse_id" label="目标仓" width="90" />
            <el-table-column prop="qty" label="在途量" width="100" />
            <el-table-column prop="transit_type" label="类型" width="100" />
            <el-table-column prop="source_doc_type" label="来源" width="120" />
            <el-table-column prop="status" label="状态" width="90" />
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'reservations'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint">销售/生产等单据占用的库存，可手动释放异常占用。</span>
            <template #actions>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="reservationCols">
          <el-table :data="list" size="small">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="warehouse_id" label="仓" width="80" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="qty" label="占用" width="100" />
            <el-table-column prop="source_doc_type" label="来源类型" width="120" />
            <el-table-column prop="source_doc_id" label="来源ID" width="90" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status==='active'" link type="warning" @click="releaseRsv(Number(row.id))">释放</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button v-if="row.status==='active'" link type="warning" @click="releaseRsv(Number(row.id))">释放</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>