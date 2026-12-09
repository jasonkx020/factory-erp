/** Dev ports and production public paths（老板驾驶舱已并入 admin） */
export const TERMINAL_DEV_PORTS = {
  portal: 5170,
  admin: 5173,
} as const

export const TERMINAL_PROD_PATHS = {
  portal: '/',
  admin: '/admin/',
} as const

export type TerminalKey = keyof typeof TERMINAL_PROD_PATHS

export function isDevRuntime(): boolean {
  try {
    return Boolean(import.meta.env?.DEV)
  } catch {
    return false
  }
}

/** URL of the portal home (for 「返回入口」) */
export function portalHomeUrl(): string {
  if (isDevRuntime()) return `http://127.0.0.1:${TERMINAL_DEV_PORTS.portal}/`
  return TERMINAL_PROD_PATHS.portal
}

/** Admin SPA URL（开发 :5173；生产 /admin/…）。path 不含前导斜杠亦可。 */
export function adminAppUrl(path = ''): string {
  const clean = String(path || '').replace(/^\//, '')
  if (isDevRuntime()) {
    return clean
      ? `http://127.0.0.1:${TERMINAL_DEV_PORTS.admin}/${clean}`
      : `http://127.0.0.1:${TERMINAL_DEV_PORTS.admin}/`
  }
  return clean ? `/admin/${clean}` : '/admin/'
}

/** URL of a terminal entry (for portal cards) */
export function terminalUrl(key: Exclude<TerminalKey, 'portal'>): string {
  if (key === 'admin') return adminAppUrl()
  if (isDevRuntime()) return `http://127.0.0.1:${TERMINAL_DEV_PORTS[key]}/`
  return TERMINAL_PROD_PATHS[key]
}
