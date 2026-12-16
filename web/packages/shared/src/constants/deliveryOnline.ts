/**
 * 租户交付范围：默认 plan=lean 只渲染精简白名单；full 才放开大厂件。
 * lean 下不渲染隐藏项。专用页只决定路由，不绕过 plan 可见性。
 */

/** 现场业务录入仅 App；Admin 对应模块为查询/配置/补单/结算 */
export const FIELD_INPUT_APP_ONLY: Array<[string, string]> = [
  ['采购管理', '过磅收货'],
  ['采购管理', '供应商录入'],
  ['库存管理', '仓管待入库'],
]

const fieldInputAppOnlySet = new Set(FIELD_INPUT_APP_ONLY.map(([d, m]) => `${d}/${m}`))

/** 是否为「现场录入仅 App」模块（散户建档、过磅、仓管确认等） */
export function isFieldInputAppOnly(domain: string, module: string): boolean {
  return fieldInputAppOnlySet.has(`${domain}/${module}`)
}

/**
 * 小厂精简默认可见（≤35）：过磅→过站→入库→计件→发薪→基本账
 */
export const LEAN_ONLINE: Array<[string, string]> = [
  // 采购 / 过磅链
  ['采购管理', '过磅收货'],
  ['采购管理', '过磅流程编排'],
  ['采购管理', '过磅品种'],
  ['采购管理', '溯源码'],
  ['采购管理', '供应商录入'],
  ['采购管理', '农户结算'],
  ['采购管理', '来料质检'],
  ['采购管理', '采购任务管理'],
  // 生产配置 + 计件台账（现场录入在 App）
  ['生产管理', '工序定义'],
  ['生产管理', '工艺流程'],
  ['生产管理', '产线班次'],
  ['生产管理', '工序流水'],
  ['生产管理', '计件工资'],
  // 库存
  ['库存管理', '仓管待入库'],
  ['库存管理', '板码管理'],
  ['库存管理', '库存查询'],
  ['库存管理', '可用量分析'],
  ['库存管理', '出入库记录汇总'],
  // 产品
  ['产品管理', '产品档案'],
  ['产品管理', '产品单位管理'],
  // 销售精简（可卖闭环；发货扣库存须有入库来源）
  ['客户管理', '客户档案'],
  ['销售管理', '销售订单'],
  ['销售管理', '预发货管理'],
  ['销售管理', '发货审批'],
  ['销售管理', '出厂结算'],
  // 工资
  ['工资管理', '工人信息管理'],
  ['工资管理', '工资批量管理'],
  ['工资管理', '工序工资'],
  ['工资管理', '薪酬核算'],
  ['工资管理', '员工工作台账'],
  // 基本账（出纳：资金/流水/核单；会计：科目/凭证/发票/税务/月结/报表）
  ['财务管理', '资金管理'],
  ['财务管理', '交易流水账'],
  ['财务管理', '收款核单'],
  ['财务管理', '账目管理'],
  ['财务管理', '凭证管理'],
  ['财务管理', '发票管理'],
  ['财务管理', '税务申报'],
  ['财务管理', '月度结转'],
  ['财务管理', '财务报表'],
  ['系统管理', '税务档案'],
  // 人（开户必要）
  ['人事管理', '员工档案'],
  ['人事管理', '公司架构'],
  ['人事管理', '角色管理'],
  // 考勤查看（打卡流水；规则/班次/围栏可在此配置）
  ['人事管理', '考勤明细'],
  ['人事管理', '班次管理'],
  ['人事管理', '打卡范围'],
  // 看（只留一个驾驶舱）
  ['统计报表', '老板驾驶舱'],
  // 系统
  ['系统管理', '登录控制'],
  ['系统管理', '基础设置'],
  ['系统管理', '操作日志'],
  ['系统管理', '集成同步'],
]

/** full 套餐在 lean 基础上额外放开 */
export const FULL_EXTRA: Array<[string, string]> = [
  // 从 lean 再砍出的现场/人事/看板
  ['生产管理', '车间工作台'],
  ['生产管理', '工序在制'],
  ['生产管理', '质检管理'],
  ['生产管理', '生产任务单'],
  ['生产管理', '灵活派发工单'],
  ['生产管理', '图纸分发'],
  ['生产管理', '例外派岗'],
  ['人事管理', '请假管理'],
  ['人事管理', '班次管理'],
  ['人事管理', '考勤明细'],
  ['人事管理', '打卡范围'],
  ['人事管理', '考勤月度统计'],
  ['人事管理', '加班补卡统计'],
  ['人事管理', '考勤绩效汇总'],
  ['统计报表', '生产看板'],
  ['统计报表', '生产实况'],
  ['系统管理', '工单中心'],
  // 大厂件
  ['种植管理', '木薯种植管理'],
  ['种植管理', '地块档案'],
  ['种植管理', '种植合同'],
  ['种植管理', '田间作业'],
  ['种植管理', '采收计划'],
  ['财务管理', '外币结汇'],
  ['财务管理', '小程序管理'],
  ['系统管理', '自定义菜单'],
  ['系统管理', '自定义权限'],
  ['系统管理', '公式设置'],
  ['系统管理', '学堂管理'],
  ['系统管理', '知识库'],
  ['固定资产管理', '固定资产类别'],
  ['固定资产管理', '固定资产项目'],
  ['销售管理', '销售外勤'],
  ['客户管理', '客户自助'],
]

/** @deprecated 兼容旧名；请改用 isMenuVisibleForPlan */
export const ONLINE: Array<[string, string]> = [...LEAN_ONLINE, ...FULL_EXTRA]

const leanSet = new Set(LEAN_ONLINE.map(([d, m]) => `${d}/${m}`))
const fullSet = new Set([...LEAN_ONLINE, ...FULL_EXTRA].map(([d, m]) => `${d}/${m}`))

export type TenantPlan = 'lean' | 'full' | string

export function normalizeTenantPlan(plan?: string | null): 'lean' | 'full' {
  return String(plan || 'lean').toLowerCase() === 'full' ? 'full' : 'lean'
}

/**
 * lean：仅白名单；full：lean∪FULL_EXTRA。
 * 专用页路径不绕过 plan（否则 217 项几乎全开）。
 */
export function isMenuVisibleForPlan(domain: string, module: string, plan?: string | null): boolean {
  const key = `${domain}/${module}`
  const p = normalizeTenantPlan(plan)
  if (p === 'full') return fullSet.has(key)
  return leanSet.has(key)
}

/** 是否在对外交付上线范围内（兼容旧调用；默认按 lean） */
export function isDeliveryOnlineModule(domain: string, module: string, plan?: string | null): boolean {
  return isMenuVisibleForPlan(domain, module, plan)
}

export const OFFLINE_MENU_BADGE = '未上线'
