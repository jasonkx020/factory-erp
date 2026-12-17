<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { productionApi, CONSIGNMENT_PROGRESS_OPTIONS } from '@erp/shared'
import {
  ProcessSelect,
  ProductSelect,
  SupplierSelect,
  CustomerSelect,
  EnumSelect,
} from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './productionSectionStyles.css'

const props = defineProps<{ section: string }>()

const outsourceCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'supplier_id', label: '供应商' },
  { prop: 'qty', label: '数量' },
  { prop: 'received_qty', label: '收回' },
  { prop: 'status', label: '状态' },
]
const consignmentCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'customer_id', label: '客户' },
  { prop: 'qty', label: '数量' },
  { prop: 'progress', label: '进度' },
  { prop: 'status', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const processes = ref<Row[]>([])

const outForm = reactive({ supplier_id: 1, process_id: 1, product_id: 3, qty: 100 })
const consForm = reactive({ customer_id: 1, product_id: 3, qty: 100, progress: '待投产' })

async function loadMeta() {
  const proc = await productionApi.processes()
  processes.value = ((proc.data as { list?: Row[] })?.list) || []
  if (processes.value[0]) outForm.process_id = Number(processes.value[0].id)
}

async function refresh() {
  loading.value = true
  try {
    const res =
      props.section === 'outsources'
        ? await productionApi.outsources()
        : await productionApi.consignments()
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createOut() {
  const res = await productionApi.createOutsource({ ...outForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('委外单已建')
  await refresh()
}

async function receiveOut(id: number) {
  const res = await productionApi.receiveOutsource(id, { qty: outForm.qty })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已收回')
  await refresh()
}

async function createCons() {
  const res = await productionApi.createConsignment({ ...consForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('受托单已建')
  await refresh()
}

async function updateConsProgress(id: number) {
  const res = await productionApi.consignmentProgress(id, { progress: consForm.progress, status: 'in_progress' })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('进度已更新')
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
    <template v-if="section === 'outsources'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="供应商"><SupplierSelect v-model="outForm.supplier_id" /></el-form-item>
              <el-form-item label="工序"><ProcessSelect v-model="outForm.process_id" /></el-form-item>
              <el-form-item label="产品"><ProductSelect v-model="outForm.product_id" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="outForm.qty" :min="0.01" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createOut">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="outsourceCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="supplier_id" label="供应商" width="90" />
            <el-table-column prop="qty" label="数量" width="90" />
            <el-table-column prop="received_qty" label="收回" width="90" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status!=='received'" link type="primary" @click="receiveOut(Number(row.id))">收回</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status!=='received'" link type="primary" @click="receiveOut(Number(row.id))">收回</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'consignments'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="客户"><CustomerSelect v-model="consForm.customer_id" /></el-form-item>
              <el-form-item label="产品"><ProductSelect v-model="consForm.product_id" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="consForm.qty" :min="0.01" /></el-form-item>
              <el-form-item label="进度"><EnumSelect v-model="consForm.progress" :options="CONSIGNMENT_PROGRESS_OPTIONS" style="width:140px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createCons">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="consignmentCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="customer_id" label="客户" width="80" />
            <el-table-column prop="qty" label="数量" width="90" />
            <el-table-column prop="progress" label="进度" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button link type="primary" @click="updateConsProgress(Number(row.id))">更新进度</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button link type="primary" @click="updateConsProgress(Number(row.id))">更新进度</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>