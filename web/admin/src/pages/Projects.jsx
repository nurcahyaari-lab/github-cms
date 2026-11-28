import { useEffect, useState } from 'react'
import { api } from '../api.js'
import TopBar from '../components/TopBar.jsx'
import Setting from '../components/Setting.jsx'
import ChipInput from '../components/ChipInput.jsx'
import EntryActions from '../components/EntryActions.jsx'
import { Notice, useNotice } from '../components/Notice.jsx'

const EMPTY_PROJECT = { name: '', description: '', url: '', repo: '', image: '', stack: [], stars: 0, featured: false }

// withLists makes sure the list fields are arrays, even for an empty list.
const withLists = (l) => ({
  projects: (l.projects ?? []).map((p) => ({ ...EMPTY_PROJECT, ...p, stack: p.stack ?? [] })),
})

// Projects edits the things you built, shown on the blog's Projects page.
export default function Projects({ me }) {
  const [list, setList] = useState(null)
  const [error, setError] = useState('')
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [importing, setImporting] = useState(false)
  const [notice, show] = useNotice()

  useEffect(() => {
    api('/projects')
      .then((l) => setList(withLists(l)))
      .catch((err) => setError(err.message))
  }, [])

  const update = (fn) => {
    setList((l) => {
      const next = structuredClone(l)
      fn(next)
      return next
    })
    setDirty(true)
  }
  const field = (i, key) => ({
    value: list.projects[i][key] ?? '',
    onChange: (e) => update((d) => (d.projects[i][key] = e.target.value)),
  })

  const importFromGitHub = async () => {
    setImporting(true)
    try {
      const before = list.projects.length
      const next = withLists(await api('/projects/import', { method: 'POST' }))
      setList(next)
      setDirty(true)
      const added = next.projects.length - before
      show(added > 0 ? `Added ${added} from GitHub. Check them, then save.` : 'Your projects are up to date with GitHub.')
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setImporting(false)
    }
  }

  const save = async () => {
    setSaving(true)
    try {
      setList(withLists(await api('/projects', { method: 'PUT', body: list })))
      setDirty(false)
      show('Saved. Your Projects page updates in about a minute.')
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <TopBar me={me} status={dirty ? 'Unsaved changes' : ''}>
        <button type="button" className="pill pill-green pill-small" onClick={save} disabled={saving || !dirty}>
          {saving ? 'Saving…' : 'Save'}
        </button>
      </TopBar>

      <main className="page page-narrow">
        {error && <p className="error-text">{error}</p>}
        {!list && !error && <p className="muted">Loading…</p>}
        {list && (
          <>
            <div className="page-head">
              <h1>Projects</h1>
              <button type="button" className="pill pill-outline pill-small" onClick={importFromGitHub} disabled={importing}>
                {importing ? 'Importing…' : 'Import from GitHub'}
              </button>
            </div>
            <p className="page-intro">
              Things you built. Import adds your pinned GitHub repos (or your most starred ones). Turn the page on or off under
              Appearance → Menu.
            </p>

            {list.projects.length === 0 && (
              <div className="empty">
                <p>No projects yet.</p>
                <button type="button" className="pill pill-outline" onClick={importFromGitHub}>Import from GitHub</button>
              </div>
            )}

            {list.projects.map((p, i) => (
              <Setting
                key={i}
                title={p.name || 'New project'}
                hint={p.stars ? `★ ${p.stars} on GitHub` : undefined}
                action={
                  <label className="check featured-check">
                    <input type="checkbox" checked={p.featured} onChange={(e) => update((d) => (d.projects[i].featured = e.target.checked))} />
                    Featured
                  </label>
                }
              >
                <label className="field-label" htmlFor={`pr-name-${i}`}>Name</label>
                <input id={`pr-name-${i}`} className="line-input" {...field(i, 'name')} />
                <label className="field-label" htmlFor={`pr-desc-${i}`}>Description</label>
                <textarea id={`pr-desc-${i}`} className="line-input" rows="2" {...field(i, 'description')} placeholder="What it does, in one or two sentences" />
                <div className="two-cols">
                  <div>
                    <label className="field-label" htmlFor={`pr-url-${i}`}>Live site</label>
                    <input id={`pr-url-${i}`} className="line-input" type="url" {...field(i, 'url')} placeholder="https://…" />
                  </div>
                  <div>
                    <label className="field-label" htmlFor={`pr-repo-${i}`}>Source code</label>
                    <input id={`pr-repo-${i}`} className="line-input" type="url" {...field(i, 'repo')} placeholder="https://github.com/…" />
                  </div>
                </div>
                <label className="field-label" htmlFor={`pr-image-${i}`}>Image URL <span>(optional screenshot)</span></label>
                <input id={`pr-image-${i}`} className="line-input" type="url" {...field(i, 'image')} placeholder="https://…" />
                <label className="field-label" htmlFor={`pr-stack-${i}`}>Tech stack</label>
                <ChipInput id={`pr-stack-${i}`} values={p.stack} onChange={(stack) => update((d) => (d.projects[i].stack = stack))} placeholder="Add a tool…" />
                <EntryActions list="projects" i={i} length={list.projects.length} update={update} />
              </Setting>
            ))}

            <button type="button" className="text-button add-button" onClick={() => update((d) => d.projects.push({ ...EMPTY_PROJECT }))}>
              + Add project
            </button>
          </>
        )}
      </main>
      <Notice notice={notice} />
    </>
  )
}
