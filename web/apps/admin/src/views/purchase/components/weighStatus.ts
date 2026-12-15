/** 过磅单阶段/状态中文口径（Admin / Flutter 对齐） */
export type WeighRow = Record<string, unknown>

export const WEIGH_PHASE_LABEL: Record<string, string> = {
  pending_bind: '待确认出码',
  pending_confirm: '待确认出码',
  await_gate: '待入厂',
  await_field_settle: '待现场结清',
  field_settled_await_gate: '已结清·待入厂',
  await_warehouse: '待仓管确认',
  await_stockin: '待入库',
  await_finance: '已入仓·待结算',
  settled: '已结清',
  stocked_done: '已入库',
  returned_by_warehouse: '仓管已退回',
  returned: '仓管已退回',
}

export const WEIGH_PHASE_FILTERS = [
  { value: 'pending_bind', label: '待确认出码' },
  { value: 'await_field_settle', label: '待现场结清' },
  { value: 'field_settled_await_gate', label: '已结清·待入厂' },
  { value: 'await_gate', label: '待入厂' },
  { value: 'await_warehouse', label: '待仓管确认' },
  { value: 'await_stockin', label: '待入库' },
  { value: 'returned_by_warehouse', label: '仓管已退回' },
  { value: 'await_finance', label: '已入仓·待结算' },
  { value: 'settled', label: '已结清' },
  { value: 'stocked_done', label: '已入库' },
]

export function weighProcessPhaseOf(row: WeighRow): string {
  const phase = String(row.process_phase || '').trim()
  if (phase) return phase
  const st = String(row.status || '').toLowerCase()
  const kind = String(row.receive_kind || 'gate').toLowerCase()
  const settle = String(row.settlement_status || '').toLowerCase()
  const settleMode = String(row.settle_mode || 'after_inbound').toLowerCase()
  const paid = settle === 'settle_paid' || settle === 'paid'
  if (st === 'weighed') {
    if (kind === 'stockin') return 'await_warehouse'
    if (settleMode === 'field_first') return paid ? 'field_settled_await_gate' : 'await_field_settle'
    return 'await_gate'
  }
  if (st === 'returned') return 'returned_by_warehouse'
  if (st === 'gate_accepted') return 'await_stockin'
  if (st === 'stocked' || st === 'posted') {
    if (kind === 'gate') return paid ? 'settled' : 'await_finance'
    return 'stocked_done'
  }
  if (['pending_confirm', 'draft', 'qc_pass', 'qc_pending'].includes(st)) return 'pending_bind'
  return st
}

export function weighTicketStatusLabel(row: WeighRow): string {
  const phase = weighProcessPhaseOf(row)
  if (WEIGH_PHASE_LABEL[phase]) return WEIGH_PHASE_LABEL[phase]
  const st = String(row.status || '').toLowerCase()
  const kind = String(row.receive_kind || 'gate').toLowerCase()
  const settleMode = String(row.settle_mode || '').toLowerCase()
  const settle = String(row.settlement_status || '').toLowerCase()
  const paid = settle === 'settle_paid' || settle === 'paid'
  if (st === 'draft') return '草稿'
  if (st === 'qc_pending') return '待质检'
  if (st === 'qc_pass') return '质检合格'
  if (st === 'qc_fail') return '质检不合格'
  if (st === 'pending_confirm') return '待确认出码'
  if (st === 'weighed') {
    if (kind === 'stockin') return '待仓管确认'
    if (settleMode === 'field_first') return paid ? '已结清·待入厂' : '待现场结清'
    return '待入厂'
  }
  if (st === 'gate_accepted') return '待入库'
  if (st === 'returned') return '仓管已退回'
  if (st === 'stocked') return kind === 'gate' ? (paid ? '已结清' : '已入仓·待结算') : '已入库'
  if (st === 'posted') return '已过账'
  return st || '-'
}

export function canConfirmWeigh(row: WeighRow): boolean {
  const st = String(row.status || '').toLowerCase()
  return ['pending_confirm', 'draft', 'qc_pass'].includes(st)
}

export function canRepushWeigh(row: WeighRow): boolean {
  const st = String(row.status || '').toLowerCase()
  const phase = weighProcessPhaseOf(row)
  return st === 'returned' || phase === 'returned_by_warehouse'
}

export function canGotoSettlement(row: WeighRow): boolean {
  const phase = weighProcessPhaseOf(row)
  if (phase === 'await_finance' || phase === 'settled') return true
  const settle = String(row.settlement_status || '').toLowerCase()
  return !!row.settlement_id || settle === 'settle_pending' || settle === 'open' || settle === 'settle_paid'
}

export function settlementStatusShort(row: WeighRow): string {
  const st = String(row.settlement_status || '').toLowerCase()
  if (st === 'settle_paid' || st === 'paid') return '已支付'
  if (st === 'settle_pending' || st === 'open' || st === 'pending') return '待支付'
  if (!st) return '-'
  return st
}
