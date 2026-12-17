export const INVENTORY_TITLE_MAP: Record<string, string> = {
  balances: '库存查询',
  inbound: '仓管待入库',
  ledger: '地磅台账',
  shortage: '亏料预警',
  excess: '过量预警',
  'inbound-qc': '入库质检',
  stocktakes: '仓库盘点',
  'workshop-stocktakes': '车间盘点',
  'stocktake-records': '仓库盘点记录',
  peels: '销售退皮',
  transfers: '物料调拨耗用',
  assemble: '商品调价组装拆分',
  'to-payable': '物料转应付',
  'in-transits': '在途量统计',
  reservations: '待用量统计',
  availability: '可用量分析',
  openings: '期初入库',
  'stock-txns': '出入库记录汇总',
  'purchase-returns': '采购退货',
}

export const QUERY_SECTIONS = new Set([
  'balances',
  'availability',
  'stock-txns',
  'in-transits',
  'reservations',
])

export const STOCKTAKE_SECTIONS = new Set([
  'stocktakes',
  'workshop-stocktakes',
  'stocktake-records',
])

export const MOVEMENT_SECTIONS = new Set(['transfers', 'peels', 'assemble', 'openings'])

export const QC_ALERT_SECTIONS = new Set(['shortage', 'excess', 'inbound-qc'])

export const PAYABLE_SECTIONS = new Set(['to-payable', 'purchase-returns'])

export const DEFAULT_HUB_HINT =
  '管理端：结存查询、盘点调拨、预警质检与物料转应付。日常收货过磅请在 App / 仓管待入库完成。'

export type HubRow = Record<string, unknown>