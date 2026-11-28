// formatDate shows a date, or nothing for the Go zero time.
export function formatDate(iso, withTime = false) {
  if (!iso || iso.startsWith('0001')) return ''
  const opts = { year: 'numeric', month: 'short', day: 'numeric' }
  if (withTime) Object.assign(opts, { hour: '2-digit', minute: '2-digit' })
  return new Date(iso).toLocaleString(undefined, opts)
}
