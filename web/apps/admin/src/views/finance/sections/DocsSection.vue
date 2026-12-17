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
import { voucherCols, invoiceCols, vatPeriodCols } from './financeMobileCols'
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

    <template v-if="section === 'vouchers'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-card class="mb" header="新建凭证（借贷需平衡后可审批）">
        <el-form inline size="small">
          <el-form-item label="摘要"><el-input v-model="voucherForm.summary" style="width:180px" /></el-form-item>
          <el-form-item label="期间"><el-date-picker v-model="voucherForm.period" type="month" value-format="YYYY-MM" style="width:130px" /></el-form-item>
          <el-form-item label="借方科目">
            <el-select v-model="voucherForm.debit_subject_id" style="width:150px">
              <el-option v-for="s in subjects" :key="'d'+s.id" :label="`${s.code} ${s.name}`" :value="Number(s.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="贷方科目">
            <el-select v-model="voucherForm.credit_subject_id" style="width:150px">
              <el-option v-for="s in subjects" :key="'c'+s.id" :label="`${s.code} ${s.name}`" :value="Number(s.id)" />
            </el-select>
          </el-form-item>
          <el-form-item label="金额"><el-input-number v-model="voucherForm.amount" :min="0.01" /></el-form-item>
          <el-button type="primary" @click="createVoucher">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="voucherCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="doc_no" label="凭证号" width="150" /><el-table-column prop="period" label="期间" width="100" />
          <el-table-column prop="invoice_no" label="发票号" width="120" />
          <el-table-column prop="biz_date" label="日期" width="110" /><el-table-column prop="summary" label="摘要" />
          <el-table-column label="来源" width="80" align="center">
            <template #default="{ row }">
              <el-tag v-if="row.auto_generated === 1 || row.auto_generated === true" size="small" type="success">自动</el-tag>
              <span v-else class="muted">手工</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="160">
            <template #default="{ row }">
              <template v-if="!(row.auto_generated === 1 || row.auto_generated === true)">
                <el-button v-if="row.status==='draft'" link type="success" @click="run(() => financeApi.approveVoucher(Number(row.id)), '已审批')">审批</el-button>
                <el-button v-if="row.status==='approved' || row.status==='draft'" link type="primary" @click="run(() => financeApi.postVoucher(Number(row.id)), '已过账')">过账</el-button>
              </template>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <template v-if="!(row.auto_generated === 1 || row.auto_generated === true)">
            <el-button v-if="row.status==='draft'" link type="success" @click="run(() => financeApi.approveVoucher(Number(row.id)), '已审批')">审批</el-button>
            <el-button v-if="row.status==='approved' || row.status==='draft'" link type="primary" @click="run(() => financeApi.postVoucher(Number(row.id)), '已过账')">过账</el-button>
          </template>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'invoices'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
