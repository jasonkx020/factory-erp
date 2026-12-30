/** 左侧二/三级菜单分组：title=二级，modules=三级；未列入分组的模块归入「其他」 */
export type MenuGroup = { title: string; modules: string[] }

/** lean 信息架构五组：工作台顶部分组，把多域收成入厂→生产→库存→销售→人财 */
export type LeanIAGroup = { title: string; domains: string[]; hint: string }

export const LEAN_IA_GROUPS: LeanIAGroup[] = [
  { title: '原料入厂', domains: ['采购管理'], hint: '过磅 · 溯源 · 农户结算' },
  { title: '生产过站', domains: ['生产管理'], hint: '工艺 · 在制 · 领料 · 日结' },
  { title: '库存成品', domains: ['库存管理', '产品管理'], hint: '板码 · 结存 · 可售' },
  { title: '销售出货', domains: ['销售管理'], hint: '客户 · 跟进商机 · 订单发货' },
  { title: '人财看数', domains: ['工资管理', '财务管理', '人事管理', '统计报表', '系统管理'], hint: '发薪 · 账务 · 驾驶舱' },
]

/** lean 侧栏精简分组（仅覆盖 LEAN_ONLINE 模块） */
export const LEAN_MENU_GROUPS: Record<string, MenuGroup[]> = {
  采购管理: [
    { title: '过磅入厂', modules: ['过磅收货', '过磅品种', '过磅流程编排', '溯源码', '来料质检'] },
    { title: '任务与结算', modules: ['采购任务管理', '供应商录入', '农户结算'] },
  ],
  生产管理: [
    { title: '工艺配置', modules: ['工序定义', '工艺流程', '产线班次'] },
    { title: '现场台账', modules: ['工序在制', '溯源生产', '领料台账', '工序流水', '产量日结'] },
  ],
  库存管理: [
    { title: '现场库存', modules: ['仓管待入库', '板码管理'] },
    { title: '结存可售', modules: ['库存查询', '可用量分析', '出入库记录汇总'] },
  ],
  产品管理: [
    { title: '产品主数据', modules: ['产品档案', '产品单位管理'] },
  ],
  销售管理: [
    { title: '客户', modules: ['客户档案', '导入客户', '资源分配', '保护机制', '释放机制', '线索锁定', '线索隐藏'] },
    { title: '跟进商机', modules: ['客户跟进', '商机管理', '任务提醒'] },
    { title: '订单发货', modules: ['销售订单', '预发货管理', '发货审批', '出厂结算'] },
  ],
  工资管理: [
    { title: '工价档案', modules: ['工人信息管理', '工序工资'] },
    { title: '核算发放', modules: ['工资批量管理', '薪酬核算', '员工工作台账'] },
  ],
  财务管理: [
    { title: '出纳日常', modules: ['资金管理', '交易流水账', '收款核单'] },
    { title: '会计月末', modules: ['账目管理', '凭证管理', '发票管理', '税务申报', '月度结转', '财务报表'] },
  ],
  人事管理: [
    { title: '组织人事', modules: ['员工档案', '公司架构', '角色管理'] },
    { title: '考勤围栏', modules: ['考勤明细', '班次管理', '打卡范围'] },
  ],
  统计报表: [
    { title: '经营看板', modules: ['老板驾驶舱'] },
  ],
  系统管理: [
    { title: '基础运维', modules: ['登录控制', '基础设置', '操作日志', '集成同步', '税务档案'] },
  ],
}

