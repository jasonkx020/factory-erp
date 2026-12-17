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
import { orderCols, mpCols } from './financeMobileCols'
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

    <template v-if="section === 'orders'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-alert class="mb" type="info" :closable="false" title="财务视角销售订单（只读）；业务办理请到销售管理" />
      <TableOrCards :data="filteredList" :loading="loading" :columns="orderCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="160" />
          <el-table-column prop="customer_name" label="客户" min-width="120" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.total_amount) }}</template></el-table-column>
          <el-table-column label="已收" width="110"><template #default="{ row }">{{ money(row.received_amount) }}</template></el-table-column>
          <el-table-column prop="created_at" label="创建时间" />
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'miniprogram'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="小程序账单">
        <el-form inline size="small">
          <el-form-item label="单号"><el-input v-model="mpForm.bill_no" style="width:140px" placeholder="可空" /></el-form-item>
          <el-form-item label="渠道"><EnumSelect v-model="mpForm.channel" :options="PAY_CHANNEL_OPTIONS" :clearable="false" style="width:120px" /></el-form-item>
          <el-form-item label="金额"><el-input-number v-model="mpForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="订单"><SalesOrderSelect v-model="mpForm.order_id" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createMiniprogramBill({ ...mpForm }), '已建账单')">新建</el-button>
          <el-button @click="run(() => financeApi.reconcileMiniprogram({}), '已对账未付款账单')">一键对账</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="mpCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="bill_no" label="账单号" width="150" /><el-table-column prop="channel" label="渠道" width="100" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column prop="paid_at" label="支付/对账时间" />
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='unpaid'" link type="primary" @click="run(() => financeApi.reconcileMiniprogram({ id: Number(row.id) }), '已对账')">对账</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='unpaid'" link type="primary" @click="run(() => financeApi.reconcileMiniprogram({ id: Number(row.id) }), '已对账')">对账</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

  </FinanceSectionFrame>
</template>
