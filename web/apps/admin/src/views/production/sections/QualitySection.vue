<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { productionApi, QC_TYPE_OPTIONS } from '@erp/shared'
import { ProductSelect, WarehouseSelect, EnumSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import { useCarrierCodeLabel } from '../../../composables/useCarrierCodeLabel'
import type { HubRow as Row } from './hubMeta'
import './productionSectionStyles.css'

const props = defineProps<{ section: string }>()

const { codeLabel, ensureLoaded: ensureCarrierLabel } = useCarrierCodeLabel()

const qcCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'qc_type', label: '类型' },
  { prop: 'result', label: '结果' },
  { prop: 'status', label: '状态' },
]
const reworkCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'process_id', label: '工序' },
  { prop: 'qty', label: '数量' },
  { prop: 'status', label: '状态' },
]
const scrapCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'product_id', label: '料号' },
  { prop: 'qty', label: '数量' },
  { prop: 'scrap_type', label: '类型' },
  { prop: 'status', label: '状态' },
]
const processReturnCols = computed<MobileCardColumn[]>(() => [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'board_code', label: codeLabel.value },
  { prop: 'return_weight', label: '退回kg' },
  { prop: 'reason', label: '原因' },
  { prop: 'status', label: '状态' },
])

const loading = ref(false)
const list = ref<Row[]>([])
const processes = ref<Row[]>([])

const scrapForm = reactive({ product_id: 1, qty: 10, scrap_type: 'cut_defect', process_id: 1, remark: '' })
const returnForm = reactive({ board_code: '', return_weight: 30, warehouse_id: 1, reason: '提前下班' })
const returnStatusFilter = ref('')
const transferUserId = ref<number | null>(null)
const qcForm = reactive({ qc_type: 'process', product_id: 3, process_id: 1, qty: 100 })
const reworkForm = reactive({ process_id: 1, qty: 10, remark: '' })

async function loadMeta() {
  const proc = await productionApi.processes()
  processes.value = ((proc.data as { list?: Row[] })?.list) || []
  if (processes.value[0]) {
    const id = Number(processes.value[0].id)
    scrapForm.process_id = id
    qcForm.process_id = id
    reworkForm.process_id = id
  }
}

