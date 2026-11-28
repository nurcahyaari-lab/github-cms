import { useEffect, useRef } from 'react'

// PublishDialog asks for the details readers see in lists: preview text, URL and date.
export default function PublishDialog({ doc, isNew, collection, saving, onChange, onPublish, onClose }) {
  const dialog = useRef()

  useEffect(() => {
    dialog.current?.showModal()
  }, [])

  return (
    <dialog ref={dialog} className="publish" onClose={onClose}>
      <button type="button" className="icon-button publish-close" onClick={onClose} aria-label="Close">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>

      <div className="publish-grid">
        <section>
          <h2>Story preview</h2>
          <p className="preview-title">{doc.title || 'Untitled'}</p>
          <label className="line-field">
            <textarea
              rows="3"
              value={doc.summary}
              onChange={(e) => onChange({ summary: e.target.value })}
              placeholder="Write a preview subtitle…"
            />
          </label>
          <p className="hint">Shown on the post list and in search results.</p>
        </section>

        <section>
          <h2>Details</h2>

          {collection === 'posts' && (
            <>
              <label className="field-label" htmlFor="date-input">Date</label>
              <input
                id="date-input"
                className="line-input"
                type="date"
                value={doc.date?.slice(0, 10) ?? ''}
                onChange={(e) => onChange({ date: e.target.value ? `${e.target.value}T00:00:00Z` : null })}
              />
            </>
          )}

          <label className="field-label" htmlFor="slug-input">URL</label>
          <div className="slug">
            <span>/{collection === 'posts' ? 'posts/' : ''}</span>
            <input
              id="slug-input"
              className="line-input"
              value={doc.slug}
              onChange={(e) => onChange({ slug: e.target.value })}
              disabled={!isNew}
              placeholder="from-the-title"
            />
          </div>
          {!isNew && <p className="hint">The URL can't change after the first publish.</p>}

          <div className="publish-actions">
            <button type="button" className="pill pill-green" disabled={saving} onClick={() => onPublish(false)}>
              {saving ? 'Publishing…' : 'Publish now'}
            </button>
            <button type="button" className="text-button" disabled={saving} onClick={() => onPublish(true)}>
              Save as draft
            </button>
          </div>
        </section>
      </div>
    </dialog>
  )
}
