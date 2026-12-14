export interface EmpTypeOption {
  value: string
  label: string
}

// 员工类型：各类型采集的档案字段一致，仅类别不同（影响入职默认角色与工资口径）
export const EMP_TYPE_OPTIONS: EmpTypeOption[] = [
  { value: 'piece', label: '计件工' },
  { value: 'temp', label: '临时工' },
  { value: 'fixed', label: '固定工' },
  { value: 'office', label: '职能/内勤' },
]

export const DEFAULT_EMP_TYPE: string = 'piece'

export const EMP_TYPE_LABEL: Record<string, string> = {
  piece: '计件工',
  temp: '临时工',
  fixed: '固定工',
  office: '职能/内勤',
  admin: '系统管理',
  // 演示/角色编码写入 emp_type 时的兼容显示
  warehouse: '仓管',
  sales: '销售',
  purchase: '采购',
  qc: '质检',
  foreman: '车间主任',
  finance: '财务',
  sys_admin: '系统管理员',
  hr: '人事',
}

export function empTypeLabel(value: unknown): string {
  const key = String(value ?? '').trim()
  if (!key) return '—'
  return EMP_TYPE_LABEL[key] || EMP_TYPE_LABEL[key.toLowerCase()] || key
}

/** 工牌二维码配色：深色模块 + 白底，便于扫码且肉眼区分用工类型 */
export type EmpTypeBadgeColor = {
  /** QR 深色模块 */
  dark: string
  /** 边框 / 强调色 */
  border: string
  /** 标签浅底 */
  labelBg: string
}

export const EMP_TYPE_BADGE_COLOR: Record<string, EmpTypeBadgeColor> = {
  piece: { dark: '#1B7A4E', border: '#1B7A4E', labelBg: '#eef6f1' },
  temp: { dark: '#C45C12', border: '#C45C12', labelBg: '#fff7f0' },
  fixed: { dark: '#1A5F9E', border: '#1A5F9E', labelBg: '#eef4fb' },
  office: { dark: '#5B4B8A', border: '#5B4B8A', labelBg: '#f3f0f8' },
  admin: { dark: '#333333', border: '#555555', labelBg: '#f0f0f0' },
}

const DEFAULT_BADGE_COLOR: EmpTypeBadgeColor = {
  dark: '#1B7A4E',
  border: '#1B7A4E',
  labelBg: '#eef6f1',
}

export function empTypeBadgeColor(value: unknown): EmpTypeBadgeColor {
  const key = String(value ?? '').trim().toLowerCase()
  if (!key) return DEFAULT_BADGE_COLOR
  return EMP_TYPE_BADGE_COLOR[key] || DEFAULT_BADGE_COLOR
}

/** 图例：主可选用工类型 */
export const EMP_TYPE_BADGE_LEGEND = EMP_TYPE_OPTIONS.map((t) => ({
  ...t,
  ...empTypeBadgeColor(t.value),
}))
