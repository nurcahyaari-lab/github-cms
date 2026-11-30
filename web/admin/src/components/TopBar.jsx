import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import ThemeToggle from './ThemeToggle.jsx'

// TopBar is the slim bar on every page. Pages add their own items with children.
export default function TopBar({ me, status, children }) {
  return (
    <header className="topbar">
      <div className="topbar-left">
        <Link to="/" className="wordmark">GitHub CMS</Link>
        {status && <span className="topbar-status">{status}</span>}
      </div>
      <div className="topbar-right">
        {children}
        <ThemeToggle />
        <AvatarMenu me={me} />
      </div>
    </header>
  )
}

export function WriteLink() {
  return (
    <Link to="/posts/new" className="write-link">
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden="true">
        <path d="M14 4l6 6M4 20l1-5L15.5 4.5a2.1 2.1 0 0 1 3 0l1 1a2.1 2.1 0 0 1 0 3L9 19l-5 1Z" />
      </svg>
      Write
    </Link>
  )
}

function AvatarMenu({ me }) {
  const [open, setOpen] = useState(false)
  const ref = useRef()

  useEffect(() => {
    if (!open) return
    const close = (e) => !ref.current?.contains(e.target) && setOpen(false)
    const onKey = (e) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  const signOut = async () => {
    await api('/auth/logout', { method: 'POST' })
    location.href = '/login'
  }

  return (
    <div className="menu" ref={ref}>
      <button type="button" className="avatar-button" onClick={() => setOpen(!open)} aria-expanded={open} aria-label="Account menu">
        {me.avatar_url ? <img src={me.avatar_url} alt="" width="32" height="32" /> : <span>{me.login[0]?.toUpperCase()}</span>}
      </button>
      {open && (
        <div className="menu-popover" role="menu">
          <div className="menu-head">
            <strong>{me.name || me.login}</strong>
            <span>@{me.login}</span>
          </div>
          <Link role="menuitem" to="/" onClick={() => setOpen(false)}>Posts</Link>
          <Link role="menuitem" to="/pages" onClick={() => setOpen(false)}>Pages</Link>
          <Link role="menuitem" to="/profile" onClick={() => setOpen(false)}>Profile</Link>
          <Link role="menuitem" to="/projects" onClick={() => setOpen(false)}>Projects</Link>
          <Link role="menuitem" to="/stats" onClick={() => setOpen(false)}>Stats</Link>
          <Link role="menuitem" to="/appearance" onClick={() => setOpen(false)}>Appearance</Link>
          <Link role="menuitem" to="/search-engines" onClick={() => setOpen(false)}>Search engines</Link>
          <hr />
          <button role="menuitem" type="button" onClick={signOut}>Sign out</button>
        </div>
      )}
    </div>
  )
}
