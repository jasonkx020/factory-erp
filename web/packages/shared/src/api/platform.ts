import type { ApiEnvelope } from '../types'
import { getApiBase } from './client'

const PLATFORM_TOKEN_KEY = 'erp_platform_access_token'
const PLATFORM_REFRESH_KEY = 'erp_platform_refresh_token'

export function getPlatformAccessToken(): string {
  if (typeof localStorage === 'undefined') return ''
  return localStorage.getItem(PLATFORM_TOKEN_KEY) || ''
}

export function setPlatformTokens(access: string, refresh?: string) {
  if (typeof localStorage === 'undefined') return
  if (access) localStorage.setItem(PLATFORM_TOKEN_KEY, access)
  else localStorage.removeItem(PLATFORM_TOKEN_KEY)
  if (refresh !== undefined) {
    if (refresh) localStorage.setItem(PLATFORM_REFRESH_KEY, refresh)
    else localStorage.removeItem(PLATFORM_REFRESH_KEY)
  }
}

export function clearPlatformTokens() {
  setPlatformTokens('', '')
}

export interface PlatformTenant {
  id: number
  code: string
  name: string
  plan: string
  status: string
  owner_user_id?: number
  remark?: string
  seat_limit?: number
  billing_cycle?: string
  subscribed_at?: string
  expires_at?: string
  auto_suspend?: number
}

async function platformRequest<T>(
  method: string,
  path: string,
  body?: unknown,
  skipAuth = false,
): Promise<ApiEnvelope<T>> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (!skipAuth) {
    const t = getPlatformAccessToken()
    if (t) headers.Authorization = `Bearer ${t}`
  }
  const url = `${getApiBase()}${path.startsWith('/') ? path : `/${path}`}`
  try {
    const res = await fetch(url, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    return (await res.json()) as ApiEnvelope<T>
  } catch {
    return { code: 0, msg: 'NETWORK_ERROR' }
  }
}

export const platformApi = {
  login: (login_name: string, password: string) =>
    platformRequest<{
      access_token: string
      refresh_token: string
      user?: { id: number; login_name: string; name?: string; user_type: string }
    }>('POST', '/platform/auth/login', { login_name, password }, true),

  listTenants: () =>
    platformRequest<{ list: PlatformTenant[]; total: number }>('GET', '/platform/tenants'),

  createTenant: (body: Record<string, unknown>) =>
    platformRequest<{ tenant: PlatformTenant; owner_user_id: number }>('POST', '/platform/tenants', body),

  getTenant: (id: number) => platformRequest<PlatformTenant>('GET', `/platform/tenants/${id}`),

  updateTenant: (id: number, body: Record<string, unknown>) =>
    platformRequest<PlatformTenant>('PUT', `/platform/tenants/${id}`, body),

  suspendTenant: (id: number) =>
    platformRequest<PlatformTenant>('POST', `/platform/tenants/${id}/suspend`),

  activateTenant: (id: number) =>
    platformRequest<PlatformTenant>('POST', `/platform/tenants/${id}/activate`),

  renewTenant: (id: number, body: { days?: number; months?: number }) =>
    platformRequest<PlatformTenant>('POST', `/platform/tenants/${id}/renew`, body),
}

/** Guess tenant_code from browser hostname (e.g. plant_a.example.com). */
export function tenantCodeFromHostname(
  hostname = typeof location !== 'undefined' ? location.hostname : '',
  baseDomain = '',
): string {
  const host = String(hostname || '').toLowerCase().split(':')[0]
  if (!host || host === 'localhost' || /^\d+\.\d+\.\d+\.\d+$/.test(host)) return ''
  const parts = host.split('.')
  if (parts.length < 2) return ''
  const sub = parts[0]
  if (['www', 'api', 'admin', 'platform', 'app', 'portal', 'mes'].includes(sub)) return ''
  if (baseDomain) {
    if (host !== baseDomain && !host.endsWith(`.${baseDomain}`) && !host.endsWith('.localhost')) {
      return ''
    }
    if (host === baseDomain) return ''
  }
  return sub
}
