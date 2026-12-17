import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import {
  finDirLabel,
  finPartyLabel,
  finStatusLabel,
  finSubjectTypeLabel,
  money,
} from '../financeLabels'

const statusCol = (prop = 'status'): MobileCardColumn => ({
  prop,
  label: '状态',
  format: (v) => finStatusLabel(v),
})
const moneyCol = (prop: string, label: string): MobileCardColumn => ({
  prop,
  label,
  format: (v) => money(v),
})

export const subjectCols: MobileCardColumn[] = [
  { prop: 'code', label: '编码', primary: true },
  { prop: 'name', label: '名称' },
  { prop: 'subject_type', label: '类型', format: (v) => finSubjectTypeLabel(v) },
  statusCol(),
]
export const ledgerCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'direction', label: '方向', format: (v) => finDirLabel(v) },
  moneyCol('amount', '金额'),
  { prop: 'account_name', label: '账户' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'counterparty', label: '对方' },
  { prop: 'remark', label: '备注' },
]
export const incomeExpenseCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '流水号', primary: true },
  { prop: 'category', label: '类别' },
  { prop: 'direction', label: '方向', format: (v) => finDirLabel(v) },
  moneyCol('amount', '金额'),
  { prop: 'biz_date', label: '日期' },
  { prop: 'counterparty', label: '对方' },
]
export const orderCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'customer_name', label: '客户' },
  statusCol(),
  moneyCol('total_amount', '金额'),
  moneyCol('received_amount', '已收'),
  { prop: 'created_at', label: '创建时间' },
]
export const mpCols: MobileCardColumn[] = [
  { prop: 'bill_no', label: '账单号', primary: true },
  { prop: 'channel', label: '渠道' },
  moneyCol('amount', '金额'),
  statusCol(),
  { prop: 'paid_at', label: '支付/对账时间' },
]
export const voucherCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '凭证号', primary: true },
  { prop: 'period', label: '期间' },
  { prop: 'biz_date', label: '日期' },
  { prop: 'summary', label: '摘要' },
  { prop: 'invoice_no', label: '发票号' },
  statusCol(),
]
export const invoiceCols: MobileCardColumn[] = [
  { prop: 'invoice_no', label: '票号', primary: true },
  { prop: 'direction', label: '方向', format: (v) => finDirLabel(v) },
  { prop: 'counterparty_name', label: '对方' },
  moneyCol('amount_ex_tax', '不含税'),
  moneyCol('tax', '税额'),
  moneyCol('amount_inc_tax', '价税合计'),
  { prop: 'certify_status', label: '认证' },
  { prop: 'voucher_no', label: '凭证' },
  statusCol(),
]
export const vatPeriodCols: MobileCardColumn[] = [
  { prop: 'period', label: '期间', primary: true },
  { prop: 'taxpayer_type', label: '纳税人' },
  moneyCol('output_tax', '销项税'),
  moneyCol('input_certified', '已认证进项'),
  moneyCol('payable_tax', '应纳税额'),
  statusCol(),
]
export const writeoffCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'customer_name', label: '客户' },
  moneyCol('amount', '金额'),
  { prop: 'account_name', label: '账户' },
  statusCol(),
]
export const recognitionCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'customer_name', label: '客户' },
  moneyCol('amount', '金额'),
  { prop: 'account_name', label: '账户' },
  statusCol(),
]
export const fxCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'currency', label: '币种' },
  moneyCol('amount_fx', '外币'),
  { prop: 'rate', label: '汇率' },
  moneyCol('amount_local', '本币'),
  statusCol(),
]
export const allocCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  moneyCol('source_amount', '金额'),
  statusCol(),
]
export const alertCols: MobileCardColumn[] = [
  { prop: 'customer_name', label: '客户', primary: true },
  { prop: 'overdue_days', label: '逾期天' },
  moneyCol('amount', '金额'),
  statusCol(),
]
export const reconcileCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'account_name', label: '账户' },
  moneyCol('book_balance', '账面'),
  moneyCol('actual_balance', '实盘'),
  moneyCol('diff', '差额'),
  statusCol(),
]
export const prepayCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'party_type', label: '类型', format: (v) => finPartyLabel(v) },
  { prop: 'party_name', label: '对方' },
  moneyCol('amount', '金额'),
  moneyCol('balance', '余额'),
  statusCol(),
]
export const costCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'period', label: '期间' },
  { prop: 'product_name', label: '产品' },
  moneyCol('material_cost', '物料'),
  moneyCol('labor_cost', '人工'),
  moneyCol('overhead', '制造'),
  moneyCol('total_cost', '合计'),
  statusCol(),
]
export const contractProfitCols: MobileCardColumn[] = [
  { prop: 'contract_no', label: '合同', primary: true },
  { prop: 'customer_name', label: '客户' },
  moneyCol('revenue', '收入'),
  moneyCol('cost', '成本'),
  moneyCol('profit', '利润'),
  { prop: 'period', label: '期间' },
]
export const returnCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'order_no', label: '订单' },
  moneyCol('amount', '金额'),
  { prop: 'account_name', label: '账户' },
  statusCol(),
]
export const arapCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'party_type', label: '类型', format: (v) => finPartyLabel(v) },
  { prop: 'party_name', label: '对方' },
  moneyCol('amount', '金额'),
  { prop: 'direction', label: '方向', format: (v) => finDirLabel(v) },
  statusCol(),
]
export const approvalCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'source', label: '来源', format: (v) => (String(v) === 'approval_item' ? '审批单' : '凭证') },
  { prop: 'biz_type', label: '类型' },
  { prop: 'title', label: '摘要' },
  statusCol(),
]
export const fundAccountCols: MobileCardColumn[] = [
  { prop: 'code', label: '编码', primary: true },
  { prop: 'name', label: '名称' },
  { prop: 'currency', label: '币种' },
  moneyCol('balance', '余额'),
  statusCol(),
]
export const fundTransferCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'from_account_name', label: '转出' },
  { prop: 'to_account_name', label: '转入' },
  moneyCol('amount', '金额'),
  statusCol(),
]
export const statementCols: MobileCardColumn[] = [
  { prop: 'code', label: '报表', primary: true },
  { prop: 'period', label: '期间' },
  { prop: 'title', label: '标题' },
  { prop: 'generated_at', label: '生成时间' },
]
export const costTraceCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '成本单', primary: true },
  { prop: 'period', label: '期间' },
  { prop: 'source_type', label: '来源类型' },
  { prop: 'source_id', label: '来源ID' },
  moneyCol('amount', '金额'),
]
export const monthCloseCols: MobileCardColumn[] = [
  { prop: 'year', label: '年', primary: true },
  { prop: 'month', label: '月' },
  statusCol(),
  { prop: 'closed_at', label: '结转时间' },
]