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

/**
 * 确认耗时格式化：null（手动记录）显示 "-"，0 秒正常显示
 */
export function formatDuration(seconds) {
  if (seconds === null || seconds === undefined) return '-'
  if (seconds < 60) return `${seconds} 秒`
  const m = Math.floor(seconds / 60)
  const s = seconds % 60
  if (m < 60) return s ? `${m} 分 ${s} 秒` : `${m} 分`
  return `${Math.floor(m / 60)} 小时 ${m % 60} 分`
}
