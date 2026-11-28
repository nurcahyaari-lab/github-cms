import { useCallback, useEffect, useRef, useState } from 'react'

// useNotice shows a short message at the bottom of the screen.
export function useNotice() {
  const [notice, setNotice] = useState(null)
  const timer = useRef()

  const show = useCallback((text, kind = 'ok') => {
    clearTimeout(timer.current)
    setNotice({ text, kind })
    timer.current = setTimeout(() => setNotice(null), kind === 'error' ? 8000 : 4000)
  }, [])

  useEffect(() => () => clearTimeout(timer.current), [])
  return [notice, show]
}

export function Notice({ notice }) {
  if (!notice) return null
  return (
    <div className={`toast toast-${notice.kind}`} role={notice.kind === 'error' ? 'alert' : 'status'}>
      {notice.text}
    </div>
  )
}
