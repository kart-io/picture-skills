import type { AdminUser, ApiEnvelope, Session } from './types'

const BASE = (import.meta.env.VITE_API_BASE_URL || '/api/v1/admin').replace(/\/$/, '')
const USER_API_BASE = BASE.replace(/\/admin$/, '')
const KEY = 'picturebook-admin-session'

interface UserServiceAuthResponse {
  access_token: string
  refresh_token: string
  expires_at?: number
  user: {
    user_id: string
    username?: string
    nickname?: string
    roles?: string[]
  }
}

interface RawPermission {
  object?: string
  action?: string
}

async function fetchAdminPermissions(token: string, roles: string[]): Promise<string[]> {
  if (roles.includes('owner') || roles.includes('admin')) return ['*']
  if (!token) return []
  try {
    const resp = await fetch(`${USER_API_BASE}/user/me/permissions`, {
      headers: { Authorization: `Bearer ${token}` },
    })
    if (!resp.ok) return []
    const raw = await resp.json().catch(() => ({})) as { implicit_permissions?: RawPermission[] }
    const list = Array.isArray(raw.implicit_permissions) ? raw.implicit_permissions : []
    return list
      .filter(p => p && p.object && p.action)
      .map(p => `${String(p.object).replace(/^picturebook:/, '')}:${p.action}`)
  } catch {
    return []
  }
}

function mapUserServiceSession(raw: UserServiceAuthResponse, permissions: string[]): Session {
  const roles = Array.isArray(raw.user.roles) ? raw.user.roles : []
  const role = (roles[0] || 'analyst') as AdminUser['role']
  return {
    accessToken: raw.access_token,
    refreshToken: raw.refresh_token,
    user: {
      id: raw.user.user_id,
      name: raw.user.nickname || raw.user.username || raw.user.user_id,
      role,
      permissions,
    },
  }
}

export class ApiError extends Error {
  status: number
  code: string
  fields: { field: string; message: string }[]
  constructor(status: number, code: string, message: string, fields: { field: string; message: string }[] = []) {
    super(message)
    this.status = status
    this.code = code
    this.fields = fields
  }
}

export function readSession(): Session | null {
  try {
    const saved = sessionStorage.getItem(KEY)
    const value = saved ? JSON.parse(saved) as Session : null
    return value?.accessToken && value?.refreshToken && value?.user ? value : null
  } catch { return null }
}

export function saveSession(session: Session | null) {
  if (session) sessionStorage.setItem(KEY, JSON.stringify(session))
  else sessionStorage.removeItem(KEY)
  window.dispatchEvent(new Event('admin-session-change'))
}

let refreshing: Promise<string> | null = null
async function refreshAccessToken(): Promise<string> {
  if (refreshing) return refreshing
  refreshing = (async () => {
    const session = readSession()
    if (!session) throw new ApiError(401, 'UNAUTHENTICATED', '请重新登录')
    const response = await fetch(`${BASE}/auth/refresh`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: session.refreshToken }),
    })
    if (!response.ok) { saveSession(null); throw new ApiError(401, 'UNAUTHENTICATED', '登录已过期，请重新登录') }
    const raw = await response.json() as UserServiceAuthResponse
    const roles = Array.isArray(raw.user.roles) ? raw.user.roles : []
    const permissions = await fetchAdminPermissions(raw.access_token, roles)
    const next = mapUserServiceSession(raw, permissions)
    saveSession(next)
    return next.accessToken
  })()
  try { return await refreshing } finally { refreshing = null }
}

interface RequestOptions {
  method?: string
  body?: unknown
  revision?: number
  auth?: boolean
}

