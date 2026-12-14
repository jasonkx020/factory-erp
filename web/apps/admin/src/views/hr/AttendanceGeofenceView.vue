<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { hrApi, systemApi } from '@erp/shared'
import GeofenceEditorDialog from '../../components/hr/GeofenceEditorDialog.vue'

type Row = Record<string, unknown>
type DlgMode = 'view' | 'edit' | 'create'

const loading = ref(false)
const list = ref<Row[]>([])
const dlg = ref(false)
const dlgMode = ref<DlgMode>('create')
const editingId = ref<number | null>(null)
const editingRow = ref<Row | null>(null)
const amapWebKey = ref('')

async function loadSettings() {
  try {
    const res = await systemApi.settings()
    const data = (res.data || {}) as { list?: Record<string, unknown>[] }
    const row = data.list?.[0] || (res.data as Record<string, unknown>) || {}
    amapWebKey.value = String(row.amap_web_key || '').trim()
  } catch {
    /* ignore */
  }
}

async function load() {
  loading.value = true
  try {
    const res = await hrApi.geofences()
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  dlgMode.value = 'create'
  editingId.value = null
  editingRow.value = null
  dlg.value = true
}

function openView(row: Row) {
  dlgMode.value = 'view'
  editingId.value = Number(row.id)
  editingRow.value = row
  dlg.value = true
}

function openEdit(row: Row) {
  dlgMode.value = 'edit'
  editingId.value = Number(row.id)
  editingRow.value = row
  dlg.value = true
}

async function onSaved() {
  await load()
}

async function removeRow(row: Row) {
  await ElMessageBox.confirm(`删除围栏「${row.name}」？`, '提示')
  const res = await hrApi.deleteGeofence(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg || '删除失败')
  ElMessage.success('已删除')
  await load()
}

onMounted(async () => {
  await loadSettings()
  await load()
})
</script>

<template>
  <div v-loading="loading" class="geo">
    <header class="head">
      <div>
        <h2 class="title">打卡范围</h2>
        <p class="desc">
          在高德地图上绘制多边形可打卡区域。是否强制围栏打卡请在「班次管理」编辑班次时开启「围栏打卡」，并关联本范围；补卡始终可绕过。
        </p>
      </div>
      <div class="actions">
        <el-button type="primary" @click="openCreate">新建围栏</el-button>
        <el-button @click="load">刷新</el-button>
      </div>
    </header>

    <el-alert
      v-if="!amapWebKey"
      type="warning"
      show-icon
      :closable="false"
      title="未配置高德 Web Key"
      description="请到「系统管理 → 基础设置」填写 amap_web_key（及可选安全密钥）后再绘制围栏。"
      class="mb"
    />

    <el-table :data="list" border stripe empty-text="暂无围栏，请新建">
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column label="点数" width="80" align="center">
        <template #default="{ row }">{{ row.point_count ?? '-' }}</template>
      </el-table-column>
      <el-table-column label="关联班次" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="Number(row.shift_count) > 0">{{ row.shift_count }} 个：{{ row.shift_label || '—' }}</span>
          <span v-else class="muted">未关联</span>
        </template>
      </el-table-column>
      <el-table-column label="启用" width="90" align="center">
        <template #default="{ row }">
          <el-tag size="small" :type="row.enabled ? 'success' : 'info'">{{ row.enabled ? '是' : '否' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openView(row)">查看</el-button>
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="removeRow(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <GeofenceEditorDialog
      v-model="dlg"
      :mode="dlgMode"
      :geofence-id="editingId"
      :initial-row="editingRow"
      @saved="onSaved"
    />
  </div>
</template>

<style scoped>
.geo { background: #fff; padding: 16px 18px; border-radius: 10px; border: 1px solid #e2e8ee; }
.head { display: flex; justify-content: space-between; gap: 12px; align-items: flex-start; margin-bottom: 12px; }
.title { margin: 0 0 4px; font-size: 18px; font-weight: 600; color: #1f2a33; }
.desc { margin: 0; color: #5c6b75; font-size: 13px; max-width: 640px; line-height: 1.5; }
.actions { display: flex; gap: 8px; flex-shrink: 0; }
.mb { margin-bottom: 12px; }
.muted { color: #8a9aa3; }
</style>
