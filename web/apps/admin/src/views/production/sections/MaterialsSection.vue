<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { productionApi, productApi } from '@erp/shared'
import { ProductSelect, WarehouseSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout, JsonFallback } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './productionSectionStyles.css'

const props = defineProps<{ section: string }>()

const bomCols: MobileCardColumn[] = [
  { prop: 'code', label: '编码', primary: true },
  { prop: 'name', label: '名称' },
  { prop: 'product_id', label: '成品' },
  { prop: 'version_no', label: '版本' },
  { prop: 'status', label: '状态' },
]
const mrpCols: MobileCardColumn[] = [
  { prop: 'run_no', label: '运算号', primary: true },
  { prop: 'run_at', label: '时间' },
  { prop: 'status', label: '状态' },
]
const reqCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'status', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const detail = ref<Row | null>(null)
const products = ref<Row[]>([])

const reqForm = reactive({ product_id: 1, qty: 100, warehouse_id: 1 })
const bomForm = reactive({ product_id: 3, name: '生产BOM', component_product_id: 1, qty: 1.2, scrap_rate: 0.05 })

async function loadMeta() {
  const p = await productApi.list()
  products.value = ((p.data as { list?: Row[] })?.list) || []
  if (products.value[0]) {
    bomForm.product_id = Number(products.value[0].id)
  }
}

async function refresh() {
  loading.value = true
  detail.value = null
  try {
    let res
    if (props.section === 'boms') res = await productionApi.boms()
    else if (props.section === 'mrp') res = await productionApi.mrpRuns()
    else res = await productionApi.listRequisitions()
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createBom() {
  const res = await productionApi.createBom({ ...bomForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`BOM ${(res.data as Row)?.code}`)
  await refresh()
}

async function genBom() {
  const res = await productionApi.generateBom({ product_id: bomForm.product_id })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已自动生成BOM')
  await refresh()
}

async function runMrp() {
  const res = await productionApi.createMrpRun({})
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`MRP ${(res.data as Row)?.run_no}`)
  detail.value = (res.data as Row) || null
  await refresh()
}

async function openMrp(id: number) {
  const res = await productionApi.mrpResults(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  detail.value = (res.data as Row) || null
}

async function createReq() {
  const res = await productionApi.createRequisition({ ...reqForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('领料单已创建')
  await refresh()
}

async function postReq(id: number) {
  const res = await productionApi.postRequisition(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已过账扣料')
  await refresh()
}

watch(() => props.section, () => refresh())
onMounted(async () => {
  await loadMeta()
  await refresh()
})
</script>

<template>
  <div class="production-section" v-loading="loading">
    <template v-if="section === 'boms'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="成品">
                <el-select v-model="bomForm.product_id" style="width:160px">
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="组件"><ProductSelect v-model="bomForm.component_product_id" /></el-form-item>
              <el-form-item label="用量"><el-input-number v-model="bomForm.qty" :min="0.01" :step="0.1" /></el-form-item>
              <el-form-item label="损耗率"><el-input-number v-model="bomForm.scrap_rate" :min="0" :max="1" :step="0.01" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createBom">新建</el-button>
              <el-button size="small" @click="genBom">自动生成</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="bomCols">
          <el-table :data="list" size="small">
            <el-table-column prop="code" label="编码" width="180" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="product_id" label="成品" width="90" />
            <el-table-column prop="version_no" label="版本" width="80" />
            <el-table-column prop="status" label="状态" width="90" />
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'mrp'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint">按未完成任务需求 + BOM 展开，对比库存给出短缺建议。</span>
            <template #actions>
              <el-button type="primary" size="small" @click="runMrp">运行 MRP</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="mrpCols">
          <el-table :data="list" size="small">
            <el-table-column prop="run_no" label="运算号" width="160" />
            <el-table-column prop="run_at" label="时间" width="160" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button link type="primary" @click="openMrp(Number(row.id))">结果</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link type="primary" @click="openMrp(Number(row.id))">结果</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
      <JsonFallback v-if="detail" title="MRP 运算结果" :data="detail" class="mb" />
    </template>

    <template v-else-if="section === 'requisitions'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="物料"><ProductSelect v-model="reqForm.product_id" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="reqForm.qty" :min="0.01" /></el-form-item>
              <el-form-item label="仓库"><WarehouseSelect v-model="reqForm.warehouse_id" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createReq">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="reqCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft' || row.status==='open'" link type="primary" @click="postReq(Number(row.id))">过账</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft' || row.status==='open'" link type="primary" @click="postReq(Number(row.id))">过账</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>