<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  productionApi,
  PROCESS_TYPE_OPTIONS,
  PROCESS_PAY_MODE_OPTIONS,
  STATUS_ACTIVE_OPTIONS,
  formOptionLabel,
} from '@erp/shared'
import { EnumSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './productionSectionStyles.css'

const props = defineProps<{ section: string }>()

const processCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'code', label: '编码' },
  { prop: 'process_type_label', label: '类型' },
  { prop: 'pay_mode_label', label: '计费' },
  { prop: 'status_label', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const processEditDlg = ref(false)
const processEditForm = reactive({ id: 0, code: '', name: '', process_type: 'other', pay_mode: 'none', status: 'active' })
const processForm = reactive({ code: '', name: '', process_type: 'other', pay_mode: 'none', status: 'active' })
const processDlg = ref(false)

function processTypeLabel(v: unknown) {
  return formOptionLabel(PROCESS_TYPE_OPTIONS, v)
}
function processPayModeLabel(v: unknown) {
  return formOptionLabel(PROCESS_PAY_MODE_OPTIONS, v)
}
function processStatusLabel(v: unknown) {
  return formOptionLabel(STATUS_ACTIVE_OPTIONS, v)
}

const processDisplayList = computed(() =>
  list.value.map((row) => ({
    ...row,
    process_type_label: processTypeLabel(row.process_type),
    pay_mode_label: processPayModeLabel(row.pay_mode || (row.is_piecework ? 'weight' : 'none')),
    status_label: processStatusLabel(row.status || 'active'),
  })),
)

async function refresh() {
  loading.value = true
  try {
    const res = await productionApi.processes()
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

function resetProcessForm() {
  processForm.code = ''
  processForm.name = ''
  processForm.process_type = 'other'
  processForm.pay_mode = 'none'
  processForm.status = 'active'
}

function openCreateProcess() {
  resetProcessForm()
  processDlg.value = true
}

async function createProcess() {
  if (!processForm.name.trim()) return ElMessage.warning('请填工序名称')
  const code = processForm.code.trim() || `P${Date.now().toString().slice(-6)}`
  const res = await productionApi.createProcess({
    code,
    name: processForm.name.trim(),
    process_type: processForm.process_type,
    pay_mode: processForm.pay_mode,
    status: processForm.status,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('工序已创建')
  processDlg.value = false
  resetProcessForm()
  await refresh()
}

function openEditProcess(row: Row) {
  processEditForm.id = Number(row.id)
  processEditForm.code = String(row.code || '')
  processEditForm.name = String(row.name || '')
  processEditForm.process_type = String(row.process_type || 'other')
  processEditForm.pay_mode = String(row.pay_mode || (row.is_piecework ? 'weight' : 'none'))
  processEditForm.status = String(row.status || 'active')
  processEditDlg.value = true
}

async function saveEditProcess() {
  if (!processEditForm.id) return
  if (!processEditForm.name.trim()) return ElMessage.warning('请填工序名称')
  const res = await productionApi.updateProcess(processEditForm.id, {
    code: processEditForm.code.trim(),
    name: processEditForm.name.trim(),
    process_type: processEditForm.process_type,
    pay_mode: processEditForm.pay_mode,
    status: processEditForm.status,
  })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('工序已更新')
  processEditDlg.value = false
  await refresh()
}

watch(() => props.section, () => refresh())
onMounted(() => refresh())
</script>

<template>
  <div class="production-section" v-loading="loading">
    <ListPageLayout>
      <template #filter>
        <p class="mode-hint">
          计费：不计费 / 按重量 / 按件。仅「按重量|按件 × 计件工或计件临时工」才预估与日结金额（当前均按 kg×工价）。按天临时工只记产量。App 过站须手动指定工序。
        </p>
        <FilterBar>
          <template #actions>
            <el-button type="primary" size="small" @click="openCreateProcess">新增工序</el-button>
            <el-button size="small" @click="refresh">刷新</el-button>
          </template>
        </FilterBar>
      </template>
      <TableOrCards :data="processDisplayList" :loading="loading" :columns="processCols">
        <el-table :data="processDisplayList" size="small" stripe>
          <el-table-column prop="code" label="编码" width="120" />
          <el-table-column prop="name" label="名称" min-width="140" />
          <el-table-column prop="process_type_label" label="类型" width="100" />
          <el-table-column prop="pay_mode_label" label="计费" width="100">
            <template #default="{ row }">
              <el-tag
                size="small"
                :type="row.pay_mode === 'weight' ? 'warning' : row.pay_mode === 'piece' ? 'success' : 'info'"
              >{{ row.pay_mode_label }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="status_label" label="状态" width="90">
            <template #default="{ row }">
              <el-tag size="small" :type="row.status === 'inactive' ? 'danger' : 'success'">{{ row.status_label }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openEditProcess(row)">配置</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #extra="{ row }">
          <el-tag size="small" :type="row.status === 'inactive' ? 'danger' : 'success'">{{ row.status_label }}</el-tag>
        </template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="openEditProcess(row)">配置</el-button>
        </template>
      </TableOrCards>
    </ListPageLayout>

    <el-dialog v-model="processDlg" title="新增工序" width="520px" destroy-on-close>
      <el-form label-width="90px">
        <el-form-item label="编码"><el-input v-model="processForm.code" placeholder="可空，自动生成" /></el-form-item>
        <el-form-item label="名称" required><el-input v-model="processForm.name" placeholder="如：去皮、切断" /></el-form-item>
        <el-form-item label="类型"><EnumSelect v-model="processForm.process_type" :options="PROCESS_TYPE_OPTIONS" style="width:100%" /></el-form-item>
        <el-form-item label="计费">
          <EnumSelect v-model="processForm.pay_mode" :options="PROCESS_PAY_MODE_OPTIONS" style="width:100%" />
          <p class="hint" style="margin:6px 0 0">不计费 / 按重量 / 按件；按件与按重量目前均按 kg×工价核算</p>
        </el-form-item>
        <el-form-item label="状态"><EnumSelect v-model="processForm.status" :options="STATUS_ACTIVE_OPTIONS" style="width:100%" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="processDlg = false">取消</el-button>
        <el-button type="primary" @click="createProcess">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="processEditDlg" title="配置工序" width="520px" destroy-on-close>
      <el-form label-width="90px">
        <el-form-item label="编码"><el-input v-model="processEditForm.code" /></el-form-item>
        <el-form-item label="名称" required><el-input v-model="processEditForm.name" /></el-form-item>
        <el-form-item label="类型"><EnumSelect v-model="processEditForm.process_type" :options="PROCESS_TYPE_OPTIONS" style="width:100%" /></el-form-item>
        <el-form-item label="计费">
          <EnumSelect v-model="processEditForm.pay_mode" :options="PROCESS_PAY_MODE_OPTIONS" style="width:100%" />
          <p class="hint" style="margin:6px 0 0">不计费 / 按重量 / 按件</p>
        </el-form-item>
        <el-form-item label="状态"><EnumSelect v-model="processEditForm.status" :options="STATUS_ACTIVE_OPTIONS" style="width:100%" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="processEditDlg = false">取消</el-button>
        <el-button type="primary" @click="saveEditProcess">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>