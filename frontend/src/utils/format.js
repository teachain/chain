/**
 * 时间格式化：RFC3339 -> "YYYY-MM-DD HH:mm:ss"
 */
export function formatDateTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '-'
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

/**
 * 长文本截断展示
 */
export function truncate(value, max = 32) {
  if (!value) return '-'
  return value.length > max ? `${value.slice(0, max)}…` : value
}
