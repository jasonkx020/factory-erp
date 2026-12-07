<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@erp/shared'
import { ElMessage } from 'element-plus'

type Row = Record<string, unknown>
const status = ref('')
const list = ref<Row[]>([])
const counts = ref<Row>({})
const summary = ref<Row | null>(null)

async function load() {
  const q = status.value ? `?status=${encodeURIComponent(status.value)}` : ''
  const res = await api.get<{ list: Row[]; counts: Row }>(`/integration/outbox${q}`)
  if (res.code !== 1) {
    ElMessage.error(res.msg || '加载失败')
    return
  }
  list.value = res.data?.list || []
  counts.value = res.data?.counts || {}
}

async function reconcile() {
  const res = await api.post<Row>('/integration/reconcile', {})
  if (res.code !== 1) {
    ElMessage.error(res.msg || '对账失败')
    return
  }
  summary.value = (res.data as Row) || null
  ElMessage.success('对账已完成')
  await load()
}

function canReplay(row: Row) {
  return row.status === 'dead' || row.last_error === 'mismatch'
}

async function replay(row: Row) {
  const res = await api.post<Row>(`/integration/outbox/${row.id}/replay`, {})
  if (res.code !== 1) {
    ElMessage.error(res.msg || '重放失败')
    return
  }
  const st = String(res.data?.status || '')
  if (st === 'sent') {
    ElMessage.success(`已入账，ERP 单号 ${res.data?.remote_id ?? ''}`)
  } else {
    ElMessage.warning(String(res.data?.last_error || '仍未入账，可稍后刷新'))
  }
  await load()
}

onMounted(load)
</script>

<template>
  <div>
    <h2>集成同步</h2>
    <p class="desc">MES 待投递、死信和与 ERP 入账差异。死信可重放，幂等键不变。</p>
    <p class="desc">待投递 {{ counts.pending || 0 }}，投递中 {{ counts.sending || 0 }}，差异 {{ counts.mismatch || 0 }}，死信 {{ counts.dead || 0 }}</p>
    <div class="bar">
      <el-select v-model="status" clearable placeholder="全部状态" style="width: 160px" @change="load">
        <el-option label="待投递" value="pending" />
        <el-option label="投递中" value="sending" />
        <el-option label="对账差异" value="mismatch" />
        <el-option label="已入账" value="sent" />
        <el-option label="死信" value="dead" />
      </el-select>
      <el-button @click="load">刷新</el-button>
      <el-button type="primary" @click="reconcile">立即对账</el-button>
      <span v-if="summary">检查 {{ summary.checked }}，差异 {{ summary.missing }}，超时待投递 {{ summary.pending_old }}，死信 {{ summary.dead }}</span>
    </div>
    <el-table :data="list" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="kind" label="类型" width="140" />
      <el-table-column prop="idempotency_key" label="幂等键" min-width="220" />
      <el-table-column prop="status" label="状态" width="100" />
      <el-table-column prop="attempts" label="次数" width="80" />
      <el-table-column prop="last_error" label="错误" min-width="180" />
      <el-table-column prop="remote_id" label="ERP单号" width="100" />
      <el-table-column prop="updated_at" label="更新时间" width="180" />
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button v-if="canReplay(row)" link type="primary" @click="replay(row)">重放</el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<style scoped>
.desc { color: #666; }
.bar { display: flex; gap: 8px; align-items: center; margin: 12px 0; }
</style>