export async function api<T>(path: string, options: RequestOptions = {}): Promise<ApiEnvelope<T>> {
  const makeRequest = (token?: string) => {
    const form = options.body instanceof FormData
    const headers: Record<string, string> = {}
    if (!form && options.body !== undefined) headers['Content-Type'] = 'application/json'
    if (token) headers.Authorization = `Bearer ${token}`
    if (options.revision !== undefined) headers['If-Match'] = `"${options.revision}"`
    return fetch(`${BASE}${path}`, {
      method: options.method || 'GET', headers,
      body: options.body === undefined ? undefined : form ? options.body as FormData : JSON.stringify(options.body),
    })
  }
  let response: Response
  try {
    response = await makeRequest(options.auth === false ? undefined : readSession()?.accessToken)
    if (response.status === 401 && options.auth !== false && path !== '/auth/refresh' && path !== '/auth/login') {
      const token = await refreshAccessToken()
      response = await makeRequest(token)
    }
  } catch (error) {
    if (error instanceof ApiError) throw error
    throw new ApiError(0, 'NETWORK_ERROR', '无法连接后端服务，请检查网络或 API 地址')
  }
  if (response.status === 204) return { data: undefined as T }
  const raw = await response.json().catch(() => ({})) as Record<string, unknown>
  if (!response.ok) {
    if (response.status === 401) saveSession(null)
    const code = (raw.reason as string) || 'REQUEST_FAILED'
    const message = (raw.message as string) || `请求失败（${response.status}）`
    throw new ApiError(response.status, code, message)
  }
  if ('items' in raw && 'total' in raw) {
    const page = Number(raw.page) || 1
    const pageSize = Number(raw.page_size) || 20
    const total = Number(raw.total) || 0
    return { data: raw.items as T, pagination: { page, pageSize, total, totalPages: Math.ceil(total / pageSize) } }
  }
  return { data: raw as T }
}

export async function publicApi<T>(path: string): Promise<ApiEnvelope<T>> {
  const base = BASE.replace(/\/admin$/, '')
  let response: Response
  try { response = await fetch(`${base}${path}`) }
  catch { throw new ApiError(0, 'NETWORK_ERROR', '无法读取小程序公开配置') }
  const raw = await response.json().catch(() => ({})) as Record<string, unknown>
  if (!response.ok) {
    throw new ApiError(response.status, (raw.reason as string) || 'REQUEST_FAILED', (raw.message as string) || '读取小程序公开配置失败')
  }
  return { data: raw as T }
}

export const authApi = {
  login: async (account: string, password: string) => {
    const response = await api<UserServiceAuthResponse>('/auth/login', { method: 'POST', body: { account, password }, auth: false })
    const roles = Array.isArray(response.data.user.roles) ? response.data.user.roles : []
    const permissions = await fetchAdminPermissions(response.data.access_token, roles)
    const session = mapUserServiceSession(response.data, permissions)
    saveSession(session)
    return session
  },
  me: async (): Promise<ApiEnvelope<AdminUser>> => {
    const token = readSession()?.accessToken || ''
    const response = await fetch(`${USER_API_BASE}/user/me`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    const raw = await response.json().catch(() => ({})) as Record<string, unknown>
    if (!response.ok) {
      if (response.status === 401) saveSession(null)
      throw new ApiError(response.status, (raw.reason as string) || 'REQUEST_FAILED', (raw.message as string) || '获取管理员信息失败')
    }
    const roles = Array.isArray(raw.roles) ? raw.roles as string[] : []
    const role = (roles[0] || 'analyst') as AdminUser['role']
    const permissions = await fetchAdminPermissions(token, roles)
    return {
      data: {
        id: String(raw.user_id || ''),
        name: String(raw.nickname || raw.username || raw.user_id || ''),
        role,
        permissions,
      },
    }
  },
  logout: async () => {
    const session = readSession()
    try { if (session) await api<void>('/auth/logout', { method: 'POST', body: { refresh_token: session.refreshToken } }) }
    finally { saveSession(null) }
  },
}

export function query(params: Record<string, string | number | undefined>) {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) if (value !== undefined && value !== '') search.set(key, String(value))
  return search.toString() ? `?${search}` : ''
}
