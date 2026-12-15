export const FIN_STATUS: Record<string, string> = {
  draft: '草稿',
  submitted: '已提交',
  pending: '待审',
  approved: '已审批',
  rejected: '已驳回',
  posted: '已过账',
  confirmed: '已确认',
  open: '未结',
  closed: '已结转',
  active: '启用',
  unpaid: '未付',
  reconciled: '已对账',
  revoked: '已撤销',
  calculated: '已核算',
  handled: '已处理',
}

export const FIN_STATUS_TYPE: Record<string, 'success' | 'warning' | 'info' | 'danger' | 'primary'> = {
  draft: 'info',
  submitted: 'warning',
  pending: 'warning',
  approved: 'success',
  rejected: 'danger',
  posted: 'success',
  confirmed: 'success',
  open: 'warning',
  closed: 'success',
  active: 'success',
  unpaid: 'warning',
  reconciled: 'success',
  revoked: 'info',
  calculated: 'success',
  handled: 'success',
}

export const FIN_DIRECTION: Record<string, string> = {
  in: '收入',
  out: '支出',
  increase: '调增',
  decrease: '调减',
}

export const FIN_SUBJECT_TYPE: Record<string, string> = {
  asset: '资产',
  liability: '负债',
  equity: '权益',
  income: '收入',
  expense: '费用',
}

export const FIN_PARTY_TYPE: Record<string, string> = {
  customer: '客户',
  supplier: '供应商',
  farmer: '农户',
}

export const FIN_INVOICE_DIR: Record<string, string> = {
  out: '销项',
  in: '进项',
}

export const FIN_HINT: Record<string, string> = {
  subjects: '【会计】维护现金、银行、应收应付等科目，供凭证选用。',
  ledger: '【出纳】登记资金进出并同步账户余额；业务确认也会自动写流水。已月结期间不可登记。登记后同步生成已过账简易凭证。',
  'income-expenses': '由流水自动生成的收支明细，只读查询。',
  orders: '财务视角销售订单（只读）。收款请到收款核单。',
  miniprogram: '小程序账单（本厂日常少用）。',
  vouchers: '【会计】手工凭证须借贷平衡后审批、过账（过账不另写流水）。业务入账（核销/农户付款/预收预付/退货/调拨等）会自动生成已过账简易凭证，列表可见「自动」标签。',
  invoices: '【会计】进销项发票登记（可含明细）。一般纳税人进项先认证再生成拆税凭证；小规模销项按征收率过账，进项通常不抵扣。开票确认收入+税，收款核单只动货币/应收。',
  'tax-filing': '【会计】增值税台账与申报工作底稿（辅助填报电子税务局，非税局认证开票软件）。可生成期间税表、导出 CSV、票账核对；另含科目余额表/序时账。',
  writeoffs: '【出纳】客户回款核销到订单；确认后入资金账户，并自动生成已过账简易凭证。',
  fx: '外币结汇（本厂日常少用）。',
  'fx-query': '已确认结汇查询。',
  allocations: '制造费用分摊；撤销生成反向记录。',
  alerts: '客户逾期收款跟进。差额处理须填备注。',
  reconciles: '出纳账面与实盘核对，差额须填备注后确认。',
  prepays: '预收客户或预付供应商/农户；登记即入账并自动生成简易凭证。',
  'cost-accountings': '按期间汇总农户货款与计件日结，生成成本单。',
  'contract-profits': '按合同或期间出厂汇总收入与成本，禁止全厂塞进一张单。',
  recognitions: '销售认款。若该客户本期已有核单入账，认款不再重复加余额（避免双计）；未核销时才会写流水与自动凭证。',
  'return-finances': '销售退货退款；确认后从资金账户扣出，并自动生成简易凭证。',
  arap: '往来应收应付调整，过账不动现金。',
  approvals: '待审凭证与审批单；按来源分别批准，避免串单。',
  funds: '【出纳】现金/银行账户与内部调拨。调拨过账双边入流水并各生成简易凭证。',
  statements: '数据来源：已过账凭证（含业务自动凭证）。无凭证时回退流水汇总。',
  'cost-traces': '成本核算来源明细（农户货款/计件/领料）。',
  'month-closes': '【会计】结转后该月禁止流水、核单、调拨、农户付款。结转前可查看本期自动凭证/流水/未付物料应付汇总，以及未认证进项/未生成凭证发票预警（不强制阻断）。',
}

export function finStatusLabel(v: unknown) {
  const s = String(v || '')
  return FIN_STATUS[s] || s || '-'
}

export function finStatusType(v: unknown) {
  return FIN_STATUS_TYPE[String(v || '')] || 'info'
}

export function finDirLabel(v: unknown) {
  const s = String(v || '')
  return FIN_DIRECTION[s] || FIN_INVOICE_DIR[s] || s || '-'
}

export function money(v: unknown) {
  const n = Number(v)
  if (!Number.isFinite(n)) return '-'
  return n.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

export function finPartyLabel(v: unknown) {
  const s = String(v || '')
  return FIN_PARTY_TYPE[s] || s || '-'
}

export function finSubjectTypeLabel(v: unknown) {
  const s = String(v || '')
  return FIN_SUBJECT_TYPE[s] || s || '-'
}

export const FIN_ERR: Record<string, string> = {
  PERIOD_CLOSED: '该期间已月结，不可入账',
  FUND_ACCOUNT_REQUIRED: '请选择资金账户',
  VOUCHER_LINE_BOTH_SIDES: '同一分录不能同时填借贷',
  VOUCHER_SAME_SUBJECT: '借贷须使用不同科目，不可同一科目对倒',
  VOUCHER_UNBALANCED: '凭证借贷不平衡',
  VOUCHER_EMPTY: '凭证没有分录',
  RECONCILE_DIFF_REMARK_REQUIRED: '对账有差额，请填写备注',
  UNKNOWN_APPROVAL_SOURCE: '审批来源无效，请刷新后重试',
  INVALID_TRANSFER: '调拨账户无效',
  WRITEOFF_OVER_AMOUNT: '核销金额超出单据',
  WRITEOFF_LINE_EXCEEDS: '核销行金额超出',
}

export function finErrMsg(msg: string) {
  if (FIN_ERR[msg]) return FIN_ERR[msg]
  if (msg.startsWith('DB_ERROR')) return '保存失败，请稍后重试'
  return msg || '操作失败'
}
