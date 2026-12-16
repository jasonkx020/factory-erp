<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { purchaseApi } from '@erp/shared'
import { ProductSelect, SupplierSelect, UserSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'

type Row = Record<string, unknown>

const statusLabel: Record<string, string> = {
  open: '待认领',
  assigned: '已分配',
  done: '已完成',
  cancelled: '撤销',
}

function statusText(st: unknown): string {
  const k = String(st || '').toLowerCase()
  return statusLabel[k] || (k ? String(st) : '-')
}

const cols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'title', label: '标题' },
  { prop: 'product_name', label: '物料' },
  { prop: 'qty', label: '目标量' },
  { prop: 'received_qty', label: '实收' },
  { prop: 'due_date', label: '截止' },
  { prop: 'assignee_name', label: '负责人' },
  { prop: 'supplier_name', label: '供应商' },
  { prop: 'status', label: '状态', format: (v) => statusText(v) },
]

const loading = ref(false)
const list = ref<Row[]>([])
const total = ref(0)
const pageNum = ref(1)
const pageSize = ref(20)

const today = () => new Date().toISOString().slice(0, 10)

const filter = reactive({
  due_date: today(),
  status: '',
  q: '',
  assignee_id: undefined as number | undefined,
})

const form = reactive({
  title: '今日采购任务',
  product_id: 1,
  qty: 1000,
  unit: 'kg',
  supplier_id: 0 as number,
  assignee_id: 0 as number,
  due_date: today(),
  remark: '',
})

async function loadList() {
  loading.value = true
  try {
    const qs = new URLSearchParams()
    qs.set('page_num', String(pageNum.value))
    qs.set('page_size', String(pageSize.value))
    if (filter.due_date) qs.set('due_date', filter.due_date)
    if (filter.status) qs.set('status', filter.status)
    if (filter.q.trim()) qs.set('q', filter.q.trim())
    if (filter.assignee_id) qs.set('assignee_id', String(filter.assignee_id))
    const res = await purchaseApi.tasks(qs.toString())
    if (res.code !== 1) return ElMessage.error(res.msg)
    const data = res.data as { list?: Row[]; total?: number }
    list.value = data?.list || []
    total.value = Number(data?.total || list.value.length)
  } finally {
    loading.value = false
  }
}

function onFilterChange() {
  pageNum.value = 1
  void loadList()
}

function setToday() {
  filter.due_date = today()
  onFilterChange()
}

function clearDue() {
  filter.due_date = ''
  onFilterChange()
}

