/** Admin 侧栏能力分区（现场 / 经营）；单端口 combined 下 API 均走同一 /api。 */

export const MES_MENU_BADGE = 'MES'
export const ERP_MENU_BADGE = 'ERP'

export const ERP_CAPABILITY_LABEL = '经营 · ERP'
export const MES_CAPABILITY_LABEL = '现场 · MES'

/** 侧栏「现场 · MES」能力分区的模块名（非独立端口） */
export const MENU_OWNER_MES = new Set<string>([
  '工序定义',
  '工艺流程',
  '产线班次',
  '例外派岗',
  '灵活派发工单',
  '车间工作台',
  '工序在制',
  '溯源生产',
  '工序流水',
  '领料台账',
  '产量日结',
  '计件领料表',
  '退库未用完还仓',
  '质检管理',
  '返修单',
  '废料管理',
  '过磅收货',
  '过磅品种',
  '过磅流程编排',
  '溯源码',
  '原料溯源',
  '板码管理',
  '地磅台账',
  '车间盘点',
  '集成同步',
])

/** 工作台「现场 · MES」快捷入口（小厂闭环） */
export const MES_HOME_SHORTCUTS: { domain: string; module: string; title: string; desc: string }[] = [
  { domain: '采购管理', module: '过磅收货', title: '过磅收货', desc: '农户过磅与入厂' },
  { domain: '生产管理', module: '工序定义', title: '工序与工艺', desc: '工序、工艺、班次配置' },
  { domain: '生产管理', module: '工序流水', title: '工序流水', desc: '过站与计件台账' },
  { domain: '库存管理', module: '仓管待入库', title: '待入库', desc: '仓管确认入库' },
  { domain: '库存管理', module: '板码管理', title: '板码管理', desc: '板码在制与追溯' },
  { domain: '系统管理', module: '集成同步', title: '集成同步', desc: '计件事实同步发薪' },
]

/** 工作台「经营 · ERP」快捷入口（小厂：结算/发薪/基本账，无销售审批） */
export const ERP_HOME_SHORTCUTS: { domain: string; module: string; title: string; desc: string }[] = [
  { domain: '采购管理', module: '农户结算', title: '农户结算', desc: '收购结算与支付' },
  { domain: '工资管理', module: '工资批量管理', title: '工资批量', desc: '日/月工资单' },
  { domain: '工资管理', module: '工序工资', title: '工序工价', desc: '计件单价配置' },
  { domain: '财务管理', module: '凭证管理', title: '财务凭证', desc: '基本账凭证' },
  { domain: '财务管理', module: '收款核单', title: '收款核单', desc: '核销与认款' },
  { domain: '人事管理', module: '员工档案', title: '员工档案', desc: '开户与档案' },
]

export type MenuOwner = 'erp' | 'mes'
export type CapabilityMode = 'all' | 'erp' | 'mes'

export function moduleOwner(_domain: string, module: string): MenuOwner {
  return MENU_OWNER_MES.has(module) ? 'mes' : 'erp'
}

export function moduleOwnerBadge(domain: string, module: string): string {
  return moduleOwner(domain, module) === 'mes' ? MES_MENU_BADGE : ERP_MENU_BADGE
}

export function capabilityLabel(owner: MenuOwner | CapabilityMode): string {
  if (owner === 'mes') return MES_CAPABILITY_LABEL
  if (owner === 'erp') return ERP_CAPABILITY_LABEL
  return '全部能力'
}

export function filterModulesByOwner(modules: string[], mode: CapabilityMode): string[] {
  if (mode === 'all') return modules
  return modules.filter((m) => moduleOwner('', m) === mode)
}

export function domainHasOwner(modules: string[], mode: CapabilityMode): boolean {
  if (mode === 'all') return modules.length > 0
  return modules.some((m) => moduleOwner('', m) === mode)
}
