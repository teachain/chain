import { request } from './client'

function qs(params) {
  const search = new URLSearchParams()
  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== '' && value !== undefined && value !== null) {
      search.append(key, value)
    }
  })
  const str = search.toString()
  return str ? `?${str}` : ''
}

export const authApi = {
  login: (data) => request('/auth/login', { method: 'POST', body: JSON.stringify(data) }),
}

export const statsApi = {
  get: () => request('/stats'),
}

export const chainApi = {
  balance: (address, nodeId) => request(`/balance${qs({ address, nodeId })}`),
  tx: (hash, nodeId) => request(`/tx${qs({ hash, nodeId })}`),
}

export const userApi = {
  list: (params) => request(`/users${qs(params)}`),
  create: (data) => request('/users', { method: 'POST', body: JSON.stringify(data) }),
  update: (id, data) => request(`/users/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  remove: (id) => request(`/users/${id}`, { method: 'DELETE' }),
}

export const walletApi = {
  list: (params) => request(`/wallets${qs(params)}`),
  create: (data) => request('/wallets', { method: 'POST', body: JSON.stringify(data) }),
  generate: (data) => request('/wallets/generate', { method: 'POST', body: JSON.stringify(data) }),
  importPrivateKey: (data) => request('/wallets/import-private-key', { method: 'POST', body: JSON.stringify(data) }),
  update: (id, data) => request(`/wallets/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  remove: (id) => request(`/wallets/${id}`, { method: 'DELETE' }),
  balance: (id, nodeId) => request(`/wallets/${id}/balance?nodeId=${nodeId}`),
}

export const nodeApi = {
  list: (params) => request(`/nodes${qs(params)}`),
  create: (data) => request('/nodes', { method: 'POST', body: JSON.stringify(data) }),
  update: (id, data) => request(`/nodes/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  remove: (id) => request(`/nodes/${id}`, { method: 'DELETE' }),
}

export const transferApi = {
  list: (params) => request(`/transfers${qs(params)}`),
  send: (data) => request('/transfers/send', { method: 'POST', body: JSON.stringify(data) }),
}

export const receiverApi = {
  list: (params) => request(`/receivers${qs(params)}`),
}