async function createTask() {
  if (!form.product_id) return ElMessage.warning('请选择物料')
  if (!form.qty || form.qty <= 0) return ElMessage.warning('请填写目标数量')
  const body: Record<string, unknown> = {
    title: form.title,
    product_id: form.product_id,
    qty: form.qty,
    unit: form.unit || 'kg',
    due_date: form.due_date || today(),
    remark: form.remark,
  }
  if (form.supplier_id) body.supplier_id = form.supplier_id
  if (form.assignee_id) body.assignee_id = form.assignee_id
  const res = await purchaseApi.createTask(body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已下发 ${(res.data as Row)?.doc_no || ''}`)
  form.remark = ''
  await loadList()
}

async function assignTask(row: Row) {
  const id = Number(row.id)
  const body: Record<string, unknown> = {}
  if (form.assignee_id) body.assignee_id = form.assignee_id
  const res = await purchaseApi.assignTask(id, body)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已分配')
  await loadList()
}

async function completeTask(row: Row) {
  const id = Number(row.id)
  const qty = Number(row.qty || 0)
  const res = await purchaseApi.completeTask(id, { received_qty: qty })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已完成')
  await loadList()
}

async function cancelTask(row: Row) {
  const id = Number(row.id)
  try {
    await ElMessageBox.confirm(`确认撤销未认领任务 ${row.doc_no || id}？`, '撤销采购任务', {
      type: 'warning',
      confirmButtonText: '撤销',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  const res = await purchaseApi.cancelTask(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已撤销')
  await loadList()
}

onMounted(loadList)
</script>

<template>
  <div class="task-panel" v-loading="loading">
    <el-alert
      type="info"
      show-icon
      :closable="false"
      class="mb"
      title="下发任务可直接指定供应商（过磅时自动带入）；未指定时现场过磅须补填供应商。"
    />

    <el-card header="新建采购任务" class="mb" shadow="never">
      <el-form inline size="small">
        <el-form-item label="标题"><el-input v-model="form.title" style="width:160px" /></el-form-item>
        <el-form-item label="物料"><ProductSelect v-model="form.product_id" :clearable="false" /></el-form-item>
        <el-form-item label="目标量"><el-input-number v-model="form.qty" :min="0" :step="1" /></el-form-item>
        <el-form-item label="单位"><el-input v-model="form.unit" style="width:70px" /></el-form-item>
        <el-form-item label="供应商"><SupplierSelect v-model="form.supplier_id" clearable placeholder="可选，填了则绑定" /></el-form-item>
        <el-form-item label="负责人"><UserSelect v-model="form.assignee_id" clearable /></el-form-item>
        <el-form-item label="截止"><el-date-picker v-model="form.due_date" type="date" value-format="YYYY-MM-DD" style="width:140px" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" style="width:140px" /></el-form-item>
        <el-button type="primary" @click="createTask">下发</el-button>
      </el-form>
    </el-card>

    <div class="toolbar">
      <el-button type="primary" plain @click="setToday">今日</el-button>
      <el-button @click="clearDue">全部日期</el-button>
      <el-date-picker
        v-model="filter.due_date"
        type="date"
        value-format="YYYY-MM-DD"
        placeholder="截止日期"
        style="width:140px"
        @change="onFilterChange"
      />
      <el-select v-model="filter.status" clearable placeholder="状态" style="width:110px" @change="onFilterChange">
        <el-option label="待认领" value="open" />
        <el-option label="已分配" value="assigned" />
        <el-option label="已完成" value="done" />
        <el-option label="撤销" value="cancelled" />
      </el-select>
      <UserSelect
        v-model="filter.assignee_id"
        clearable
        placeholder="负责人"
        style="width:140px"
        @update:model-value="onFilterChange"
      />
      <el-input
        v-model="filter.q"
        clearable
        placeholder="单号 / 标题 / 物料"
        style="width:200px"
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
        <el-table-column prop="title" label="标题" min-width="120" />
        <el-table-column prop="product_name" label="物料" min-width="100" />
        <el-table-column label="目标量" width="110">
          <template #default="{ row }">{{ row.qty }} {{ row.unit || 'kg' }}</template>
        </el-table-column>
        <el-table-column prop="received_qty" label="实收" width="80" />
        <el-table-column prop="due_date" label="截止" width="110" />
        <el-table-column prop="assignee_name" label="负责人" width="100" />
        <el-table-column prop="supplier_name" label="供应商" min-width="100" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag
              size="small"
              :type="row.status === 'done' ? 'success' : (row.status === 'assigned' ? 'warning' : (row.status === 'cancelled' ? 'info' : 'info'))"
              :effect="row.status === 'cancelled' ? 'plain' : 'light'"
            >
              {{ statusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === 'open'" link type="primary" @click="assignTask(row)">分配</el-button>
            <el-button v-if="row.status === 'open'" link type="danger" @click="cancelTask(row)">撤销</el-button>
            <el-button v-if="row.status !== 'done' && row.status !== 'cancelled'" link type="success" @click="completeTask(row)">完成</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #field-status="{ row }">{{ statusText(row.status) }}</template>
      <template #actions="{ row }">
        <el-button v-if="row.status === 'open'" link type="primary" @click="assignTask(row)">分配</el-button>
        <el-button v-if="row.status === 'open'" link type="danger" @click="cancelTask(row)">撤销</el-button>
        <el-button v-if="row.status !== 'done' && row.status !== 'cancelled'" link type="success" @click="completeTask(row)">完成</el-button>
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
  </div>
</template>

<style scoped>
.mb { margin-bottom: 12px; }
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-bottom: 12px; }
.toolbar .muted { margin-left: auto; color: #5c6b75; font-size: 13px; }
.pager { display: flex; justify-content: flex-end; margin-top: 12px; }
</style>