export const ERP_MENU_GROUPS: Record<string, MenuGroup[]> = {
  销售管理: [
    { title: 'ERP · 客户档案', modules: ['客户档案', '导入客户'] },
    { title: 'ERP · 跟进商机', modules: ['商机管理', '客户跟进', '任务提醒'] },
    { title: 'ERP · 线索资源', modules: ['资源分配', '保护机制', '释放机制', '线索锁定', '线索隐藏'] },
    { title: 'ERP · 订单业务', modules: ['销售订单', '自助下单', '修改订单', '订单复购', '我的订单'] },
    { title: 'ERP · 询价报价', modules: ['询价管理', '询价审批', '历史报价查询', '报价计算器', '成本预算'] },
    { title: 'ERP · 发货结算', modules: ['发货审批', '预发货管理', '出厂结算', '单据打印'] },
    { title: 'ERP · 合同与锁价', modules: ['合同管理', '销售锁价', '销售BOM', '数据排行榜'] },
  ],
  采购管理: [
    { title: 'MES · 过磅溯源', modules: ['过磅收货', '过磅品种', '过磅流程编排', '溯源码', '原料溯源'] },
    { title: '原料 · 档案与结算（后台）', modules: ['供应商录入', '农户结算'] },
    { title: 'ERP · 供应商采购', modules: ['供应商管理', '采购申请', '采购计划单', '采购入库', '来料质检', '采购退货', '采购任务管理'] },
    { title: 'ERP · 分析查询', modules: ['采购分析', '历史价格查看'] },
  ],
  种植管理: [
    { title: 'ERP · 种植总览', modules: ['木薯种植管理'] },
    { title: 'ERP · 田间管理', modules: ['地块档案', '种植合同', '田间作业', '采收计划'] },
  ],
  生产管理: [
    { title: 'MES · 工艺与班次', modules: ['工序定义', '工艺流程', '产线班次'] },
    { title: 'MES · 现场执行', modules: ['例外派岗', '灵活派发工单', '车间工作台', '工序在制', '溯源生产', '领料台账', '工序流水', '产量日结', '计件领料表', '退库未用完还仓'] },
    { title: 'MES · 质量', modules: ['质检管理', '返修单', '废料管理'] },
    { title: 'ERP · 计划与主数据', modules: ['生产任务单', '图纸分发'] },
    { title: 'ERP · 未上线', modules: ['多单整合管理', '联动式领料', '自动BOM', 'MRP物料分析', '委外加工', '受托加工生产流程管控', '成本隐藏', '一单多商品', '进度跟踪'] },
  ],
  库存管理: [
    { title: 'MES · 现场库存', modules: ['板码管理', '地磅台账', '车间盘点'] },
    { title: 'ERP · 库存查询', modules: ['库存查询', '仓管待入库', '可用量分析', '在途量统计', '待用量统计'] },
    { title: 'ERP · 出入库盘点', modules: ['入库质检', '仓库盘点', '仓库盘点记录', '期初入库', '出入库记录汇总'] },
    { title: 'ERP · 调拨预警', modules: ['亏料预警', '过量预警', '物料调拨耗用', '商品调价组装拆分', '物料转应付', '销售退皮', '采购退货'] },
  ],
  产品管理: [
    { title: 'ERP · 产品主数据', modules: ['产品档案', '产品单位管理', 'APP产品排序', '生产规格绑定'] },
  ],
  固定资产管理: [
    { title: 'ERP · 资产台账', modules: ['固定资产类别', '固定资产项目', '固定资产内部转移', '固定资产统计'] },
  ],
  财务管理: [
    { title: 'ERP · 出纳日常', modules: ['资金管理', '交易流水账', '收款核单', '预收预付管理', '出纳对账', '收款预警'] },
    { title: 'ERP · 会计月末', modules: ['账目管理', '凭证管理', '发票管理', '税务申报', '月度结转', '财务报表', '收入支出明细'] },
    { title: 'ERP · 成本往来', modules: ['成本核算', '合同利润', '成本明细溯源表', '销售认款', '往来调整单', '财务审批'] },
    { title: 'ERP · 其他', modules: ['订单管理', '小程序管理', '外币结汇', '结汇查询', '分摊撤销', '销售退货退单'] },
  ],
  工资管理: [
    { title: 'ERP · 工价与档案', modules: ['工人信息管理', '工序工资'] },
    { title: 'ERP · 核算发放', modules: ['工资批量管理', '薪酬核算', '员工工作台账', '销售提成'] },
  ],
  人事管理: [
    { title: 'ERP · 组织人事', modules: ['员工档案', '公司架构', '角色管理', '离职登记', '人事调动', '工具领还'] },
    { title: 'ERP · 考勤休假', modules: ['班次管理', '打卡范围', '请假管理', '考勤明细', '加班补卡统计', '考勤月度统计'] },
    { title: 'ERP · 绩效与日志', modules: ['绩效管理', '考勤绩效汇总', '外访明细', '备忘录管理', '员工日志'] },
  ],
  统计报表: [
    { title: 'ERP · 经营看板', modules: ['企业报表', '老板驾驶舱', '生产看板', '生产实况', '日统计报表'] },
    { title: 'ERP · 业务查询', modules: ['客户询价查询', 'CRM统计', '跟进记录查询', '销售重量统计', '产品销售查询', '系统物流查询'] },
    { title: 'ERP · 财务库存报表', modules: ['毛利润统计', '质检报表', '账目统计', '出入库查询', '收发存明细', '成本利润表', '资产负债表', '现金流量表', '利润表', '农户待付', '计件日结对账'] },
  ],
  审批管理: [
    { title: 'ERP · 审批任务', modules: ['任务管理', '单据审核'] },
    { title: 'ERP · 业务审批', modules: ['费用财务审批', '询价财务审批', '询价明细审批', '采购审批', '采购计划单审批', '事务申请审批', '费用申请', '考勤审批'] },
  ],
  系统管理: [
    { title: 'ERP · 基础与权限', modules: ['基础设置', '税务档案', '自定义菜单', '自定义权限', '登录控制', '账户冻结', '表格自定义'] },
    { title: 'ERP · 业务规则', modules: ['销售设置', '生产设置', '公式设置', '单据审批', '单据锁定', '单据通知', '单据编辑', '单据删除', '财审管控'] },
    { title: 'ERP · 打印物流流程', modules: ['自定义打印', '物流信息管理', '审批流程设定', '事项提醒', '多条件检索'] },
    { title: 'ERP · 批量与内容', modules: ['批量改价', '批量核算工资', '学堂管理', '知识库', '图纸管理', '文档管理', '公告设置', '备忘录'] },
    { title: 'ERP · 运维', modules: ['员工日志', '操作日志', '数据修复', '业务闭环', '工单中心'] },
    { title: 'MES · 集成同步', modules: ['集成同步'] },
  ],
}