<el-alert class="mb" type="info" :closable="false" title="价税勾稽容差 0.01；一般纳税人进项须认证后才能生成拆税凭证。重复生成凭证幂等不双记。" />
      <el-card class="mb" header="新建发票（含一行明细）">
        <el-form inline size="small">
          <el-form-item label="方向">
            <el-select v-model="invoiceForm.direction" style="width:100px"><el-option label="销项" value="out" /><el-option label="进项" value="in" /></el-select>
          </el-form-item>
          <el-form-item label="票种">
            <el-select v-model="invoiceForm.invoice_type" style="width:120px">
              <el-option label="专票" value="vat_special" /><el-option label="普票" value="vat_normal" />
            </el-select>
          </el-form-item>
          <el-form-item label="票号"><el-input v-model="invoiceForm.invoice_no" style="width:140px" /></el-form-item>
          <el-form-item label="对方"><el-input v-model="invoiceForm.counterparty_name" style="width:140px" /></el-form-item>
          <el-form-item label="品名"><el-input v-model="invoiceForm.item_name" style="width:120px" /></el-form-item>
          <el-form-item label="数量"><el-input-number v-model="invoiceForm.qty" :min="0" @change="syncInvoiceAmounts" /></el-form-item>
          <el-form-item label="不含税"><el-input-number v-model="invoiceForm.amount_ex_tax" :min="0" :precision="2" @change="syncInvoiceAmounts" /></el-form-item>
          <el-form-item label="税率"><el-input-number v-model="invoiceForm.tax_rate" :min="0" :max="1" :step="0.01" :precision="4" @change="syncInvoiceAmounts" /></el-form-item>
          <el-form-item label="税额"><el-input-number v-model="invoiceForm.tax" :min="0" :precision="2" disabled /></el-form-item>
          <el-form-item label="价税合计"><el-input-number v-model="invoiceForm.amount_inc_tax" :min="0" :precision="2" disabled /></el-form-item>
          <el-button type="primary" @click="createInvoiceWithLines">新建</el-button>
        </el-form>
      </el-card>
      <TableOrCards :data="filteredList" :loading="loading" :columns="invoiceCols">
        <el-table :data="filteredList" size="small">
          <el-table-column prop="invoice_no" label="票号" width="140" />
          <el-table-column label="方向" width="70"><template #default="{ row }">{{ finDirLabel(row.direction) }}</template></el-table-column>
          <el-table-column prop="counterparty_name" label="对方" min-width="100" />
          <el-table-column label="不含税" width="100"><template #default="{ row }">{{ money(row.amount_ex_tax || row.amount) }}</template></el-table-column>
          <el-table-column label="税额" width="90"><template #default="{ row }">{{ money(row.tax) }}</template></el-table-column>
          <el-table-column label="价税合计" width="100"><template #default="{ row }">{{ money(row.amount_inc_tax || row.amount) }}</template></el-table-column>
          <el-table-column label="认证" width="90">
            <template #default="{ row }">
              <el-tag size="small" :type="row.certify_status==='certified' ? 'success' : (row.certify_status==='pending' ? 'warning' : 'info')">
                {{ row.certify_status === 'certified' ? '已认证' : (row.certify_status === 'pending' ? '待认证' : '—') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="voucher_no" label="凭证" width="120" />
          <el-table-column label="状态" width="80">
            <template #default="{ row }"><el-tag size="small" :type="finStatusType(row.status)">{{ finStatusLabel(row.status) }}</el-tag></template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="{ row }">
              <el-button
                v-if="row.direction==='in' && row.certify_status!=='certified'"
                link type="warning"
                @click="run(() => financeApi.certifyInvoice(Number(row.id)), '已认证')"
              >认证</el-button>
              <el-button
                v-if="!row.voucher_id && !row.voucher_no"
                link type="primary"
                @click="run(() => financeApi.postInvoiceVoucher(Number(row.id)), '凭证已生成')"
              >生成凭证</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #actions="{ row }">
          <el-button
            v-if="row.direction==='in' && row.certify_status!=='certified'"
            link type="warning"
            @click="run(() => financeApi.certifyInvoice(Number(row.id)), '已认证')"
          >认证</el-button>
          <el-button
            v-if="!row.voucher_id && !row.voucher_no"
            link type="primary"
            @click="run(() => financeApi.postInvoiceVoucher(Number(row.id)), '凭证已生成')"
          >生成凭证</el-button>
        </template>
      </TableOrCards>
        </template>
      </ListPageLayout>
    </template>

    <template v-if="section === 'tax-filing'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
      <el-alert
        class="mb"
        type="warning"
        :closable="false"
        title="本页为增值税申报辅助底稿，非税局认证开票/申报软件。请导出后人工登录电子税务局填报。"
      />
      <el-card class="mb" header="期间与操作">
        <el-form inline size="small">
          <el-form-item label="期间"><el-date-picker v-model="taxPeriod" type="month" value-format="YYYY-MM" /></el-form-item>
          <el-radio-group v-model="booksTab" size="small" @change="loadTaxFiling">
            <el-radio-button value="vat">税表台账</el-radio-button>
            <el-radio-button value="trial">科目余额表</el-radio-button>
            <el-radio-button value="journal">序时账</el-radio-button>
          </el-radio-group>
          <el-button v-if="booksTab==='vat'" type="primary" @click="generateVat">生成税表</el-button>
          <el-button v-if="booksTab==='vat'" @click="exportVatCsv">导出 CSV</el-button>
          <el-button @click="loadTaxFiling">刷新</el-button>
        </el-form>
      </el-card>
      <template v-if="booksTab==='vat'">
        <div v-if="vatWorksheet" class="stmt-preview mb">
          <div class="stmt-group">
            <h4>工作底稿摘要</h4>
            <div class="stmt-row"><span>期间</span><b>{{ vatWorksheet.period }}</b></div>
            <div class="stmt-row"><span>纳税人</span><b>{{ vatWorksheet.taxpayer_type }}</b></div>
            <div class="stmt-row"><span>销项税</span><b>{{ money(vatWorksheet.output_tax) }}</b></div>
            <div class="stmt-row"><span>已认证进项</span><b>{{ money(vatWorksheet.input_certified) }}</b></div>
            <div class="stmt-row"><span>应纳税额</span><b>{{ money(vatWorksheet.payable_tax) }}</b></div>
          </div>
        </div>
        <div v-if="vatReconcile" class="month-preview mb">
          <span>票账核对 {{ vatReconcile.period }}：</span>
          <span>销项票 {{ money(vatReconcile.invoice_output_tax) }} / 账 {{ money(vatReconcile.voucher_output_tax) }}</span>
          <span>进项票 {{ money(vatReconcile.invoice_input_certified || vatReconcile.invoice_input_tax) }} / 账 {{ money(vatReconcile.voucher_input_tax) }}</span>
          <el-tag size="small" :type="vatReconcile.matched ? 'success' : 'danger'">{{ vatReconcile.matched ? '相符' : '有差额' }}</el-tag>
        </div>
        <JsonFallback v-if="vatWorksheet" title="税表工作底稿" :data="vatWorksheet" class="mb" />
        <JsonFallback v-if="vatReconcile" title="票账核对明细" :data="vatReconcile" class="mb" />
        <TableOrCards :data="filteredList" :loading="loading" :columns="vatPeriodCols">
          <el-table :data="filteredList" size="small">
            <el-table-column prop="period" label="期间" width="110" />
            <el-table-column prop="taxpayer_type" label="纳税人" width="100" />
            <el-table-column label="销项不含税" width="110"><template #default="{ row }">{{ money(row.output_ex_tax) }}</template></el-table-column>
            <el-table-column label="销项税" width="100"><template #default="{ row }">{{ money(row.output_tax) }}</template></el-table-column>
            <el-table-column label="已认证进项" width="110"><template #default="{ row }">{{ money(row.input_certified) }}</template></el-table-column>
            <el-table-column label="应纳税额" width="110"><template #default="{ row }">{{ money(row.payable_tax) }}</template></el-table-column>
            <el-table-column prop="status" label="状态" width="100" />
            <el-table-column prop="generated_at" label="生成时间" />
          </el-table>
        </TableOrCards>
      </template>
      <template v-else-if="booksTab==='trial'">
        <el-table v-loading="loading" :data="trialRows" size="small">
          <el-table-column prop="code" label="科目编码" width="120" />
          <el-table-column prop="name" label="科目名称" />
          <el-table-column prop="subject_type" label="类型" width="100" />
          <el-table-column label="借方" width="120"><template #default="{ row }">{{ money(row.debit) }}</template></el-table-column>
          <el-table-column label="贷方" width="120"><template #default="{ row }">{{ money(row.credit) }}</template></el-table-column>
          <el-table-column label="余额(借-贷)" width="120"><template #default="{ row }">{{ money(row.balance) }}</template></el-table-column>
        </el-table>
      </template>
      <template v-else>
        <el-table v-loading="loading" :data="journalRows" size="small">
          <el-table-column prop="biz_date" label="日期" width="110" />
          <el-table-column prop="doc_no" label="凭证号" width="140" />
          <el-table-column prop="invoice_no" label="发票号" width="120" />
          <el-table-column prop="summary" label="摘要" min-width="120" />
          <el-table-column prop="subject_code" label="科目" width="100" />
          <el-table-column prop="subject_name" label="科目名" width="120" />
          <el-table-column label="借方" width="100"><template #default="{ row }">{{ money(row.debit) }}</template></el-table-column>
          <el-table-column label="贷方" width="100"><template #default="{ row }">{{ money(row.credit) }}</template></el-table-column>
        </el-table>
      </template>
            </template>
      </ListPageLayout>
    </template>

  </FinanceSectionFrame>
</template>
