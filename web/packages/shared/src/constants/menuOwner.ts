/** Admin 侧栏模块归属：与 internal/apigen/owner.go、isMesPath 对齐 */

export const MES_MENU_BADGE = 'MES'
export const ERP_MENU_BADGE = 'ERP'

export const ERP_CAPABILITY_LABEL = '经营 · ERP'
export const MES_CAPABILITY_LABEL = '现场 · MES'

/** 走 mes-api 的菜单模块名（跨业务域） */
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
  '计件工资',
  '计件领料表',
  '退库未用完还仓',
  '质检管理',
  '返修单',
  '废料管理',
  '过磅收货',
  '过磅品种',
  '过磅流程编排',
  '溯源批号',
  '原料溯源',
  '箱码管理',
  '地磅台账',
  '车间盘点',
  '集成同步',
])

/** 工作台「现场 · MES」快捷入口 */
export const MES_HOME_SHORTCUTS: { domain: string; module: string; title: string; desc: string }[] = [
  { domain: '采购管理', module: '过磅收货', title: '过磅收货', desc: '农户过磅与入厂' },
  { domain: '生产管理', module: '工序定义', title: '工序与工艺', desc: '工序、工艺、班次配置' },
  { domain: '生产管理', module: '工序流水', title: '工序流水', desc: '过站与计件台账' },
  { domain: '库存管理', module: '箱码管理', title: '箱码管理', desc: '板码在制与追溯' },
  { domain: '系统管理', module: '集成同步', title: '集成同步', desc: 'MES→ERP 投递与对账' },
]

/** 工作台「经营 · ERP」快捷入口 */
export const ERP_HOME_SHORTCUTS: { domain: string; module: string; title: string; desc: string }[] = [
  { domain: '销售管理', module: '销售订单', title: '销售订单', desc: '订单与发货结算' },
  { domain: '采购管理', module: '农户结算', title: '农户结算', desc: '收购结算与支付' },
  { domain: '生产管理', module: '生产任务单', title: '生产任务', desc: '计划侧任务与图纸' },
  { domain: '财务管理', module: '凭证管理', title: '财务凭证', desc: '账务与收付款' },
  { domain: '审批管理', module: '任务管理', title: '审批待办', desc: '单据与费用审批' },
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
