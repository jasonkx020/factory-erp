<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { inventoryApi, productApi } from '@erp/shared'
import { WarehouseSelect, WorkshopSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout, JsonFallback } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './inventorySectionStyles.css'

const props = defineProps<{ section: string }>()

const stocktakeCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'stocktake_type', label: '类型' },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'status', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const detail = ref<Row | null>(null)
const products = ref<Row[]>([])

const stocktakeForm = reactive({
  warehouse_id: 1,
  workshop_dept_id: 0,
  product_id: 1,
  count_qty: 0,
  remark: '',
})

const isWorkshop = () => props.section === 'workshop-stocktakes'
const canCreate = () => props.section === 'stocktakes' || props.section === 'workshop-stocktakes'

async function loadMeta() {
  const p = await productApi.list()
  products.value = ((p.data as { list?: Row[] })?.list) || []
  if (products.value[0]) {
    stocktakeForm.product_id = Number(products.value[0].id)
  }
}

async function refresh() {
  loading.value = true
  detail.value = null
  try {
    let res
    if (props.section === 'stocktake-records') {
      res = await inventoryApi.stocktakeRecords()
    } else if (props.section === 'workshop-stocktakes') {
      res = await inventoryApi.stocktakes(true)
    } else {
      res = await inventoryApi.stocktakes(false)
    }
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createStocktake() {
  const res = await inventoryApi.createStocktake(
    {
      warehouse_id: stocktakeForm.warehouse_id,
      workshop_dept_id: stocktakeForm.workshop_dept_id,
      product_id: stocktakeForm.product_id,
      count_qty: stocktakeForm.count_qty,
      remark: stocktakeForm.remark,
    },
    isWorkshop(),
  )
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`盘点单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function submitStocktake(id: number) {
  const res = await inventoryApi.submitStocktake(id, isWorkshop())
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已提交')
  await refresh()
}

async function postStocktake(id: number) {
  const res = await inventoryApi.postStocktake(id, isWorkshop())
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('盘点过账完成')
  await refresh()
}

async function openStocktake(id: number) {
  const workshop = props.section === 'workshop-stocktakes'
  const res = await inventoryApi.getStocktake(id, workshop)
  if (res.code !== 1) return ElMessage.error(res.msg)
  detail.value = (res.data as Row) || null
}

watch(() => props.section, () => refresh())
onMounted(async () => {
  await loadMeta()
  await refresh()
})
</script>

<template>
  <div class="inventory-section" v-loading="loading">
    <ListPageLayout>
      <template v-if="canCreate()" #filter>
        <FilterBar>
          <el-form inline size="small">
            <el-form-item label="仓库"><WarehouseSelect v-model="stocktakeForm.warehouse_id" /></el-form-item>
            <el-form-item v-if="section==='workshop-stocktakes'" label="车间">
              <WorkshopSelect v-model="stocktakeForm.workshop_dept_id" />
            </el-form-item>
            <el-form-item label="物料">
              <el-select v-model="stocktakeForm.product_id" style="width:160px" filterable>
                <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
              </el-select>
            </el-form-item>
            <el-form-item label="实盘"><el-input-number v-model="stocktakeForm.count_qty" :min="0" /></el-form-item>
          </el-form>
          <template #actions>
            <el-button type="primary" size="small" @click="createStocktake">新建</el-button>
            <el-button size="small" @click="refresh">刷新</el-button>
          </template>
        </FilterBar>
      </template>
      <template v-else #filter>
        <FilterBar>
          <span class="hint">已完结盘点单历史记录（只读）。</span>
          <template #actions>
            <el-button size="small" @click="refresh">刷新</el-button>
          </template>
        </FilterBar>
      </template>
      <TableOrCards :data="list" :loading="loading" :columns="stocktakeCols">
        <el-table :data="list" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column prop="stocktake_type" label="类型" width="100" />
          <el-table-column prop="warehouse_id" label="仓" width="70" />
          <el-table-column prop="biz_date" label="日期" width="110" />
          <el-table-column prop="status" label="状态" width="90" />
          <el-table-column label="操作" :width="section === 'stocktake-records' ? 100 : 260" fixed="right">
            <template #default="{ row }">
              <el-button link @click="openStocktake(Number(row.id))">明细</el-button>
              <template v-if="section !== 'stocktake-records'">
                <el-button v-if="row.status==='draft'" link type="primary" @click="submitStocktake(Number(row.id))">提交</el-button>
                <el-button v-if="row.status==='draft' || row.status==='submitted'" link type="success" @click="postStocktake(Number(row.id))">过账</el-button>
              </template>
            </template>
          </el-table-column>
        </el-table>
        <template #extra="{ row }">
          <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
        </template>
        <template #actions="{ row }">
          <el-button link @click="openStocktake(Number(row.id))">明细</el-button>
          <template v-if="section !== 'stocktake-records'">
            <el-button v-if="row.status==='draft'" link type="primary" @click="submitStocktake(Number(row.id))">提交</el-button>
            <el-button v-if="row.status==='draft' || row.status==='submitted'" link type="success" @click="postStocktake(Number(row.id))">过账</el-button>
          </template>
        </template>
      </TableOrCards>
    </ListPageLayout>
    <JsonFallback v-if="detail" title="盘点单明细" :data="detail" class="mb" />
  </div>
</template>