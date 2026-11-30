import { useEffect, useRef, useState } from 'react'
import { api } from '../api.js'
import { useAsync } from '../useAsync.js'
import TopBar from '../components/TopBar.jsx'
import Setting from '../components/Setting.jsx'
import { Notice, useNotice } from '../components/Notice.jsx'

const COLORS = [
  { key: 'bg', label: 'Background' },
  { key: 'surface', label: 'Cards' },
  { key: 'text', label: 'Headings' },
  { key: 'muted', label: 'Body text' },
  { key: 'accent', label: 'Accent' },
  { key: 'border', label: 'Borders' },
  { key: 'code', label: 'Code blocks' },
]

const FONT_ROLES = [
  { key: 'body', label: 'Body', monoOnly: false },
  { key: 'heading', label: 'Headings', monoOnly: false },
  { key: 'mono', label: 'Code, menus and labels', monoOnly: true },
]

// Appearance edits the blog look. The preview is rendered by the server with the
// same templates as the real blog.
export default function Appearance({ me }) {
  const config = useAsync(() => api('/site/config'))
  const pages = useAsync(() => api('/pages'))
  const fonts = useAsync(() => api('/site/fonts'))
  const shareTargets = useAsync(() => api('/site/share-targets'))
  const [cfg, setCfg] = useState(null)
  const [mode, setMode] = useState('dark')
  const [saving, setSaving] = useState(false)
  const [dirty, setDirty] = useState(false)
  const [notice, show] = useNotice()

  useEffect(() => {
    if (config.data) setCfg(config.data)
  }, [config.data])

  if (config.error) {
    return (
      <>
        <TopBar me={me} />
        <p className="page error-text">{config.error.message}</p>
      </>
    )
  }

  const update = (fn) => {
    setCfg((c) => {
      const next = structuredClone(c)
      fn(next)
      return next
    })
    setDirty(true)
  }
  const text = (key) => ({ value: cfg[key] ?? '', onChange: (e) => update((c) => (c[key] = e.target.value)) })

  const save = async () => {
    setSaving(true)
    try {
      setCfg(await api('/site/config', { method: 'PUT', body: cfg }))
      setDirty(false)
      show('Saved. Your blog updates in about a minute.')
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setSaving(false)
    }
  }

  // The default terminal look: soft colors for both modes, and the default fonts.
  const resetTheme = async () => {
    try {
      const defaults = await api('/site/config/defaults')
      update((c) => {
        c.theme = defaults.theme
        c.fonts = defaults.fonts
      })
    } catch (err) {
      show(err.message, 'error')
    }
  }

  const navItems = [
    { id: 'archive', label: 'Archive' },
    { id: 'tags', label: 'Tags' },
    { id: 'projects', label: 'Projects' },
    { id: 'about', label: 'About (from your profile)' },
    ...(pages.data ?? []).filter((p) => !['about', 'projects'].includes(p.slug)).map((p) => ({ id: p.slug, label: p.title })),
  ]

  return (
    <>
      <TopBar me={me} status={dirty ? 'Unsaved changes' : ''}>
        <button type="button" className="pill pill-green pill-small" onClick={save} disabled={saving || !dirty}>
          {saving ? 'Saving…' : 'Save'}
        </button>
      </TopBar>

      {!cfg ? (
        <p className="page muted">Loading…</p>
      ) : (
        <div className="page appearance">
          <main className="settings">
            <h1>Appearance</h1>
            <p className="page-intro">How your blog looks. Changes show in the preview before you save.</p>

            <Setting title="Site" hint="Shown in the header, footer and search results. The URL is used in share links.">
              <label className="field-label" htmlFor="s-title">Title</label>
              <input id="s-title" className="line-input" {...text('title')} required />
              <label className="field-label" htmlFor="s-url">Site URL</label>
              <input id="s-url" className="line-input" type="url" {...text('url')} placeholder="https://username.github.io" />
              <label className="field-label" htmlFor="s-desc">Description</label>
              <textarea id="s-desc" className="line-input" rows="2" {...text('description')} />
              <label className="field-label" htmlFor="s-author">Author</label>
              <input id="s-author" className="line-input" {...text('author')} />
              <label className="field-label" htmlFor="s-avatar">Avatar URL</label>
              <input id="s-avatar" className="line-input" type="url" {...text('avatar')} placeholder="https://…" />
            </Setting>

            <Setting title="Menu" hint="Posts is always shown. Add pages under Pages.">
              {navItems.map((n) => (
                <label key={n.id} className="check">
                  <input
                    type="checkbox"
                    checked={cfg.pages?.includes(n.id) ?? false}
                    onChange={() =>
                      update((c) => {
                        c.pages = c.pages?.includes(n.id) ? c.pages.filter((p) => p !== n.id) : [...(c.pages ?? []), n.id]
                      })
                    }
                  />
                  {n.label}
                </label>
              ))}
            </Setting>

            <Setting title="Share buttons" hint="Where readers can share a post. Untick all to hide sharing.">
              {(shareTargets.data ?? []).map((t) => (
                <label key={t.id} className="check">
                  <input
                    type="checkbox"
                    checked={cfg.share?.includes(t.id) ?? false}
                    onChange={() =>
                      update((c) => {
                        const on = new Set(c.share ?? [])
                        on.has(t.id) ? on.delete(t.id) : on.add(t.id)
                        // Keep the order of the list, so the blog shows them the same way.
                        c.share = shareTargets.data.map((x) => x.id).filter((id) => on.has(id))
                      })
                    }
                  />
                  {t.label}
                </label>
              ))}
            </Setting>

            <Setting
              title="Comments and reactions"
              hint="Shown under each post. Readers sign in with GitHub, and everything is kept in GitHub Discussions of your blog repo."
            >
              {[
                { key: 'comments', label: 'Comments' },
                { key: 'reactions', label: 'Reactions (👍 ❤️ 🎉 …) on the post' },
              ].map((o) => (
                <label key={o.key} className="check">
                  <input
                    type="checkbox"
                    checked={cfg.discussion?.[o.key] ?? false}
                    onChange={(e) => update((c) => (c.discussion = { ...c.discussion, [o.key]: e.target.checked }))}
                  />
                  {o.label}
                </label>
              ))}
              {(cfg.discussion?.comments || cfg.discussion?.reactions) && (
                <p className="hint">
                  Saving turns on Discussions for your repo. Once, also{' '}
                  <a href="https://github.com/apps/giscus" target="_blank" rel="noreferrer">install the giscus app</a> on{' '}
                  <code>{cfg.discussion?.repo || `${me.login}/${me.login.toLowerCase()}.github.io`}</code>, which posts them for your readers.
                  {cfg.discussion?.category && <> They go to the <strong>{cfg.discussion.category}</strong> category.</>}
                </p>
              )}
            </Setting>

            <Setting title="Links" hint="Shown in the footer.">
              {(cfg.links ?? []).map((l, i) => (
                <div key={i} className="link-row">
                  <input className="line-input" aria-label="Label" value={l.label} placeholder="Label" onChange={(e) => update((c) => (c.links[i].label = e.target.value))} />
                  <input className="line-input" aria-label="URL" type="url" value={l.url} placeholder="https://…" onChange={(e) => update((c) => (c.links[i].url = e.target.value))} />
                  <button type="button" className="icon-button" aria-label="Remove link" onClick={() => update((c) => c.links.splice(i, 1))}>×</button>
                </div>
              ))}
              <button type="button" className="text-button" onClick={() => update((c) => (c.links = [...(c.links ?? []), { label: '', url: '' }]))}>
                + Add link
              </button>
            </Setting>

            <Setting title="Fonts" hint="Loaded from Google Fonts. For long posts, a sans font for the body is easier to read.">
              {FONT_ROLES.map((r) => (
                <div key={r.key}>
                  <label className="field-label" htmlFor={`f-${r.key}`}>{r.label}</label>
                  <select id={`f-${r.key}`} className="line-input" value={cfg.fonts[r.key]} onChange={(e) => update((c) => (c.fonts[r.key] = e.target.value))}>
                    {(fonts.data ?? [])
                      .filter((f) => !r.monoOnly || f.category === 'monospace')
                      .map((f) => <option key={f.name}>{f.name}</option>)}
                  </select>
                </div>
              ))}
            </Setting>

            <Setting
              title="Colors"
              hint="Readers pick light or dark. Set both."
              action={<ModeSwitch mode={mode} setMode={setMode} />}
            >
              <button type="button" className="text-button use-defaults" onClick={resetTheme}>
                Use default theme
              </button>
              <div className="colors">
                {COLORS.map((c) => (
                  <label key={c.key} className="color">
                    <input type="color" value={cfg.theme[mode][c.key] ?? '#000000'} onChange={(e) => update((x) => (x.theme[mode][c.key] = e.target.value))} />
                    <span>{c.label}</span>
                    <code>{cfg.theme[mode][c.key]}</code>
                  </label>
                ))}
              </div>
            </Setting>
          </main>

          <aside className="preview-pane">
            <div className="preview-bar">
              <span>Preview</span>
              <ModeSwitch mode={mode} setMode={setMode} />
            </div>
            <Preview config={cfg} mode={mode} />
          </aside>
        </div>
      )}
      <Notice notice={notice} />
    </>
  )
}

function ModeSwitch({ mode, setMode }) {
  return (
    <div className="segmented" role="group" aria-label="Color mode">
      {['light', 'dark'].map((m) => (
        <button key={m} type="button" aria-pressed={mode === m} onClick={() => setMode(m)}>
          {m === 'light' ? 'Light' : 'Dark'}
        </button>
      ))}
    </div>
  )
}

// Preview asks the server to render a sample post with the unsaved config.
function Preview({ config, mode }) {
  const [html, setHtml] = useState('')
  const timer = useRef()

  useEffect(() => {
    clearTimeout(timer.current)
    timer.current = setTimeout(async () => {
      const res = await fetch(`/api/site/preview?theme=${mode}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      })
      if (res.ok) setHtml(await res.text())
    }, 300)
    return () => clearTimeout(timer.current)
  }, [config, mode])

  return <iframe className="preview-frame" title="Blog preview" srcDoc={html} sandbox="allow-scripts" />
}
