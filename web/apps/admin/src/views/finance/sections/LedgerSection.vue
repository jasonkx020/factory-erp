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
import { subjectCols, ledgerCols, incomeExpenseCols } from './financeMobileCols'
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

    <template v-if="section === 'subjects'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="新建会计科目">
        <el-form inline size="small">
          <el-form-item label="编码"><el-input v-model="subjectForm.code" style="width:120px" /></el-form-item>
          <el-form-item label="名称"><el-input v-model="subjectForm.name" style="width:160px" /></el-form-item>
          <el-form-item label="类型">
            <el-select v-model="subjectForm.subject_type" style="width:110px">
              <el-option label="资产" value="asset" /><el-option label="负债" value="liability" />
              <el-option label="权益" value="equity" />
              <el-option label="收入" value="income" /><el-option label="费用" value="expense" />
            </el-select>
          </el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createSubject({ ...subjectForm }), '已建科目')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="subjectCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="code" label="编码" width="100" /><el-table-column prop="name" label="名称" />
          <el-table-column label="类型" width="100">
            <template #default="{ row }">{{ finSubjectTypeLabel(row.subject_type) }}</template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'ledger'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="登记流水（同步更新资金账户余额）">
        <el-form inline size="small">
          <el-form-item label="方向">
            <el-select v-model="ledgerForm.direction" style="width:90px"><el-option label="收入" value="in" /><el-option label="支出" value="out" /></el-select>
          </el-form-item>
          <el-form-item label="金额"><el-input-number v-model="ledgerForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="资金账户">
            <el-select v-model="ledgerForm.account_id" style="width:140px">
              <el-option v-for="f in funds" :key="String(f.id)" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="对方"><el-input v-model="ledgerForm.counterparty" style="width:120px" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createLedger({ ...ledgerForm }), '流水已登记')">登记</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="ledgerCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column label="方向" width="80">
            <template #default="{ row }">{{ finDirLabel(row.direction) }}</template>
          </el-table-column>
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column prop="account_name" label="账户" width="120" />
          <el-table-column prop="biz_date" label="日期" width="110" />
          <el-table-column prop="counterparty" label="对方" /><el-table-column prop="remark" label="备注" />
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'income-expenses'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<TableOrCards :data="filteredList" :loading="loading" :columns="incomeExpenseCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="流水号" width="150" /><el-table-column prop="category" label="类别" width="120" />
          <el-table-column label="方向" width="80">
            <template #default="{ row }">{{ finDirLabel(row.direction) }}</template>
          </el-table-column>
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column prop="biz_date" label="日期" width="110" /><el-table-column prop="counterparty" label="对方" />
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

  </FinanceSectionFrame>
</template>