async function refresh() {
  loading.value = true
  try {
    let res
    if (props.section === 'qc') res = await productionApi.qcOrders()
    else if (props.section === 'reworks') res = await productionApi.reworks()
    else if (props.section === 'scraps') res = await productionApi.scraps()
    else {
      const qs = returnStatusFilter.value ? `status=${encodeURIComponent(returnStatusFilter.value)}` : ''
      res = await productionApi.listProcessReturns(qs || undefined)
    }
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createScrap() {
  const res = await productionApi.createScrap({ ...scrapForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('废料已登记')
  await refresh()
}

async function createProcessReturn() {
  if (!returnForm.board_code.trim()) return ElMessage.warning(`请填写${codeLabel.value}`)
  const res = await productionApi.createProcessReturn({ ...returnForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`退库单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function actProcessReturn(id: number, act: 'submit' | 'approve' | 'reject' | 'warehouse-confirm' | 'transfer') {
  let res
  if (act === 'submit') res = await productionApi.submitProcessReturn(id)
  else if (act === 'approve') res = await productionApi.approveProcessReturn(id)
  else if (act === 'reject') res = await productionApi.rejectProcessReturn(id, { remark: '驳回' })
  else if (act === 'warehouse-confirm') res = await productionApi.warehouseConfirmProcessReturn(id)
  else {
    if (!transferUserId.value) return ElMessage.warning('请填写转交用户ID')
    res = await productionApi.transferProcessReturn(id, { to_user_id: transferUserId.value })
  }
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已处理')
  await refresh()
}

async function createQc() {
  const res = await productionApi.createQcOrder({ ...qcForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检单已建')
  await refresh()
}

async function completeQc(id: number) {
  const res = await productionApi.completeQcOrder(id, { result: 'pass' })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('质检完成')
  await refresh()
}

async function createRework() {
  const res = await productionApi.createRework({ ...reworkForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('返修单已建')
  await refresh()
}

async function closeRework(id: number) {
  const res = await productionApi.closeRework(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已关闭')
  await refresh()
}

watch(() => props.section, () => refresh())
onMounted(async () => {
  await ensureCarrierLabel()
  await loadMeta()
  await refresh()
})
</script>

<template>
  <div class="production-section" v-loading="loading">
    <template v-if="section === 'qc'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="类型"><EnumSelect v-model="qcForm.qc_type" :options="QC_TYPE_OPTIONS" style="width:140px" /></el-form-item>
              <el-form-item label="产品"><ProductSelect v-model="qcForm.product_id" /></el-form-item>
              <el-form-item label="工序">
                <el-select v-model="qcForm.process_id" style="width:140px">
                  <el-option v-for="p in processes" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="qcForm.qty" :min="0" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createQc">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="qcCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="qc_type" label="类型" width="100" />
            <el-table-column prop="result" label="结果" width="90" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="success" @click="completeQc(Number(row.id))">完成</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="success" @click="completeQc(Number(row.id))">完成</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'reworks'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="工序">
                <el-select v-model="reworkForm.process_id" style="width:140px">
                  <el-option v-for="p in processes" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="reworkForm.qty" :min="0.01" /></el-form-item>
              <el-form-item label="备注"><el-input v-model="reworkForm.remark" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createRework">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="reworkCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="process_id" label="工序" width="80" />
            <el-table-column prop="qty" label="数量" width="90" />
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status!=='closed'" link @click="closeRework(Number(row.id))">关闭</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status!=='closed'" link @click="closeRework(Number(row.id))">关闭</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'scraps'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="料号"><ProductSelect v-model="scrapForm.product_id" /></el-form-item>
              <el-form-item label="数量"><el-input-number v-model="scrapForm.qty" :min="0" /></el-form-item>
              <el-form-item label="类型">
                <el-select v-model="scrapForm.scrap_type" style="width:140px">
                  <el-option label="切断次品" value="cut_defect" />
                  <el-option label="去芯次品" value="core_defect" />
                  <el-option label="切块次品" value="dice_defect" />
                  <el-option label="筛选装袋次品" value="sieve_bag_defect" />
                </el-select>
              </el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createScrap">登记</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="scrapCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="product_id" label="料号" width="80" />
            <el-table-column prop="qty" label="数量" width="90" />
            <el-table-column prop="scrap_type" label="类型" width="120" />
            <el-table-column prop="status" label="状态" width="90" />
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'process-returns'">
      <el-alert
        class="mb"
        type="info"
        :closable="false"
        title="退库 = 已领出未用完料还仓防丢失；班组长审批 → 仓管确认。不抹掉当日已确认完工计件。"
      />
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item :label="codeLabel"><el-input v-model="returnForm.board_code" style="width:160px" /></el-form-item>
              <el-form-item label="退回kg"><el-input-number v-model="returnForm.return_weight" :min="0.01" :step="1" /></el-form-item>
              <el-form-item label="仓库"><WarehouseSelect v-model="returnForm.warehouse_id" /></el-form-item>
              <el-form-item label="原因"><el-input v-model="returnForm.reason" style="width:120px" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createProcessReturn">新建</el-button>
              <el-select v-model="returnStatusFilter" clearable placeholder="状态" style="width:160px" @change="refresh">
                <el-option label="草稿" value="draft" />
                <el-option label="待班组" value="pending_foreman" />
                <el-option label="待仓管" value="pending_warehouse" />
                <el-option label="已过账" value="posted" />
                <el-option label="已驳回" value="rejected" />
              </el-select>
              <el-input-number v-model="transferUserId" :min="1" placeholder="转交用户ID" controls-position="right" style="width:140px" />
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="processReturnCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="board_code" :label="codeLabel" width="130" />
            <el-table-column prop="return_weight" label="退回kg" width="90" />
            <el-table-column prop="warehouse_id" label="仓" width="60" />
            <el-table-column prop="reason" label="原因" min-width="100" />
            <el-table-column prop="status" label="状态" width="130" />
            <el-table-column label="操作" width="280" fixed="right">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="primary" @click="actProcessReturn(Number(row.id),'submit')">提交</el-button>
                <el-button v-if="row.status==='pending_foreman'" link type="primary" @click="actProcessReturn(Number(row.id),'approve')">班组通过</el-button>
                <el-button v-if="row.status==='pending_warehouse'" link type="success" @click="actProcessReturn(Number(row.id),'warehouse-confirm')">仓管确认</el-button>
                <el-button v-if="row.status==='pending_foreman' || row.status==='pending_warehouse'" link @click="actProcessReturn(Number(row.id),'transfer')">转交</el-button>
                <el-button v-if="row.status==='pending_foreman' || row.status==='pending_warehouse'" link type="danger" @click="actProcessReturn(Number(row.id),'reject')">驳回</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="primary" @click="actProcessReturn(Number(row.id),'submit')">提交</el-button>
            <el-button v-if="row.status==='pending_foreman'" link type="primary" @click="actProcessReturn(Number(row.id),'approve')">班组通过</el-button>
            <el-button v-if="row.status==='pending_warehouse'" link type="success" @click="actProcessReturn(Number(row.id),'warehouse-confirm')">仓管确认</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>