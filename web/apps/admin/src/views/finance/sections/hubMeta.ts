export type HubRow = Record<string, unknown>

export const FINANCE_TITLE_MAP: Record<string, string> = {
  subjects: '账目管理',
  ledger: '交易流水账',
  'income-expenses': '收入支出明细',
  orders: '订单管理',
  miniprogram: '小程序管理',
  vouchers: '凭证管理',
  invoices: '发票管理',
  'tax-filing': '税务申报',
  writeoffs: '收款核单',
  fx: '外币结汇',
  'fx-query': '结汇查询',
  allocations: '分摊撤销',
  alerts: '收款预警',
  reconciles: '出纳对账',
  prepays: '预收预付管理',
  'cost-accountings': '成本核算',
  'contract-profits': '合同利润',
  recognitions: '销售认款',
  'return-finances': '销售退货退单',
  arap: '往来调整单',
  approvals: '财务审批',
  funds: '资金管理',
  statements: '财务报表',
  'cost-traces': '成本明细溯源表',
  'month-closes': '月度结转',
}

export const ROLE_LANES_HINT =
  '出纳日常：资金管理 · 流水 · 收款核单  |  会计月末：科目 · 凭证 · 月结 · 报表'

export const LEDGER_SECTIONS = new Set(['subjects', 'ledger', 'income-expenses'])
export const DOCS_SECTIONS = new Set(['vouchers', 'invoices', 'tax-filing'])
export const SETTLEMENT_SECTIONS = new Set([
  'writeoffs',
  'recognitions',
  'fx',
  'fx-query',
  'allocations',
  'alerts',
  'reconciles',
  'prepays',
])
export const COST_SECTIONS = new Set([
  'cost-accountings',
  'contract-profits',
  'return-finances',
  'arap',
])
export const OPS_SECTIONS = new Set([
  'approvals',
  'funds',
  'statements',
  'cost-traces',
  'month-closes',
])
export const ORDERS_SECTIONS = new Set(['orders', 'miniprogram'])

export const FARMER_SETTLE_SECTIONS = new Set(['funds', 'ledger', 'prepays', 'writeoffs'])