<script setup lang="ts">
import { toRef } from 'vue'
import { financeApi, CURRENCY_OPTIONS, PAY_CHANNEL_OPTIONS } from '@erp/shared'
import {
  CustomerSelect,
  SupplierSelect,
  SalesOrderSelect,
  ProductSelect,
  EnumSelect,
} from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import { FilterBar, ListPageLayout, JsonFallback } from '../../../components/layout'
import {
  finDirLabel,
  finPartyLabel,
  finStatusLabel,
  finStatusType,
  finSubjectTypeLabel,
  money,
} from '../financeLabels'
import FinanceSectionFrame from './FinanceSectionFrame.vue'
import { useFinanceSectionCore } from './useFinanceSectionCore'
import { costCols, contractProfitCols, returnCols, arapCols } from './financeMobileCols'
import './financeSectionStyles.css'

const props = defineProps<{ section: string }>()
const {
  loading,
  funds,
  subjects,
  farmers,
  fundTab,
  keyword,
  filteredList,
  showCost,
  showProfit,
  showFarmerSettle,
  stats,
  goFarmerSettle,
  refresh,
  subjectForm,
  ledgerForm,
  voucherForm,
  invoiceForm,
  taxPeriod,
  vatWorksheet,
  vatReconcile,
  booksTab,
  trialRows,
  journalRows,
  syncInvoiceAmounts,
  createInvoiceWithLines,
  loadTaxFiling,
  generateVat,
  exportVatCsv,
  writeoffForm,
  recognitionForm,
  fxForm,
  allocForm,
  alertForm,
  reconcileForm,
  prepayForm,
  costForm,
  returnForm,
  arapForm,
  fundAccForm,
  fundTfForm,
  monthForm,
  mpForm,
  statementPreview,
  monthPreview,
  run,
  createVoucher,
  confirmReconcileRow,
  reopenMonthConfirm,
  generateStatements,
  closeMonthConfirm,
  farmerPending,
} = useFinanceSectionCore(toRef(props, 'section'))

</script>

<template>
  <FinanceSectionFrame
    v-model:keyword="keyword"
    :loading="loading"
    :stats="stats"
    :show-farmer-settle="showFarmerSettle"
    :farmer-pending="farmerPending"
  >

    <template v-if="section === 'cost-accountings'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="成本核算">
        <el-form inline size="small">
          <el-form-item label="期间"><el-date-picker v-model="costForm.period" type="month" value-format="YYYY-MM" style="width:140px" /></el-form-item>
          <el-form-item label="产品"><ProductSelect v-model="costForm.product_id" :clearable="false" /></el-form-item>
          <el-form-item label="物料成本"><el-input-number v-model="costForm.material_cost" :min="0" /></el-form-item>
          <el-form-item label="人工"><el-input-number v-model="costForm.labor_cost" :min="0" /></el-form-item>
          <el-form-item label="制造费用"><el-input-number v-model="costForm.overhead" :min="0" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createCostAccounting({ ...costForm }), '成本单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="costCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" /><el-table-column prop="period" label="期间" width="100" />
          <el-table-column prop="product_name" label="产品" min-width="120" />
          <el-table-column label="物料" width="100"><template #default="{ row }">{{ money(row.material_cost) }}</template></el-table-column>
          <el-table-column label="人工" width="100"><template #default="{ row }">{{ money(row.labor_cost) }}</template></el-table-column>
          <el-table-column label="制造" width="100"><template #default="{ row }">{{ money(row.overhead) }}</template></el-table-column>
          <el-table-column label="合计" width="110"><template #default="{ row }">{{ money(row.total_cost) }}</template></el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.calcCost(Number(row.id)), '已核算')">核算</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.calcCost(Number(row.id)), '已核算')">核算</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'contract-profits'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<div class="mb"><el-button type="primary" size="small" @click="run(() => financeApi.recalcContractProfit({}), '利润已重算')">重算合同利润</el-button></div>
      <TableOrCards :data="filteredList" :loading="loading" :columns="contractProfitCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="contract_no" label="合同" min-width="140" />
          <el-table-column prop="customer_name" label="客户" min-width="120" />
          <el-table-column label="收入" width="120"><template #default="{ row }">{{ money(row.revenue) }}</template></el-table-column>
          <el-table-column v-if="showCost" label="成本" width="120"><template #default="{ row }">{{ money(row.cost) }}</template></el-table-column>
          <el-table-column v-if="showProfit" label="利润" width="120"><template #default="{ row }">{{ money(row.profit) }}</template></el-table-column>
          <el-table-column prop="period" label="期间" width="100" />
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'return-finances'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="销售退货退单（财务）">
        <el-form inline size="small">
          <el-form-item label="订单"><SalesOrderSelect v-model="returnForm.order_id" /></el-form-item>
          <el-form-item label="金额"><el-input-number v-model="returnForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="资金账户">
            <el-select v-model="returnForm.fund_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="'rf'+f.id" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createReturnFinance({ ...returnForm }), '退单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="returnCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column prop="order_no" label="订单" min-width="140" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column prop="account_name" label="账户" width="120" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmReturnFinance(Number(row.id)), '已确认')">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmReturnFinance(Number(row.id)), '已确认')">确认</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'arap'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="往来调整">
        <el-form inline size="small">
          <el-form-item label="类型">
            <el-select v-model="arapForm.party_type" style="width:110px"><el-option label="客户" value="customer" /><el-option label="供应商" value="supplier" /></el-select>
          </el-form-item>
          <el-form-item label="对方">
            <CustomerSelect v-if="arapForm.party_type === 'customer'" v-model="arapForm.party_id" :clearable="false" />
            <SupplierSelect v-else v-model="arapForm.party_id" :clearable="false" />
          </el-form-item>
          <el-form-item label="金额"><el-input-number v-model="arapForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="方向">
            <el-select v-model="arapForm.direction" style="width:110px"><el-option label="调增" value="increase" /><el-option label="调减" value="decrease" /></el-select>
          </el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createArap({ ...arapForm }), '调整单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="arapCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column label="类型" width="90"><template #default="{ row }">{{ finPartyLabel(row.party_type) }}</template></el-table-column>
          <el-table-column prop="party_name" label="对方" min-width="120" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column label="方向" width="90"><template #default="{ row }">{{ finDirLabel(row.direction) }}</template></el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.postArap(Number(row.id)), '已过账')">过账</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.postArap(Number(row.id)), '已过账')">过账</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

  </FinanceSectionFrame>
</template>
