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
import { writeoffCols, recognitionCols, fxCols, allocCols, alertCols, reconcileCols, prepayCols } from './financeMobileCols'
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

    <template v-if="section === 'writeoffs'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="收款核单（确认后入资金账户）">
        <el-form inline size="small">
          <el-form-item label="客户"><CustomerSelect v-model="writeoffForm.customer_id" :clearable="false" /></el-form-item>
          <el-form-item label="金额"><el-input-number v-model="writeoffForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="资金账户">
            <el-select v-model="writeoffForm.fund_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="String(f.id)" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="订单"><SalesOrderSelect v-model="writeoffForm.sales_order_id" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createWriteoff({ ...writeoffForm }), '核单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="writeoffCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" /><el-table-column prop="customer_name" label="客户" min-width="120" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column prop="account_name" label="账户" width="120" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmWriteoff(Number(row.id)), '已确认入账')">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmWriteoff(Number(row.id)), '已确认入账')">确认</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'recognitions'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-alert
        class="mb"
        type="warning"
        :closable="false"
        title="若该客户已有收款核单入账，确认认款时不会重复增加资金余额，避免双计。"
      />
      <el-card class="mb" header="销售认款">
        <el-form inline size="small">
          <el-form-item label="客户"><CustomerSelect v-model="recognitionForm.customer_id" :clearable="false" /></el-form-item>
          <el-form-item label="金额"><el-input-number v-model="recognitionForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="资金账户">
            <el-select v-model="recognitionForm.fund_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="String(f.id)" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createRecognition({ ...recognitionForm }), '认款已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="recognitionCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" /><el-table-column prop="customer_name" label="客户" min-width="120" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column prop="account_name" label="账户" width="120" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmRecognition(Number(row.id)), '已认款')">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmRecognition(Number(row.id)), '已认款')">确认</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'fx' || section === 'fx-query'">
      <el-card v-if="section==='fx'" class="mb" header="外币结汇">
        <el-form inline size="small">
          <el-form-item label="币种"><EnumSelect v-model="fxForm.currency" :options="CURRENCY_OPTIONS" :clearable="false" style="width:140px" /></el-form-item>
          <el-form-item label="外币金额"><el-input-number v-model="fxForm.amount_fx" :min="0.01" /></el-form-item>
          <el-form-item label="汇率"><el-input-number v-model="fxForm.rate" :min="0.0001" :step="0.01" /></el-form-item>
          <el-form-item label="入账账户">
            <el-select v-model="fxForm.fund_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="String(f.id)" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createFx({ ...fxForm }), '结汇单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="fxCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" /><el-table-column prop="currency" label="币种" width="80" />
          <el-table-column label="外币" width="100"><template #default="{ row }">{{ money(row.amount_fx) }}</template></el-table-column>
          <el-table-column prop="rate" label="汇率" width="90" />
          <el-table-column label="本币" width="110"><template #default="{ row }">{{ money(row.amount_local) }}</template></el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column v-if="section==='fx'" label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmFx(Number(row.id)), '结汇已确认')">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template v-if="section==='fx'" #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.confirmFx(Number(row.id)), '结汇已确认')">确认</el-button>
        </template>
      </TableOrCards>
    </template>

    <template v-if="section === 'allocations'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="费用分摊">
        <el-form inline size="small">
          <el-form-item label="源金额"><el-input-number v-model="allocForm.source_amount" :min="0.01" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createAllocation({ ...allocForm }), '分摊已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="allocCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column label="金额" width="120"><template #default="{ row }">{{ money(row.source_amount) }}</template></el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status!=='revoked'" link type="danger" @click="run(() => financeApi.revokeAllocation(Number(row.id)), '已撤销')">撤销</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status!=='revoked'" link type="danger" @click="run(() => financeApi.revokeAllocation(Number(row.id)), '已撤销')">撤销</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'alerts'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="收款预警">
        <el-form inline size="small">
          <el-form-item label="客户"><CustomerSelect v-model="alertForm.customer_id" :clearable="false" /></el-form-item>
          <el-form-item label="逾期天"><el-input-number v-model="alertForm.overdue_days" :min="0" /></el-form-item>
          <el-form-item label="金额"><el-input-number v-model="alertForm.amount" :min="0" /></el-form-item>
          <el-form-item label="到期日"><el-date-picker v-model="alertForm.due_date" type="date" value-format="YYYY-MM-DD" style="width:150px" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createAlert({ ...alertForm }), '预警已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="alertCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="customer_name" label="客户" min-width="120" /><el-table-column prop="overdue_days" label="逾期天" width="90" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='open'" link type="primary" @click="run(() => financeApi.handleAlert(Number(row.id), { remark: '已跟进' }), '已处理')">处理</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='open'" link type="primary" @click="run(() => financeApi.handleAlert(Number(row.id), { remark: '已跟进' }), '已处理')">处理</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'reconciles'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="出纳对账（账面余额自动带出）">
        <el-form inline size="small">
          <el-form-item label="资金账户">
            <el-select v-model="reconcileForm.fund_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="String(f.id)" :label="`${f.name}(${f.balance})`" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="实盘余额"><el-input-number v-model="reconcileForm.actual_balance" :min="0" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createReconcile({ ...reconcileForm }), '对账单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="reconcileCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column prop="account_name" label="账户" min-width="120" />
          <el-table-column label="账面" width="110"><template #default="{ row }">{{ money(row.book_balance) }}</template></el-table-column>
          <el-table-column label="实盘" width="110"><template #default="{ row }">{{ money(row.actual_balance) }}</template></el-table-column>
          <el-table-column label="差额" width="110"><template #default="{ row }">{{ money(row.diff) }}</template></el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft'" link type="primary" @click="confirmReconcileRow(row)">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="confirmReconcileRow(row)">确认</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'prepays'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="预收/预付">
        <el-form inline size="small">
          <el-form-item label="类型">
            <el-select v-model="prepayForm.party_type" style="width:110px">
              <el-option label="客户" value="customer" />
              <el-option label="供应商" value="supplier" />
              <el-option label="农户" value="farmer" />
            </el-select>
          </el-form-item>
          <el-form-item label="对方">
            <CustomerSelect v-if="prepayForm.party_type === 'customer'" v-model="prepayForm.party_id" :clearable="false" />
            <SupplierSelect v-else-if="prepayForm.party_type === 'supplier'" v-model="prepayForm.party_id" :clearable="false" />
            <el-select v-else v-model="prepayForm.party_id" style="width:160px" filterable>
              <el-option v-for="f in farmers" :key="String(f.id)" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="方向">
            <el-select v-model="prepayForm.direction" style="width:90px"><el-option label="预收" value="in" /><el-option label="预付" value="out" /></el-select>
          </el-form-item>
          <el-form-item label="金额"><el-input-number v-model="prepayForm.amount" :min="0.01" /></el-form-item>
          <el-form-item label="资金账户">
            <el-select v-model="prepayForm.fund_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="String(f.id)" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createPrepay({ ...prepayForm }), '已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="prepayCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column label="类型" width="90"><template #default="{ row }">{{ finPartyLabel(row.party_type) }}</template></el-table-column>
          <el-table-column prop="party_name" label="对方" min-width="120" />
          <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
          <el-table-column label="余额" width="110"><template #default="{ row }">{{ money(row.balance) }}</template></el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

  </FinanceSectionFrame>
</template>
