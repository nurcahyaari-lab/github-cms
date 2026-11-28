import { useEffect, useState } from 'react'
import { applyMode, nextMode, storedMode } from '../theme.js'

const ICONS = {
  system: <><rect x="3" y="4" width="18" height="12" rx="2" /><path d="M8 20h8M12 16v4" /></>,
  light: <><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></>,
  dark: <path d="M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5Z" />,
}

// ThemeToggle cycles system → light → dark.
export default function ThemeToggle() {
  const [mode, setMode] = useState(storedMode)

  useEffect(() => {
    applyMode(mode)
    if (mode !== 'system') return
    const media = matchMedia('(prefers-color-scheme: dark)')
    const onChange = () => applyMode('system')
    media.addEventListener('change', onChange)
    return () => media.removeEventListener('change', onChange)
  }, [mode])

  return (
    <button type="button" className="icon-button" onClick={() => setMode(nextMode(mode))} title={`Color mode: ${mode}`} aria-label={`Color mode: ${mode}. Change`}>
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        {ICONS[mode]}
      </svg>
    </button>
  )
}