/** 按可见模块裁剪分组；lean 优先用 LEAN_MENU_GROUPS；未分组模块并入末尾「其他」 */
export function buildSidebarGroups(
  domain: string,
  visibleModules: string[],
  plan?: string | null,
): MenuGroup[] {
  const allowed = new Set(visibleModules)
  const lean = String(plan || '').toLowerCase() !== 'full'
  const defined =
    (lean ? LEAN_MENU_GROUPS[domain] : undefined) ||
    ERP_MENU_GROUPS[domain] ||
    []
  const used = new Set<string>()
  const groups: MenuGroup[] = []
  for (const g of defined) {
    const mods = g.modules.filter((m) => allowed.has(m))
    mods.forEach((m) => used.add(m))
    if (mods.length) groups.push({ title: g.title, modules: mods })
  }
  const rest = visibleModules.filter((m) => !used.has(m))
  if (rest.length) groups.push({ title: groups.length ? '其他' : '功能菜单', modules: rest })
  return groups
}

/** lean 工作台：按五组聚合可见域 */
export function buildLeanIACards(
  domains: Array<{ domain: string; modules: string[] }>,
): Array<LeanIAGroup & { modules: Array<{ domain: string; module: string }>; count: number }> {
  const byDomain = new Map(domains.map((d) => [d.domain, d.modules]))
  return LEAN_IA_GROUPS.map((g) => {
    const modules: Array<{ domain: string; module: string }> = []
    for (const d of g.domains) {
      for (const m of byDomain.get(d) || []) {
        modules.push({ domain: d, module: m })
      }
    }
    return { ...g, modules, count: modules.length }
  }).filter((g) => g.count > 0)
}
