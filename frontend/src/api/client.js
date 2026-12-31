const BASE_URL = '/api'

/**
 * 统一请求封装。
 *
 * 后端所有接口返回 {code, message, data} 信封格式：
 * - code = 0  成功，返回 data
 * - code = 401 未登录/登录过期，清理本地状态并跳转登录页
 * - code 非 0 其他错误，抛出 message
 *
 * 附带 Bearer Token；非 JSON 响应（如网关错误页）按传输错误处理。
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

  const body = await res.json().catch(() => null)
  if (!body || typeof body.code === 'undefined') {
    // 响应体不是信封 JSON（如网关错误页）：仅凭 HTTP 401 也要清理登录态并跳转
    if (res.status === 401) {
      localStorage.removeItem('chain_token')
      localStorage.removeItem('chain_user')
      if (!location.pathname.startsWith('/login')) {
        location.href = '/login'
      }
    }
    throw new Error(`请求失败（${res.status}）`)
  }

  if (body.code === 401) {
    localStorage.removeItem('chain_token')
    localStorage.removeItem('chain_user')
    if (!location.pathname.startsWith('/login')) {
      location.href = '/login'
    }
    throw new Error(body.message || '登录已过期，请重新登录')
  }

  if (body.code !== 0) {
    throw new Error(body.message || `请求失败（${body.code}）`)
  }
  return body.data
}
