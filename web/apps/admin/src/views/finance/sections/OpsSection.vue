<script setup lang="ts">
import { computed, toRef } from 'vue'
import type { HubRow } from './hubMeta'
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
import { approvalCols, fundAccountCols, fundTransferCols, statementCols, costTraceCols, monthCloseCols } from './financeMobileCols'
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

const statementPreviewProfit = computed(
  () => (statementPreview.value?.profit_loss as HubRow) || {},
)
const statementPreviewCash = computed(() => {
  const cf = (statementPreview.value?.cash_flow as HubRow) || {}
  return { ...cf, in: cf.in, out: cf.out }
})
const statementPreviewBs = computed(
  () => (statementPreview.value?.balance_sheet as HubRow) || {},
)

</script>

<template>
  <FinanceSectionFrame
    v-model:keyword="keyword"
    :loading="loading"
    :stats="stats"
    :show-farmer-settle="showFarmerSettle"
    :farmer-pending="farmerPending"
  >

    <template v-if="section === 'approvals'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<TableOrCards :data="filteredList" :loading="loading" :columns="approvalCols">
        <el-table :data="filteredList" size="small">
          <el-table-column label="来源" width="90">
            <template #default="{ row }">{{ row.source === 'approval_item' ? '审批单' : '凭证' }}</template>
          </el-table-column>
          <el-table-column prop="biz_type" label="类型" width="100" /><el-table-column prop="doc_no" label="单号" width="150" />
          <el-table-column prop="title" label="摘要" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="160">
            <template #default="{ row }">
              <el-button v-if="row.status==='draft' || row.status==='pending' || row.status==='submitted'" link type="success" @click="run(() => financeApi.approveFinance(Number(row.id), { source: String(row.source || 'voucher') }), '已批准')">批准</el-button>
              <el-button v-if="row.status==='draft' || row.status==='pending' || row.status==='submitted'" link type="danger" @click="run(() => financeApi.rejectFinance(Number(row.id), { source: String(row.source || 'voucher') }), '已驳回')">驳回</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='draft' || row.status==='pending' || row.status==='submitted'" link type="success" @click="run(() => financeApi.approveFinance(Number(row.id), { source: String(row.source || 'voucher') }), '已批准')">批准</el-button>
          <el-button v-if="row.status==='draft' || row.status==='pending' || row.status==='submitted'" link type="danger" @click="run(() => financeApi.rejectFinance(Number(row.id), { source: String(row.source || 'voucher') }), '已驳回')">驳回</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'funds'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-radio-group v-model="fundTab" size="small" class="mb">
        <el-radio-button value="accounts">资金账户</el-radio-button>
        <el-radio-button value="transfers">资金调拨</el-radio-button>
      </el-radio-group>
      <el-card v-if="fundTab==='accounts'" class="mb" header="新建资金账户">
        <el-form inline size="small">
          <el-form-item label="编码"><el-input v-model="fundAccForm.code" style="width:120px" /></el-form-item>
          <el-form-item label="名称"><el-input v-model="fundAccForm.name" style="width:140px" /></el-form-item>
          <el-form-item label="币种"><EnumSelect v-model="fundAccForm.currency" :options="CURRENCY_OPTIONS" :clearable="false" style="width:140px" /></el-form-item>
          <el-form-item label="期初"><el-input-number v-model="fundAccForm.balance" :min="0" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createFundAccount({ ...fundAccForm }), '账户已建')">新建</el-button>
        </el-form>
      </el-card>
      <el-card v-else class="mb" header="资金调拨（过账双边余额）">
        <el-form inline size="small">
          <el-form-item label="转出">
            <el-select v-model="fundTfForm.from_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="'f'+f.id" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="转入">
            <el-select v-model="fundTfForm.to_account_id" style="width:140px">
              <el-option v-for="f in funds" :key="'t'+f.id" :label="String(f.name)" :value="Number(f.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="金额"><el-input-number v-model="fundTfForm.amount" :min="0.01" /></el-form-item>
          <el-button type="primary" @click="run(() => financeApi.createFundTransfer({ ...fundTfForm }), '调拨单已建')">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="fundTab === 'accounts' ? fundAccountCols : fundTransferCols">
        <el-table :data="filteredList" size="small">
          <template v-if="fundTab==='accounts'">
            <el-table-column prop="code" label="编码" width="120" /><el-table-column prop="name" label="名称" />
            <el-table-column prop="currency" label="币种" width="80" />
            <el-table-column label="余额" width="120"><template #default="{ row }">{{ money(row.balance) }}</template></el-table-column>
            <el-table-column label="状态" width="90">
              <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
            </el-table-column>
          </template>
          <template v-else>
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="from_account_name" label="转出" min-width="120" /><el-table-column prop="to_account_name" label="转入" min-width="120" />
            <el-table-column label="金额" width="110"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
            <el-table-column label="状态" width="90">
              <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
            </el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.postFundTransfer(Number(row.id)), '已过账')">过账</el-button>
              </template>
            </el-table-column>
          </template>
        </el-table>
        <template v-if="fundTab==='transfers'" #actions="{ row }">
          <el-button v-if="row.status==='draft'" link type="primary" @click="run(() => financeApi.postFundTransfer(Number(row.id)), '已过账')">过账</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'statements'">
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
        type="info"
        :closable="false"
        title="数据来源：已过账凭证（含业务自动凭证）。若期间无凭证，则回退按流水汇总。"
      />
      <div class="mb">
        <el-button type="primary" size="small" @click="generateStatements">生成三大表</el-button>
      </div>
      <JsonFallback v-if="statementPreview" title="三大表生成结果" :data="statementPreview" class="mb" />
      <div v-if="statementPreview" class="stmt-preview">
        <div class="stmt-group">
          <h4>利润表</h4>
          <div class="stmt-row"><span>期间</span><b>{{ statementPreview.period }}</b></div>
          <div class="stmt-row"><span>收入</span><b>{{ money(statementPreviewProfit.income) }}</b></div>
          <div class="stmt-row"><span>支出</span><b>{{ money(statementPreviewProfit.expense) }}</b></div>
          <div class="stmt-row"><span>利润</span><b>{{ money(statementPreviewProfit.profit) }}</b></div>
        </div>
        <div class="stmt-group">
          <h4>现金流量</h4>
          <div class="stmt-row"><span>流入</span><b>{{ money(statementPreviewCash.in) }}</b></div>
          <div class="stmt-row"><span>流出</span><b>{{ money(statementPreviewCash.out) }}</b></div>
          <div class="stmt-row"><span>净额</span><b>{{ money(statementPreviewCash.net) }}</b></div>
          <div class="stmt-row"><span>资金余额</span><b>{{ money(statementPreviewCash.fund_balance) }}</b></div>
        </div>
        <div class="stmt-group">
          <h4>资产负债表</h4>
          <div class="stmt-row"><span>资产</span><b>{{ money(statementPreviewBs.assets) }}</b></div>
          <div class="stmt-row"><span>负债</span><b>{{ money(statementPreviewBs.liabilities) }}</b></div>
          <div class="stmt-row"><span>权益</span><b>{{ money(statementPreviewBs.equity) }}</b></div>
          <div class="stmt-row"><span>现金</span><b>{{ money(statementPreviewBs.cash) }}</b></div>
        </div>
      </div>
      <TableOrCards :data="filteredList" :loading="loading" :columns="statementCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="code" label="报表" width="120" /><el-table-column prop="period" label="期间" width="110" />
          <el-table-column prop="title" label="标题" /><el-table-column prop="generated_at" label="生成时间" width="170" />
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'cost-traces'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<TableOrCards :data="filteredList" :loading="loading" :columns="costTraceCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="成本单" width="150" /><el-table-column prop="period" label="期间" width="100" />
          <el-table-column prop="source_type" label="来源类型" width="120" /><el-table-column prop="source_id" label="来源ID" width="90" />
          <el-table-column label="金额" width="120"><template #default="{ row }">{{ money(row.amount) }}</template></el-table-column>
        </el-table>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'month-closes'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="月度结转">
        <el-form inline size="small">
          <el-form-item label="年"><el-input-number v-model="monthForm.year" :min="2020" @change="refresh" /></el-form-item>
          <el-form-item label="月"><el-input-number v-model="monthForm.month" :min="1" :max="12" @change="refresh" /></el-form-item>
          <el-button type="primary" @click="closeMonthConfirm">结转</el-button>
        </el-form>
        <JsonFallback v-if="monthPreview" title="结转前预览" :data="monthPreview" class="mb" />
        <div v-if="monthPreview" class="month-preview">
          <span>本期预览 {{ monthPreview.period }}：</span>
          <span>自动凭证 {{ monthPreview.auto_voucher_count ?? 0 }}</span>
          <span>流水 {{ monthPreview.ledger_count ?? 0 }}</span>
          <span>未付物料应付 {{ monthPreview.unpaid_material_payable ?? 0 }}</span>
          <span v-if="Number(monthPreview.uncertified_input) > 0" style="color:#c45656">未认证进项 {{ monthPreview.uncertified_input }}</span>
          <span v-if="Number(monthPreview.invoice_no_voucher) > 0" style="color:#c45656">未生成凭证发票 {{ monthPreview.invoice_no_voucher }}</span>
        </div>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="monthCloseCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="year" label="年" width="90" /><el-table-column prop="month" label="月" width="80" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column prop="closed_at" label="结转时间" />
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="row.status==='closed'" link type="warning" @click="reopenMonthConfirm(row)">反结转</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button v-if="row.status==='closed'" link type="warning" @click="reopenMonthConfirm(row)">反结转</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

  </FinanceSectionFrame>
</template>
