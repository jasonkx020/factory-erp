<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { inventoryApi, productApi, financeApi } from '@erp/shared'
import { SupplierSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './inventorySectionStyles.css'

const props = defineProps<{ section: string }>()

const router = useRouter()

const payableCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'supplier_id', label: '供应商' },
  { prop: 'product_id', label: '物料' },
  { prop: 'amount', label: '金额' },
  { prop: 'status', label: '状态' },
]
const purchaseReturnCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'supplier_id', label: '供应商' },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'status', label: '状态' },
  { prop: 'reason', label: '原因' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const products = ref<Row[]>([])
const fundAccounts = ref<Row[]>([])
const payFundAccountId = ref(0)

const payableForm = reactive({
  supplier_id: 1,
  product_id: 1,
  qty: 10,
  amount: 100,
  consume_txn_id: 0 as number,
})

async function loadMeta() {
  const [p, f] = await Promise.all([productApi.list(), financeApi.fundAccounts()])
  products.value = ((p.data as { list?: Row[] })?.list) || []
  fundAccounts.value = ((f.data as { list?: Row[] })?.list) || []
  if (fundAccounts.value[0]) payFundAccountId.value = Number(fundAccounts.value[0].id)
  if (products.value[0]) {
    payableForm.product_id = Number(products.value[0].id)
  }
}

async function refresh() {
  loading.value = true
  try {
    const res =
      props.section === 'purchase-returns'
        ? await inventoryApi.purchaseReturns()
        : await inventoryApi.materialToPayables()
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createPayable() {
  const res = await inventoryApi.createMaterialToPayable({ ...payableForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`转应付 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function submitPayable(id: number) {
  const res = await inventoryApi.submitMaterialToPayable(id)
  if (res.code !== 1) return ElMessage.error(res.msg || '确认入账失败')
  ElMessage.success('已确认入账（生成应付凭证，未扣现金）')
  await refresh()
}

async function payPayable(id: number) {
  const res = await inventoryApi.payMaterialToPayable(id, { fund_account_id: payFundAccountId.value || undefined })
  if (res.code !== 1) return ElMessage.error(res.msg || '支付失败')
  ElMessage.success('已支付并生成付款凭证')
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
    <template v-if="section === 'to-payable'">
      <el-alert
        class="mb"
        type="info"
        :closable="false"
        title="确认入账生成应付凭证（不扣现金）；支付时从资金账户扣款并生成付款凭证"
      />
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="供应商"><SupplierSelect v-model="payableForm.supplier_id" /></el-form-item>
              <el-form-item label="物料">
                <el-select v-model="payableForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="payableForm.qty" :min="0" /></el-form-item>
              <el-form-item label="金额"><el-input-number v-model="payableForm.amount" :min="0" :step="0.01" /></el-form-item>
              <el-form-item label="付款账户">
                <el-select v-model="payFundAccountId" style="width:140px">
                  <el-option v-for="a in fundAccounts" :key="String(a.id)" :label="String(a.name)" :value="Number(a.id)" />
                </el-select>
              </el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createPayable">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="payableCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="supplier_id" label="供应商" width="90" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="amount" label="金额" width="100" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="160">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="primary" @click="submitPayable(Number(row.id))">确认入账</el-button>
                <el-button v-if="row.status==='posted' || row.status==='submitted'" link type="success" @click="payPayable(Number(row.id))">支付</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="primary" @click="submitPayable(Number(row.id))">确认入账</el-button>
            <el-button v-if="row.status==='posted' || row.status==='submitted'" link type="success" @click="payPayable(Number(row.id))">支付</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'purchase-returns'">
      <el-alert
        class="mb"
        type="info"
        :closable="false"
        title="库存侧只读视图；办理退货过账请使用采购管理 → 采购退货"
      />
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <span class="hint">跳转采购模块办理退货过账。</span>
            <template #actions>
              <el-button type="primary" size="small" @click="router.push('/purchase/hub/returns')">前往采购退货</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="purchaseReturnCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="supplier_id" label="供应商" width="90" />
            <el-table-column prop="warehouse_id" label="仓" width="80" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="reason" label="原因" min-width="160" />
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>