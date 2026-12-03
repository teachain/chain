const BASE_URL = '/api'

/**
 * 统一请求封装：附带 Bearer Token、解析错误信息、401 自动跳转登录页。
 */
export async function request(path, options = {}) {
  const token = localStorage.getItem('chain_token')
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {}),
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  const res = await fetch(`${BASE_URL}${path}`, { ...options, headers })

  if (res.status === 401) {
    localStorage.removeItem('chain_token')
    localStorage.removeItem('chain_user')
    if (!location.pathname.startsWith('/login')) {
      location.href = '/login'
    }
    throw new Error('登录已过期，请重新登录')
  }

  const body = await res.json().catch(() => null)
  if (!res.ok) {
    throw new Error(body?.error || `请求失败（${res.status}）`)
  }
  return body
}
