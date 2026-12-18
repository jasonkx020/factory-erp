export const PRODUCTION_TITLE_MAP: Record<string, string> = {
  processes: '工序定义',
  'process-mgmt': '工序定义',
  routings: '工艺流程',
  shifts: '产线班次',
  tasks: '生产任务单',
  'multi-products': '一单多商品',
  dispatches: '例外派岗',
  flex: '灵活派发工单',
  reports: '工序流水',
  'process-reports': '工序流水',
  piecework: '产量日结',
  issues: '领料台账',
  'piece-issue': '计件领料表',
  boms: '自动BOM',
  mrp: 'MRP物料分析',
  requisitions: '联动式领料',
  workbench: '车间工作台',
  'process-wip': '工序在制',
  'trace-production': '溯源生产',
  'process-yield': '工序扣损',
  outsources: '委外加工',
  consignments: '受托加工',
  'cost-hide': '成本隐藏',
  progress: '进度跟踪',
  merges: '多单整合',
  drawings: '图纸分发',
  qc: '质检管理',
  reworks: '返修单',
  scraps: '废料管理',
  'process-returns': '退库（未用完还仓）',
}

export const SHOP_FLOOR_SECTIONS = new Set([
  'shifts',
  'tasks',
  'multi-products',
  'dispatches',
  'flex',
  'reports',
  'process-reports',
  'piecework',
  'issues',
  'workbench',
  'process-wip',
  'trace-production',
])

export const MASTER_DATA_SECTIONS = new Set(['processes', 'process-mgmt'])

export const MATERIALS_SECTIONS = new Set(['boms', 'mrp', 'requisitions'])

export const QUALITY_SECTIONS = new Set(['qc', 'reworks', 'scraps', 'process-returns'])

export const OUTSOURCE_SECTIONS = new Set(['outsources', 'consignments'])

export const MISC_SECTIONS = new Set([
  'progress',
  'merges',
  'drawings',
  'process-yield',
  'cost-hide',
])

export const CUSTOM_HEAD_SECTIONS = new Set([
  'shifts',
  'tasks',
  'dispatches',
  'flex',
  'workbench',
  'process-wip',
  'trace-production',
  'reports',
  'process-reports',
  'piecework',
  'issues',
])

export const DEFAULT_HUB_HINT =
  '管理端：配置、查询、结算与例外补单。日常过站/过磅请在 Flutter App 完成。'

export type HubRow = Record<string, unknown>