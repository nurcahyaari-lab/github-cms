import { useState } from 'react'
import { countTags, hasTag } from '../tags.js'
import { Link, NavLink } from 'react-router-dom'
import { api } from '../api.js'
import { useAsync } from '../useAsync.js'
import { formatDate } from '../format.js'
import TopBar, { WriteLink } from '../components/TopBar.jsx'
import { Notice, useNotice } from '../components/Notice.jsx'

// Stories lists posts or pages, Medium style, with the blog status on the side.
export default function Stories({ me, collection }) {
  const list = useAsync(() => api(`/${collection}`), [collection])
  const [notice, show] = useNotice()
  const [tag, setTag] = useState(null)
  const one = collection === 'posts' ? 'post' : 'page'
  const tags = collection === 'posts' ? countTags(list.data) : []
  // The filter only applies to posts; pages have no tags.
  const items = tag && collection === 'posts' ? list.data?.filter((a) => hasTag(a, tag)) : list.data

  return (
    <>
      <TopBar me={me}>
        <WriteLink />
      </TopBar>
      <div className="page page-split">
        <main className="split-main">
          <div className="page-head">
            <h1>Your stories</h1>
            <Link to={`/${collection}/new`} className="pill pill-green pill-small">New {one}</Link>
          </div>

          <nav className="tabs" aria-label="Stories">
            <NavLink to="/" end>Posts</NavLink>
            <NavLink to="/pages">Pages</NavLink>
          </nav>

          {tags.length > 0 && (
            <div className="tag-filter" role="group" aria-label="Filter by tag">
              <button type="button" aria-pressed={!tag} onClick={() => setTag(null)}>All <span>{list.data.length}</span></button>
              {tags.map(([t, count]) => (
                <button key={t} type="button" aria-pressed={tag === t} onClick={() => setTag(tag === t ? null : t)}>
                  #{t} <span>{count}</span>
                </button>
              ))}
            </div>
          )}

          {list.loading && <p className="muted">Loading…</p>}
          {list.error && <p className="error-text">{list.error.message}</p>}
          {list.data?.length === 0 && (
            <div className="empty">
              <p>You haven't written any {collection} yet.</p>
              <Link to={`/${collection}/new`} className="pill pill-outline">Write your first {one}</Link>
            </div>
          )}

          <ul className="stories">
            {items?.map((a) => (
              <li key={a.slug}>
                <Link to={`/${collection}/${a.slug}`}>
                  <h2>{a.title}</h2>
                  {a.summary && <p className="story-summary">{a.summary}</p>}
                  <p className="story-meta">
                    {a.draft ? <span className="draft">Draft</span> : <span>Published {formatDate(a.date)}</span>}
                    {a.tags?.length > 0 && <span>· {a.tags.map((t) => `#${t}`).join(' ')}</span>}
                  </p>
                </Link>
              </li>
            ))}
          </ul>
        </main>

        <aside className="split-side">
          <SitePanel show={show} />
        </aside>
      </div>
      <Notice notice={notice} />
    </>
  )
}

function deployText(run) {
  if (!run) return 'No deploys yet'
  if (run.status !== 'completed') return 'Deploying…'
  return run.conclusion === 'success' ? 'Live' : `Deploy ${run.conclusion || 'failed'}`
}

function SitePanel({ show }) {
  const status = useAsync(() => api('/site/status'))
  const [busy, setBusy] = useState('')

  const act = (name, path, message) => async () => {
    setBusy(name)
    try {
      await api(path, { method: 'POST' })
      show(message)
      status.reload()
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setBusy('')
    }
  }

  const st = status.data
  const needsSetup = st && (!st.provisioned || !st.pages || st.pages.build_type !== 'legacy')

  return (
    <section className="site-panel">
      <h2>Your blog</h2>
      {status.loading && <p className="muted">Loading…</p>}
      {status.error && <p className="error-text">{status.error.message}</p>}
      {st && (
        <>
          {st.pages?.url ? (
            <a className="site-url" href={st.pages.url} target="_blank" rel="noreferrer">{st.pages.url.replace(/^https?:\/\//, '')}</a>
          ) : (
            <p className="muted">GitHub Pages is off.</p>
          )}
          <dl>
            <dt>Repository</dt>
            <dd>{st.repo ? <a href={st.repo.url} target="_blank" rel="noreferrer">{st.repo.name}</a> : 'Not created'}</dd>
            <dt>Status</dt>
            <dd>
              {st.last_run ? (
                <a href={st.last_run.url} target="_blank" rel="noreferrer" className={`deploy deploy-${st.last_run.conclusion || 'running'}`}>
                  {deployText(st.last_run)}
                </a>
              ) : (
                deployText(null)
              )}
            </dd>
            {st.last_run && (
              <>
                <dt>Updated</dt>
                <dd>{formatDate(st.last_run.created_at, true)}</dd>
              </>
            )}
          </dl>
        </>
      )}
      <div className="panel-actions">
        {needsSetup && (
          <button type="button" className="pill pill-green pill-small" disabled={!!busy} onClick={act('setup', '/site/provision', 'Your blog is set up.')}>
            {busy === 'setup' ? 'Setting up…' : 'Set up blog'}
          </button>
        )}
        <button type="button" className="text-button" disabled={!!busy || !st?.provisioned} onClick={act('rebuild', '/site/rebuild', 'Rebuilding. Your blog updates in about a minute.')}>
          {busy === 'rebuild' ? 'Rebuilding…' : 'Rebuild'}
        </button>
        <button type="button" className="text-button" onClick={status.reload}>Refresh</button>
      </div>
      <nav className="panel-links" aria-label="Blog settings">
        <Link to="/profile" className="panel-link">Edit your profile →</Link>
        <Link to="/projects" className="panel-link">Edit your projects →</Link>
        <Link to="/appearance" className="panel-link">Customize appearance →</Link>
      </nav>
    </section>
  )
}
