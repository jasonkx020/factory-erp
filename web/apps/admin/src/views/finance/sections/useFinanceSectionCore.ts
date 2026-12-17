import { computed, onMounted, reactive, ref, watch, type Ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { financeApi, purchaseApi, useAuthStore, getAccessToken } from '@erp/shared'
import { finErrMsg, money } from '../financeLabels'
import type { HubRow } from './hubMeta'
import { FARMER_SETTLE_SECTIONS } from './hubMeta'

export function useFinanceSectionCore(section: Ref<string>) {
  const router = useRouter()
  const auth = useAuthStore()

  const loading = ref(false)
  const list = ref<HubRow[]>([])
  const funds = ref<HubRow[]>([])
  const subjects = ref<HubRow[]>([])
  const farmers = ref<HubRow[]>([])
  const fundTab = ref<'accounts' | 'transfers'>('accounts')
  const statementPreview = ref<HubRow | null>(null)
  const monthPreview = ref<HubRow | null>(null)
  const keyword = ref('')
  const farmerPending = ref(0)
  const farmerPendingAmt = ref(0)

  const filteredList = computed(() => {
    const kw = keyword.value.trim().toLowerCase()
    if (!kw) return list.value
    return list.value.filter((row) =>
      Object.values(row).some((v) => String(v ?? '').toLowerCase().includes(kw)),
    )
  })

  const showCost = computed(() => auth.fieldVisible('cost'))
  const showProfit = computed(() => auth.fieldVisible('gross_profit'))
  const showFarmerSettle = computed(() => FARMER_SETTLE_SECTIONS.has(section.value))

  const stats = computed(() => {
    const rows = filteredList.value
    const sum = (k: string) => rows.reduce((s, r) => s + (Number(r[k]) || 0), 0)
    const countStatus = (st: string) => rows.filter((r) => String(r.status) === st).length
    const active = section.value
    if (active === 'ledger' || active === 'income-expenses') {
      const inn = rows.filter((r) => r.direction === 'in').reduce((s, r) => s + (Number(r.amount) || 0), 0)
      const out = rows.filter((r) => r.direction === 'out').reduce((s, r) => s + (Number(r.amount) || 0), 0)
      return [
        { label: '笔数', value: String(rows.length) },
        { label: '收入', value: money(inn), ok: true },
        { label: '支出', value: money(out), warn: true },
        { label: '净额', value: money(inn - out) },
      ]
    }
    if (active === 'funds' && fundTab.value === 'accounts') {
      return [
        { label: '账户数', value: String(rows.length) },
        { label: '余额合计', value: money(sum('balance')), ok: true },
        { label: '待付农户', value: String(farmerPending.value), warn: farmerPending.value > 0 },
        { label: '待付金额', value: money(farmerPendingAmt.value), warn: farmerPendingAmt.value > 0 },
      ]
    }
    if (active === 'writeoffs' || active === 'recognitions' || active === 'prepays') {
      return [
        { label: '单据', value: String(rows.length) },
        { label: '金额', value: money(sum('amount')) },
        { label: '待确认', value: String(countStatus('draft') + countStatus('open')), warn: true },
        { label: '待付农户', value: String(farmerPending.value), warn: farmerPending.value > 0 },
      ]
    }
    if (active === 'alerts') {
      return [
        { label: '预警', value: String(rows.length) },
        { label: '未处理', value: String(countStatus('open')), warn: true },
        { label: '逾期金额', value: money(sum('amount')), warn: true },
      ]
    }
    if (active === 'contract-profits') {
      return [
        { label: '记录', value: String(rows.length) },
        { label: '收入', value: money(sum('revenue')), ok: true },
        { label: '成本', value: showCost.value ? money(sum('cost')) : '***' },
        { label: '利润', value: showProfit.value ? money(sum('profit')) : '***' },
      ]
    }
    return [
      { label: '记录', value: String(rows.length) },
      {
        label: '待处理',
        value: String(
          countStatus('draft') + countStatus('pending') + countStatus('open') + countStatus('submitted'),
        ),
        warn: true,
      },
      { label: '资金账户', value: String(funds.value.length) },
      { label: '待付农户', value: String(farmerPending.value), warn: farmerPending.value > 0 },
    ]
  })

  function goFarmerSettle() {
    router.push('/purchase/hub/settlements')
  }

  const subjectForm = reactive({ code: '', name: '', subject_type: 'asset' })
  const ledgerForm = reactive({
    direction: 'in',
    amount: 100,
    account_id: 1,
    subject_id: 1,
    counterparty: '',
    category: '经营收支',
    remark: '',
  })
  const voucherForm = reactive({
    summary: '',
    debit_subject_id: 1,
    credit_subject_id: 1,
    amount: 100,
    period: new Date().toISOString().slice(0, 7),
  })
  const invoiceForm = reactive({
    direction: 'out',
    invoice_no: '',
    counterparty_name: '',
    invoice_type: 'vat_special',
    tax_rate: 0.13,
    amount_ex_tax: 1000,
    tax: 130,
    amount_inc_tax: 1130,
    amount: 1130,
    item_name: '商品',
    qty: 1,
    price: 1000,
  })
  const taxPeriod = ref(new Date().toISOString().slice(0, 7))
  const vatWorksheet = ref<HubRow | null>(null)
  const vatReconcile = ref<HubRow | null>(null)
  const booksTab = ref<'vat' | 'trial' | 'journal'>('vat')
  const trialRows = ref<HubRow[]>([])
  const journalRows = ref<HubRow[]>([])

  function syncInvoiceAmounts() {
    const ex = Number(invoiceForm.amount_ex_tax) || 0
    const rate = Number(invoiceForm.tax_rate) || 0
    const tax = Math.round(ex * rate * 100) / 100
    invoiceForm.tax = tax
    invoiceForm.amount_inc_tax = Math.round((ex + tax) * 100) / 100
    invoiceForm.amount = invoiceForm.amount_inc_tax
    if (invoiceForm.qty > 0) {
      invoiceForm.price = Math.round((ex / invoiceForm.qty) * 100) / 100
    }
  }

  async function createInvoiceWithLines() {
    syncInvoiceAmounts()
    await run(
      () =>
        financeApi.createInvoice({
          direction: invoiceForm.direction,
          invoice_no: invoiceForm.invoice_no || undefined,
          counterparty_name: invoiceForm.counterparty_name,
          invoice_type: invoiceForm.invoice_type,
          tax_rate: invoiceForm.tax_rate,
          amount_ex_tax: invoiceForm.amount_ex_tax,
          tax: invoiceForm.tax,
          amount_inc_tax: invoiceForm.amount_inc_tax,
          amount: invoiceForm.amount_inc_tax,
          lines: [
            {
              item_name: invoiceForm.item_name || '商品',
              qty: invoiceForm.qty,
              price: invoiceForm.price,
              amount_ex_tax: invoiceForm.amount_ex_tax,
              tax_rate: invoiceForm.tax_rate,
              tax: invoiceForm.tax,
              amount_inc_tax: invoiceForm.amount_inc_tax,
            },
          ],
        }),
      '发票已建',
    )
  }

  async function loadTaxFiling() {
    loading.value = true
    try {
      if (booksTab.value === 'vat') {
        const res = await financeApi.vatPeriods()
        if (res.code !== 1) return ElMessage.error(res.msg)
        list.value = ((res.data as { list?: HubRow[] })?.list) || []
        const rec = await financeApi.vatReconcile(taxPeriod.value)
        if (rec.code === 1) vatReconcile.value = (rec.data as HubRow) || null
      } else if (booksTab.value === 'trial') {
        const res = await financeApi.trialBalance(taxPeriod.value)
        if (res.code !== 1) return ElMessage.error(res.msg)
        trialRows.value = ((res.data as { list?: HubRow[] })?.list) || []
        list.value = trialRows.value
      } else {
        const res = await financeApi.journal(taxPeriod.value)
        if (res.code !== 1) return ElMessage.error(res.msg)
        journalRows.value = ((res.data as { list?: HubRow[] })?.list) || []
        list.value = journalRows.value
      }
    } finally {
      loading.value = false
    }
  }

  async function generateVat() {
    const res = await financeApi.generateVatPeriod({ period: taxPeriod.value })
    if (res.code !== 1) return ElMessage.error(finErrMsg(res.msg))
    vatWorksheet.value = (res.data as HubRow) || null
    ElMessage.success('税表已生成')
    await loadTaxFiling()
  }

  async function exportVatCsv() {
    try {
      const token = getAccessToken() || ''
      const url = `/api/v1/finance/vat-periods/export?period=${encodeURIComponent(taxPeriod.value)}`
      const r = await fetch(url, { headers: token ? { Authorization: `Bearer ${token}` } : {} })
      const text = await r.text()
      if (!r.ok) {
        ElMessage.error('导出失败')
        return
      }
      const blob = new Blob([text], { type: 'text/csv;charset=utf-8' })
      const a = document.createElement('a')
      a.href = URL.createObjectURL(blob)
      a.download = `vat_worksheet_${taxPeriod.value}.csv`
      a.click()
      URL.revokeObjectURL(a.href)
      ElMessage.success('已导出 CSV')
    } catch (e) {
      ElMessage.error(String(e))
    }
  }

  const writeoffForm = reactive({ customer_id: 1, amount: 1000, fund_account_id: 1, sales_order_id: 0 })
  const recognitionForm = reactive({ customer_id: 1, amount: 1000, fund_account_id: 1, remark: '' })
  const fxForm = reactive({ currency: 'USD', amount_fx: 1000, rate: 7.2, fund_account_id: 1 })
  const allocForm = reactive({ source_amount: 1000 })
  const alertForm = reactive({ customer_id: 1, overdue_days: 30, amount: 5000, due_date: '' })
  const reconcileForm = reactive({ fund_account_id: 1, actual_balance: 0 })
  const prepayForm = reactive({
    party_type: 'customer',
    party_id: 1,
    direction: 'in',
    amount: 1000,
    fund_account_id: 1,
  })
  const costForm = reactive({
    period: new Date().toISOString().slice(0, 7),
    product_id: 1,
    task_id: 0,
    material_cost: 0,
    labor_cost: 0,
    overhead: 0,
  })
  const returnForm = reactive({ order_id: 0, amount: 500, fund_account_id: 1 })
  const arapForm = reactive({
    party_type: 'customer',
    party_id: 1,
    amount: 100,
    direction: 'increase',
    remark: '',
  })
  const fundAccForm = reactive({ code: '', name: '', currency: 'CNY', balance: 0 })
  const fundTfForm = reactive({ from_account_id: 1, to_account_id: 2, amount: 100, remark: '' })
  const monthForm = reactive({
    year: new Date().getFullYear(),
    month: new Date().getMonth() + 1,
  })
  const mpForm = reactive({ bill_no: '', channel: 'wechat', amount: 100, order_id: 0 })

  async function loadMeta() {
    const [f, s] = await Promise.all([financeApi.fundAccounts(), financeApi.subjects()])
    funds.value = ((f.data as { list?: HubRow[] })?.list) || []
    subjects.value = ((s.data as { list?: HubRow[] })?.list) || []
    try {
      const fr = await purchaseApi.farmers()
      farmers.value = ((fr.data as { list?: HubRow[] })?.list) || []
    } catch {
      farmers.value = []
    }
    if (funds.value[0]) {
      const id = Number(funds.value[0].id)
      ledgerForm.account_id = id
      writeoffForm.fund_account_id = id
      recognitionForm.fund_account_id = id
      fxForm.fund_account_id = id
      reconcileForm.fund_account_id = id
      prepayForm.fund_account_id = id
      returnForm.fund_account_id = id
      fundTfForm.from_account_id = id
      if (funds.value[1]) fundTfForm.to_account_id = Number(funds.value[1].id)
    }
    if (subjects.value[0]) {
      const sid = Number(subjects.value[0].id)
      ledgerForm.subject_id = sid
      voucherForm.debit_subject_id = sid
      voucherForm.credit_subject_id = subjects.value[1] ? Number(subjects.value[1].id) : sid
    }
    try {
      const fs = await purchaseApi.farmerSettlements()
      const rows = ((fs.data as { list?: HubRow[] })?.list) || []
      const pending = rows.filter((r) => {
        const st = String(r.status || '')
        return st !== 'settle_paid' && st !== 'paid' && st !== 'void'
      })
      farmerPending.value = pending.length
      farmerPendingAmt.value = pending.reduce((s, r) => s + (Number(r.amount) || 0), 0)
    } catch {
      farmerPending.value = 0
      farmerPendingAmt.value = 0
    }
  }

  async function refresh() {
    loading.value = true
    try {
      let res
      const active = section.value
      switch (active) {
        case 'subjects':
          res = await financeApi.subjects()
          break
        case 'ledger':
          res = await financeApi.ledger()
          break
        case 'income-expenses':
          res = await financeApi.incomeExpenses()
          break
        case 'orders':
          res = await financeApi.orders()
          break
        case 'miniprogram':
          res = await financeApi.miniprogramBills()
          break
        case 'vouchers':
          res = await financeApi.vouchers()
          break
        case 'invoices':
          res = await financeApi.invoices()
          break
        case 'tax-filing':
          await loadTaxFiling()
          return
        case 'writeoffs':
          res = await financeApi.writeoffs()
          break
        case 'fx':
          res = await financeApi.fxSettlements()
          break
        case 'fx-query':
          res = await financeApi.fxQuery()
          break
        case 'allocations':
          res = await financeApi.allocations()
          break
        case 'alerts':
          res = await financeApi.alerts()
          break
        case 'reconciles':
          res = await financeApi.reconciles()
          break
        case 'prepays':
          res = await financeApi.prepays()
          break
        case 'cost-accountings':
          res = await financeApi.costAccountings()
          break
        case 'contract-profits':
          res = await financeApi.contractProfits()
          break
        case 'recognitions':
          res = await financeApi.recognitions()
          break
        case 'return-finances':
          res = await financeApi.returnFinances()
          break
        case 'arap':
          res = await financeApi.arapAdjusts()
          break
        case 'approvals':
          res = await financeApi.approvals()
          break
        case 'funds':
          res =
            fundTab.value === 'accounts'
              ? await financeApi.fundAccounts()
              : await financeApi.fundTransfers()
          break
        case 'statements':
          res = await financeApi.statements()
          break
        case 'cost-traces':
          res = await financeApi.costTraces()
          break
        case 'month-closes':
          res = await financeApi.monthCloses(`year=${monthForm.year}&month=${monthForm.month}`)
          break
        default:
          res = await financeApi.vouchers()
      }
      if (res && res.code !== 1) return ElMessage.error(res.msg)
      list.value = ((res?.data as { list?: HubRow[] })?.list) || []
      if (active === 'month-closes') {
        monthPreview.value = ((res?.data as { preview?: HubRow })?.preview) || null
      }
      if (active === 'funds' && fundTab.value === 'accounts') funds.value = list.value
    } finally {
      loading.value = false
    }
  }

  async function run(fn: () => Promise<{ code: number; msg: string }>, ok = '成功') {
    const res = await fn()
    if (res.code !== 1) {
      return ElMessage.error(finErrMsg(res.msg))
    }
    ElMessage.success(ok)
    await refresh()
    await loadMeta()
  }

  async function createVoucher() {
    if (voucherForm.debit_subject_id === voucherForm.credit_subject_id) {
      return ElMessage.warning('借贷须使用不同科目，不可同一科目对倒')
    }
    if (voucherForm.amount <= 0) return ElMessage.warning('金额须大于 0')
    await run(
      () =>
        financeApi.createVoucher({
          summary: voucherForm.summary,
          period: voucherForm.period,
          lines: [
            { subject_id: voucherForm.debit_subject_id, debit: voucherForm.amount, credit: 0 },
            { subject_id: voucherForm.credit_subject_id, debit: 0, credit: voucherForm.amount },
          ],
        }),
      '凭证已建',
    )
  }

  async function confirmReconcileRow(row: HubRow) {
    const diff = Math.abs(Number(row.diff ?? Number(row.actual_balance) - Number(row.book_balance)))
    let remark = String(row.remark || '')
    if (diff > 0.01) {
      try {
        const { value } = await ElMessageBox.prompt(
          `账面与实盘差额 ${money(row.diff ?? Number(row.actual_balance) - Number(row.book_balance))}，确认前须填写备注（本次不自动调余额）`,
          '对账差额说明',
          { inputValue: remark, inputPlaceholder: '差额原因', type: 'warning' },
        )
        remark = String(value || '').trim()
        if (!remark) return ElMessage.warning('对账有差额，请填写备注')
      } catch {
        return
      }
    }
    await run(() => financeApi.confirmReconcile(Number(row.id), { remark }), '已确认')
  }

  async function reopenMonthConfirm(row: HubRow) {
    try {
      await ElMessageBox.confirm(
        `反结转 ${row.year}-${row.month} 后该月可再次入账。确认？`,
        '反结转',
        { type: 'warning' },
      )
    } catch {
      return
    }
    await run(() => financeApi.reopenMonth(Number(row.id)), '已反结转')
  }

  async function generateStatements() {
    const r = await financeApi.generateStatements({})
    if (r.code !== 1) return ElMessage.error(finErrMsg(r.msg))
    statementPreview.value = r.data as HubRow
    ElMessage.success('已生成')
    await refresh()
  }

  async function closeMonthConfirm() {
    try {
      await ElMessageBox.confirm(
        `结转 ${monthForm.year}-${monthForm.month} 后，该月流水/核单/调拨/农户付款将不可入账。确认？`,
        '月度结转',
        { type: 'warning' },
      )
    } catch {
      return
    }
    await run(() => financeApi.closeMonth({ ...monthForm }), '期间已结转')
  }

  onMounted(async () => {
    await loadMeta()
    await refresh()
  })
  watch([section, fundTab], refresh)

  return {
    loading,
    list,
    funds,
    subjects,
    farmers,
    fundTab,
    statementPreview,
    monthPreview,
    keyword,
    farmerPending,
    filteredList,
    showCost,
    showProfit,
    showFarmerSettle,
    stats,
    goFarmerSettle,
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
    refresh,
    run,
    createVoucher,
    confirmReconcileRow,
    reopenMonthConfirm,
    generateStatements,
    closeMonthConfirm,
  }
}