import fs from 'fs'
import path from 'path'

const repoRoot = path.resolve(import.meta.dirname, '../../../..')
const text = fs.readFileSync(
  path.join(repoRoot, 'web/apps/admin/src/views/finance/FinanceHubView.vue'),
  'utf8',
)

function extractTopLevelSections() {
  const re = /<template v-(?:if|else-if)="active [^"]+">/g
  const blocks = {}
  let m
  while ((m = re.exec(text)) !== null) {
    const openTag = m[0]
    const start = m.index
    let depth = 1
    let i = start + openTag.length
    while (i < text.length) {
      const nextOpen = text.indexOf('<template', i)
      const nextClose = text.indexOf('</template>', i)
      if (nextClose === -1) break
      if (nextOpen !== -1 && nextOpen < nextClose) {
        depth++
        i = nextOpen + 9
        continue
      }
      depth--
      i = nextClose + '</template>'.length
      if (depth === 0) {
        const chunk = text.slice(start, i)
        const keyMatch =
          openTag.match(/active === '([^']+)'(?: \|\| active === '([^']+)')?/) ||
          openTag.match(/active==='([^']+)'/)
        if (keyMatch) {
          blocks[keyMatch[1]] = chunk
          if (keyMatch[2]) blocks[keyMatch[2]] = chunk
        }
        re.lastIndex = i
        break
      }
    }
  }
  return blocks
}

function transformChunk(chunk) {
  let s = chunk
  s = s.replace(/active ===/g, 'section ===')
  s = s.replace(/active==/g, 'section==')
  s = s.replace(
    /:columns="fundCols"/g,
    ':columns="fundTab === \'accounts\' ? fundAccountCols : fundTransferCols"',
  )
  return s.replace(/<template v-else-if="/g, '<template v-if="')
}

const blocks = extractTopLevelSections()
console.log('extracted', Object.keys(blocks).sort().join(', '))

const groups = {
  LedgerSection: ['subjects', 'ledger', 'income-expenses'],
  DocsSection: ['vouchers', 'invoices', 'tax-filing'],
  SettlementSection: [
    'writeoffs',
    'recognitions',
    'fx',
    'allocations',
    'alerts',
    'reconciles',
    'prepays',
  ],
  CostSection: ['cost-accountings', 'contract-profits', 'return-finances', 'arap'],
  OpsSection: ['approvals', 'funds', 'statements', 'cost-traces', 'month-closes'],
  OrdersSection: ['orders', 'miniprogram'],
}

const colSets = {
  LedgerSection: '{ subjectCols, ledgerCols, incomeExpenseCols }',
  DocsSection: '{ voucherCols, invoiceCols, vatPeriodCols }',
  SettlementSection:
    '{ writeoffCols, recognitionCols, fxCols, allocCols, alertCols, reconcileCols, prepayCols }',
  CostSection: '{ costCols, contractProfitCols, returnCols, arapCols }',
  OpsSection:
    '{ approvalCols, fundAccountCols, fundTransferCols, statementCols, costTraceCols, monthCloseCols }',
  OrdersSection: '{ orderCols, mpCols }',
}

const scriptCommon = (colsImports) => `import { toRef } from 'vue'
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
import ${colsImports} from './financeMobileCols'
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
`

function wrapSection(chunk) {
  const c = transformChunk(chunk)
  if (c.includes("'tax-filing'") || c.includes('booksTab')) {
    return c.replace(
      /<template v-if="section === 'tax-filing'">/,
      `<template v-if="section === 'tax-filing'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>`,
    ).replace(/(<\/template>\s*)$/, `        </template>
      </ListPageLayout>
    $1`)
  }
  if (!c.includes('<TableOrCards')) {
    return c
  }
  const m = c.match(/^(\s*<template v-if="section === '[^']+'">)([\s\S]*)(<\/template>\s*)$/)
  if (!m) return c
  const [, open, inner, close] = m
  return `${open}
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-input v-model="keyword" clearable placeholder="筛选单号 / 名称 / 状态" style="width:220px" />
            <el-button v-if="showFarmerSettle" type="warning" plain @click="goFarmerSettle">待付农户 {{ farmerPending }}</el-button>
            <el-button @click="refresh">刷新</el-button>
          </FilterBar>
        </template>
        <template #default>
${inner.trim()}
        </template>
      </ListPageLayout>
    ${close.trim()}`
}

const outDir = path.join(repoRoot, 'web/apps/admin/src/views/finance/sections')
const usedChunks = new Set()

for (const [file, secs] of Object.entries(groups)) {
  let inner = ''
  for (const sec of secs) {
    const block = blocks[sec]
    if (!block) {
      console.warn('missing', sec)
      continue
    }
    const id = block.slice(0, 80)
    if (usedChunks.has(id)) continue
    usedChunks.add(id)
    inner += `\n    ${wrapSection(block)}\n`
  }

  const vue = `<script setup lang="ts">
${scriptCommon(colSets[file])}
</script>

<template>
  <FinanceSectionFrame
    v-model:keyword="keyword"
    :loading="loading"
    :stats="stats"
    :show-farmer-settle="showFarmerSettle"
    :farmer-pending="farmerPending"
  >
${inner}
  </FinanceSectionFrame>
</template>
`
  fs.writeFileSync(path.join(outDir, `${file}.vue`), vue)
  console.log('wrote', file)
}