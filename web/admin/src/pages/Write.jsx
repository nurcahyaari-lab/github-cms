import { useCallback, useEffect, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api.js'
import Editor from '../components/Editor.jsx'
import PublishDialog from '../components/PublishDialog.jsx'
import TopBar from '../components/TopBar.jsx'
import ChipInput from '../components/ChipInput.jsx'
import { countTags } from '../tags.js'
import { Notice, useNotice } from '../components/Notice.jsx'

const EMPTY = { title: '', slug: '', summary: '', tags: [], draft: true, date: null, body: '' }

// Write is the editor page for a post or a page.
export default function Write({ me, collection }) {
  const { slug } = useParams()
  const isNew = !slug
  const navigate = useNavigate()
  const editor = useRef()
  const title = useRef()
  const [doc, setDoc] = useState(isNew ? EMPTY : null)
  const [loadError, setLoadError] = useState('')
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [publishing, setPublishing] = useState(false)
  const [menuOpen, setMenuOpen] = useState(false)
  const [notice, show] = useNotice()
  const [knownTags, setKnownTags] = useState([])

  // Tags used by other posts, offered as suggestions.
  useEffect(() => {
    if (collection !== 'posts') return
    api('/posts')
      .then((posts) => setKnownTags(countTags(posts).map(([tag]) => tag)))
      .catch(() => {})
  }, [collection])

  useEffect(() => {
    if (isNew) return
    api(`/${collection}/${slug}`)
      .then((a) => setDoc({ ...a, tags: a.tags ?? [] }))
      .catch((err) => setLoadError(err.message))
  }, [collection, slug, isNew])

  // Grow the title box with its text.
  useEffect(() => {
    const el = title.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = el.scrollHeight + 'px'
  }, [doc?.title])

  // Warn before leaving with unsaved changes.
  useEffect(() => {
    if (!dirty) return
    const onLeave = (e) => e.preventDefault()
    addEventListener('beforeunload', onLeave)
    return () => removeEventListener('beforeunload', onLeave)
  }, [dirty])

  const change = (fields) => {
    setDoc((d) => ({ ...d, ...fields }))
    setDirty(true)
  }

  const save = useCallback(
    async (draft) => {
      if (!doc.title.trim()) return show('Add a title first.', 'error')
      setSaving(true)
      try {
        const body = { ...doc, draft, body: editor.current.getMarkdown() }
        const saved = isNew
          ? await api(`/${collection}`, { method: 'POST', body })
          : await api(`/${collection}/${slug}`, { method: 'PUT', body })
        setDirty(false)
        setPublishing(false)
        show(draft ? 'Draft saved.' : 'Published. Your blog updates in about a minute.')
        if (isNew) navigate(`/${collection}/${saved.slug}`, { replace: true })
        else setDoc({ ...saved, tags: saved.tags ?? [] })
      } catch (err) {
        show(err.message, 'error')
      } finally {
        setSaving(false)
      }
    },
    [doc, isNew, collection, slug, navigate, show],
  )

  // Cmd/Ctrl + S saves and keeps the current draft state.
  useEffect(() => {
    const onKey = (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 's') {
        e.preventDefault()
        if (doc) save(doc.draft)
      }
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [doc, save])

  const remove = async () => {
    setMenuOpen(false)
    if (!confirm(`Delete "${doc.title}"? It stays in your Git history.`)) return
    try {
      await api(`/${collection}/${slug}`, { method: 'DELETE' })
      navigate(collection === 'posts' ? '/' : '/pages')
    } catch (err) {
      show(err.message, 'error')
    }
  }

  const status = saving ? 'Saving…' : dirty ? 'Unsaved changes' : doc?.draft ? `Draft in ${me.login}` : doc ? 'Published' : ''

  return (
    <>
      <TopBar me={me} status={status}>
        {doc && (
          <>
            <button type="button" className="pill pill-green pill-small" onClick={() => setPublishing(true)}>
              Publish
            </button>
            {!isNew && (
              <div className="menu">
                <button type="button" className="icon-button" aria-label="More actions" aria-expanded={menuOpen} onClick={() => setMenuOpen(!menuOpen)}>
                  <svg width="22" height="22" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="5" cy="12" r="1.5" /><circle cx="12" cy="12" r="1.5" /><circle cx="19" cy="12" r="1.5" /></svg>
                </button>
                {menuOpen && (
                  <div className="menu-popover" role="menu">
                    <button role="menuitem" type="button" onClick={() => { setMenuOpen(false); save(true) }}>Save as draft</button>
                    <button role="menuitem" type="button" className="danger" onClick={remove}>Delete {collection === 'posts' ? 'post' : 'page'}</button>
                  </div>
                )}
              </div>
            )}
          </>
        )}
      </TopBar>

      <main className="story">
        {loadError && <p className="error-text">{loadError}</p>}
        {!doc && !loadError && <p className="muted">Loading…</p>}
        {doc && (
          <>
            <textarea
              ref={title}
              className="story-title"
              rows="1"
              value={doc.title}
              onChange={(e) => change({ title: e.target.value.replace(/\n/g, '') })}
              placeholder="Title"
              aria-label="Title"
            />
            {collection === 'posts' && (
              <ChipInput
                id="story-tags"
                className="story-tags"
                values={doc.tags}
                onChange={(tags) => change({ tags })}
                max={5}
                suggestions={knownTags}
                placeholder="Add tags to group this post (e.g. go, database)…"
              />
            )}
            <Editor ref={editor} initial={doc.body} onChange={() => setDirty(true)} />
          </>
        )}
      </main>

      {publishing && (
        <PublishDialog
          doc={doc}
          isNew={isNew}
          collection={collection}
          saving={saving}
          onChange={change}
          onPublish={save}
          onClose={() => setPublishing(false)}
        />
      )}
      <Notice notice={notice} />
    </>
  )
}
