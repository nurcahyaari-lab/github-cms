import { useEffect, useState } from 'react'
import { api } from '../api.js'
import { useAsync } from '../useAsync.js'
import TopBar from '../components/TopBar.jsx'
import Setting from '../components/Setting.jsx'
import { Notice, useNotice } from '../components/Notice.jsx'

const PERIODS = [
  { days: 7, label: '7 days' },
  { days: 30, label: '30 days' },
  { days: 90, label: '90 days' },
  { days: 365, label: 'Year' },
]

const fmt = (n) => n.toLocaleString()

// Stats shows how many people read the blog and what they read, from GoatCounter.
export default function Stats({ me }) {
  const settings = useAsync(() => api('/stats/settings'))
  const config = useAsync(() => api('/site/config'))
  const [days, setDays] = useState(30)
  const ready = settings.data?.goatcounter && settings.data?.has_key

  return (
    <>
      <TopBar me={me} />
      <main className="page page-narrow settings">
        <div className="page-head">
          <h1>Stats</h1>
          {ready && (
            <div className="segmented" role="group" aria-label="Period">
              {PERIODS.map((p) => (
                <button key={p.days} type="button" aria-pressed={days === p.days} onClick={() => setDays(p.days)}>
                  {p.label}
                </button>
              ))}
            </div>
          )}
        </div>
        <p className="page-intro">How many people read your blog, and what they read. Counted by GoatCounter, without cookies.</p>

        {settings.error && <p className="error-text">{settings.error.message}</p>}
        {!settings.data && !settings.error && <p className="muted">Loading…</p>}
        {ready && <Numbers days={days} code={settings.data.goatcounter} siteURL={config.data?.url ?? ''} />}
        {settings.data && <CountingSettings settings={settings.data} onSaved={settings.setData} open={!ready} />}
      </main>
    </>
  )
}

function Numbers({ days, code, siteURL }) {
  const stats = useAsync(() => api(`/stats?days=${days}`), [days])
  const [postsOnly, setPostsOnly] = useState(true)

  if (stats.error) return <p className="error-text">{stats.error.message}</p>
  if (!stats.data) return <p className="muted">Loading…</p>

  const { visitors, pages = [] } = stats.data
  const posts = pages.filter((p) => p.kind === 'post')
  const rows = postsOnly ? posts : pages
  const top = Math.max(1, ...rows.map((p) => p.visitors))

  return (
    <>
      <div className="stat-tiles">
        <div className="stat-tile">
          <span className="stat-value">{fmt(visitors)}</span>
          <span className="stat-label">visitors</span>
        </div>
        <div className="stat-tile">
          <span className="stat-value">{fmt(posts.reduce((n, p) => n + p.visitors, 0))}</span>
          <span className="stat-label">post reads</span>
        </div>
        <div className="stat-tile">
          <span className="stat-value">{posts.length}</span>
          <span className="stat-label">posts read</span>
        </div>
      </div>

      <Setting
        title={postsOnly ? 'Most read posts' : 'Most visited pages'}
        hint={<>Last {days} days. <a href={`https://${code}.goatcounter.com`} target="_blank" rel="noreferrer">More in GoatCounter ↗</a></>}
        action={
          <label className="check featured-check">
            <input type="checkbox" checked={!postsOnly} onChange={(e) => setPostsOnly(!e.target.checked)} />
            All pages
          </label>
        }
      >
        {rows.length === 0 ? (
          <p className="muted">Nobody yet. Visits show here a few minutes after they happen.</p>
        ) : (
          <ol className="stat-list">
            {rows.map((p) => (
              <li key={p.path}>
                <div className="stat-row">
                  <a href={`${siteURL}${p.path}`} target="_blank" rel="noreferrer" title={p.path}>{p.title}</a>
                  <span className="stat-count">{fmt(p.visitors)}</span>
                </div>
                <div className="stat-bar" style={{ '--share': p.visitors / top }} aria-hidden="true" />
              </li>
            ))}
          </ol>
        )}
      </Setting>
    </>
  )
}

function CountingSettings({ settings, onSaved, open }) {
  const [form, setForm] = useState({ goatcounter: '', show_views: false, key: '' })
  const [saving, setSaving] = useState(false)
  const [notice, show] = useNotice()

  useEffect(() => {
    setForm({ goatcounter: settings.goatcounter ?? '', show_views: settings.show_views ?? false, key: '' })
  }, [settings])

  const save = async (e) => {
    e.preventDefault()
    setSaving(true)
    try {
      onSaved(await api('/stats/settings', { method: 'PUT', body: form }))
      show(form.goatcounter ? 'Saved. Your blog counts visitors in about a minute.' : 'Saved. Counting is off.')
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setSaving(false)
    }
  }

  const body = (
    <form onSubmit={save}>
      <ol className="steps">
        <li>
          Sign up at <a href="https://www.goatcounter.com/signup" target="_blank" rel="noreferrer">goatcounter.com</a> (free for personal
          blogs). The code you pick is your address: <code>code.goatcounter.com</code>.
        </li>
        <li>In GoatCounter, open your user menu → <strong>API</strong> and make a key that can <strong>read statistics</strong>.</li>
        <li>
          To show read counts on posts, also turn on <strong>Settings → Allow adding visitor counts on your website</strong> in
          GoatCounter.
        </li>
      </ol>
      <label className="field-label" htmlFor="gc-code">GoatCounter code</label>
      <input id="gc-code" className="line-input" value={form.goatcounter} placeholder="me" onChange={(e) => setForm({ ...form, goatcounter: e.target.value })} />
      <label className="field-label" htmlFor="gc-key">API key <span>{settings.has_key ? '(saved; paste a new one to replace it)' : ''}</span></label>
      <input
        id="gc-key"
        className="line-input"
        type="password"
        autoComplete="off"
        value={form.key}
        placeholder={settings.has_key ? '••••••••' : ''}
        onChange={(e) => setForm({ ...form, key: e.target.value })}
      />
      <label className="check">
        <input type="checkbox" checked={form.show_views} onChange={(e) => setForm({ ...form, show_views: e.target.checked })} />
        Show how many people read each post, on the post
      </label>
      <p className="hint">Leave the code empty to stop counting. The API key stays on this server and never goes to your blog repo.</p>
      <button type="submit" className="pill pill-green pill-small stat-save" disabled={saving}>
        {saving ? 'Saving…' : 'Save'}
      </button>
    </form>
  )

  return (
    <>
      {open ? (
        <Setting title="Set up visitor counting" hint="Takes about two minutes.">{body}</Setting>
      ) : (
        <details className="setting stat-settings">
          <summary>Counting settings</summary>
          {body}
        </details>
      )}
      <Notice notice={notice} />
    </>
  )
}
