<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { productionApi } from '@erp/shared'
import { ProdTaskSelect, RoleSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './productionSectionStyles.css'

const props = defineProps<{ section: string }>()

const yieldTraceCols: MobileCardColumn[] = [
  { prop: 'process_name', label: '工序', primary: true },
  { prop: 'trace_code', label: '溯源' },
  { prop: 'board_count', label: '板数' },
  { prop: 'input_kg', label: '投料 kg' },
  { prop: 'output_kg', label: '完工 kg' },
  { prop: 'loss_kg', label: '扣损 kg' },
  { prop: 'loss_rate', label: '扣损率' },
]
const progressCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '任务单', primary: true },
  { prop: 'status', label: '状态' },
  { prop: 'plan_qty', label: '计划' },
  { prop: 'completed_qty', label: '完成' },
  { prop: 'progress_pct', label: '进度%' },
  { prop: 'created_at', label: '创建' },
]
const mergeCols: MobileCardColumn[] = [
  { prop: 'merge_no', label: '整合号', primary: true },
  { prop: 'title', label: '标题' },
  { prop: 'status', label: '状态' },
  { prop: 'result_task_id', label: '结果任务' },
]
const drawingCols: MobileCardColumn[] = [
  { prop: 'drawing_code', label: '编码', primary: true },
  { prop: 'drawing_name', label: '名称' },
  { prop: 'task_id', label: '任务' },
  { prop: 'file_url', label: '文件' },
]
const costHideCols: MobileCardColumn[] = [
  { prop: 'name', label: '名称', primary: true },
  { prop: 'role_id', label: '角色' },
  { prop: 'field_scope', label: '字段范围' },
  { prop: 'is_enabled', label: '启用' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const yieldTraceCode = ref('')

const mergeForm = reactive({ title: '多单整合', task_ids: [] as number[] })
const drawingForm = reactive({ drawing_code: '', drawing_name: '', task_id: null as number | null, file_url: '' })
const hideForm = reactive({ role_id: 1, name: '隐藏成本字段' })

async function refresh() {
  loading.value = true
  try {
    let res
    switch (props.section) {
      case 'process-yield': {
        const qs = yieldTraceCode.value.trim()
          ? `trace_code=${encodeURIComponent(yieldTraceCode.value.trim())}`
          : ''
        res = await productionApi.processYieldTraces(qs || undefined)
        break
      }
      case 'progress':
        res = await productionApi.progress()
        break
      case 'merges':
        res = await productionApi.taskMerges()
        break
      case 'drawings':
        res = await productionApi.drawingLinks()
        break
      case 'cost-hide':
        res = await productionApi.costHidePolicies()
        break
      default:
        res = await productionApi.progress()
    }
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createMerge() {
  const ids = (mergeForm.task_ids || []).filter((n) => n > 0)
  if (!ids.length) return ElMessage.warning('请选择任务')
  const res = await productionApi.createTaskMerge({ title: mergeForm.title, task_ids: ids })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('整合单已建')
  await refresh()
}

async function confirmMerge(id: number) {
  const res = await productionApi.confirmTaskMerge(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`已生成任务 ${(res.data as Row)?.result_task && ((res.data as Row).result_task as Row).doc_no}`)
  await refresh()
}

async function createDrawing() {
  const res = await productionApi.createDrawingLink({ ...drawingForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('图纸已挂接')
  await refresh()
}

async function createHide() {
  const res = await productionApi.createCostHidePolicy({ ...hideForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('策略已保存')
  await refresh()
}

watch(() => props.section, () => refresh())
onMounted(() => refresh())
</script>

<template>
  <div class="production-section" v-loading="loading">
    <template v-if="section === 'process-yield'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="yieldTraceCode" clearable placeholder="溯源码" style="width:180px" @keyup.enter="refresh" />
            <span class="hint">投入=领取净量；产出=下道移转+入库。逐工序结束或自动结案后可见扣损。</span>
            <template #actions>
              <el-button size="small" @click="refresh">查询</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="yieldTraceCols">
          <el-table :data="list" size="small" border stripe>
            <el-table-column prop="process_name" label="工序" width="120" />
            <el-table-column prop="trace_code" label="溯源" min-width="120" />
            <el-table-column prop="board_count" label="板数" width="80" />
            <el-table-column label="投料 kg" width="100">
              <template #default="{ row }">{{ Number(row.input_kg || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="完工 kg" width="100">
              <template #default="{ row }">{{ Number(row.output_kg || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="扣损 kg" width="100">
              <template #default="{ row }">{{ Number(row.loss_kg || 0).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="扣损率" width="90">
              <template #default="{ row }">{{ (Number(row.loss_rate || 0) * 100).toFixed(1) }}%</template>
            </el-table-column>
            <el-table-column prop="created_at" label="计算时间" min-width="160" />
          </el-table>
          <template #extra="{ row }">
            <el-tag size="small">{{ ((Number(row.loss_rate || 0) * 100).toFixed(1)) }}%</el-tag>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'progress'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <template #actions>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="progressCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="任务单" width="160" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column prop="plan_qty" label="计划" width="100" />
            <el-table-column prop="completed_qty" label="完成" width="100" />
            <el-table-column prop="progress_pct" label="进度%" width="100" />
            <el-table-column prop="created_at" label="创建" />
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'merges'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="标题"><el-input v-model="mergeForm.title" /></el-form-item>
              <el-form-item label="任务"><ProdTaskSelect v-model="mergeForm.task_ids" multiple style="width:280px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createMerge">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="mergeCols">
          <el-table :data="list" size="small">
            <el-table-column prop="merge_no" label="整合号" width="150" />
            <el-table-column prop="title" label="标题" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column prop="result_task_id" label="结果任务" width="100" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="primary" @click="confirmMerge(Number(row.id))">确认整合</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="primary" @click="confirmMerge(Number(row.id))">确认整合</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'drawings'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="图纸编码"><el-input v-model="drawingForm.drawing_code" /></el-form-item>
              <el-form-item label="名称"><el-input v-model="drawingForm.drawing_name" /></el-form-item>
              <el-form-item label="任务"><ProdTaskSelect v-model="drawingForm.task_id" clearable /></el-form-item>
              <el-form-item label="文件URL"><el-input v-model="drawingForm.file_url" style="width:200px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createDrawing">挂接</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="drawingCols">
          <el-table :data="list" size="small">
            <el-table-column prop="drawing_code" label="编码" width="120" />
            <el-table-column prop="drawing_name" label="名称" />
            <el-table-column prop="task_id" label="任务" width="80" />
            <el-table-column prop="file_url" label="文件" min-width="160" show-overflow-tooltip />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'cost-hide'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="角色"><RoleSelect v-model="hideForm.role_id" /></el-form-item>
              <el-form-item label="名称"><el-input v-model="hideForm.name" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createHide">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="costHideCols">
          <el-table :data="list" size="small">
            <el-table-column prop="role_id" label="角色" width="90" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="field_scope" label="字段范围" min-width="200" show-overflow-tooltip />
            <el-table-column prop="is_enabled" label="启用" width="80" />
          </el-table>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>