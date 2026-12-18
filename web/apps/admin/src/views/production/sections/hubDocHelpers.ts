export function statusTagType(st: unknown): 'success' | 'warning' | 'info' | 'danger' {
  const s = String(st || '')
  if (s === 'closed' || s === 'done' || s === 'finished' || s === 'received' || s === 'confirmed') return 'success'
  if (s === 'in_progress' || s === 'released' || s === 'dispatched' || s === 'reassigned' || s === 'open') return 'warning'
  if (s === 'cancelled' || s === 'void' || s === 'failed') return 'danger'
  return 'info'
}

export function docStatusLabel(st: unknown): string {
  const map: Record<string, string> = {
    pending: '待开始',
    released: '已释放',
    in_progress: '进行中',
    closed: '已关闭',
    cancelled: '已取消',
    merged: '已整合',
    dispatched: '已派发',
    reassigned: '已改派',
    received: '已接收',
    confirmed: '已确认',
    done: '已完成',
    finished: '已完成',
    open: '开工中',
  }
  const s = String(st || '')
  return map[s] || s || '—'
}

export function shiftStatusLabel(st: unknown): string {
  const s = String(st || '')
  if (s === 'planned') return '已排班'
  if (s === 'open') return '开工中'
  if (s === 'closed') return '已收工'
  return s || '—'
}

export function shiftStatusTagType(st: unknown): 'success' | 'warning' | 'info' {
  const s = String(st || '')
  if (s === 'open') return 'success'
  if (s === 'planned') return 'warning'
  return 'info'
}

export function traceStepStatusLabel(st: unknown): string {
  switch (String(st || '')) {
    case 'done':
      return '已完成'
    case 'in_progress':
      return '进行中'
    case 'ready':
      return '可结束'
    default:
      return '待做'
  }
}

export function traceStepStatusType(st: unknown): 'success' | 'warning' | 'info' | '' {
  switch (String(st || '')) {
    case 'done':
      return 'success'
    case 'in_progress':
      return 'warning'
    case 'ready':
      return 'info'
    default:
      return ''
  }
}