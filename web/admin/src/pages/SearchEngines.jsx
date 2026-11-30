import { useRef, useState } from 'react'
import { api } from '../api.js'
import { useAsync } from '../useAsync.js'
import TopBar from '../components/TopBar.jsx'
import Setting from '../components/Setting.jsx'
import { Notice, useNotice } from '../components/Notice.jsx'

// SearchEngines keeps the files that prove to Google that you own the blog.
// Uploads and removals are committed right away; there is nothing to save.
export default function SearchEngines({ me }) {
  const files = useAsync(() => api('/site/verifications'))
  const config = useAsync(() => api('/site/config'))
  const [busy, setBusy] = useState(false)
  const [notice, show] = useNotice()
  const input = useRef()

  const siteURL = config.data?.url ?? ''

  const upload = async (e) => {
    const file = e.target.files?.[0]
    e.target.value = '' // so the same file can be picked again
    if (!file) return
    setBusy(true)
    try {
      const body = new FormData()
      body.append('file', file)
      const { name } = await api('/site/verifications', { method: 'POST', body })
      await files.reload()
      show(`Uploaded ${name}. Wait about a minute for your blog to update, then click Verify in Google Search Console.`)
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setBusy(false)
    }
  }

  const remove = async (name) => {
    if (!confirm(`Remove ${name}? Google may stop seeing you as the owner of the blog.`)) return
    setBusy(true)
    try {
      await api(`/site/verifications/${encodeURIComponent(name)}`, { method: 'DELETE' })
      await files.reload()
      show(`Removed ${name}.`)
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <TopBar me={me} />
      <main className="page page-narrow settings">
        <h1>Search engines</h1>
        <p className="page-intro">Prove to Google that the blog is yours, so you can see how it does in Google Search.</p>

        <Setting
          title="Google Search Console"
          hint="Keep the file even after Google says you're verified: Google checks it again from time to time."
          action={
            <button type="button" className="pill pill-outline pill-small" onClick={() => input.current.click()} disabled={busy}>
              {busy ? 'Working…' : 'Upload file'}
            </button>
          }
        >
          <ol className="steps">
            <li>
              In <a href="https://search.google.com/search-console" target="_blank" rel="noreferrer">Google Search Console</a>, add a{' '}
              <strong>URL prefix</strong> property for <code>{siteURL || 'your site URL'}</code>.
            </li>
            <li>Under <strong>HTML file</strong>, download the file, like <code>google1234abcd.html</code>.</li>
            <li>Upload it here, as it is.</li>
            <li>Wait about a minute, then click <strong>Verify</strong> in Google Search Console.</li>
          </ol>
          <input ref={input} type="file" accept=".html,text/html" hidden onChange={upload} />

          {files.error && <p className="error-text">{files.error.message}</p>}
          {files.data?.length === 0 && <p className="muted">No verification file yet.</p>}
          {files.data?.length > 0 && (
            <ul className="file-list">
              {files.data.map((f) => (
                <li key={f.name}>
                  {siteURL ? (
                    <a href={`${siteURL}/${f.name}`} target="_blank" rel="noreferrer"><code>{f.name}</code> ↗</a>
                  ) : (
                    <code>{f.name}</code>
                  )}
                  <button type="button" className="icon-button" aria-label={`Remove ${f.name}`} onClick={() => remove(f.name)} disabled={busy}>
                    ×
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Setting>
      </main>
      <Notice notice={notice} />
    </>
  )
}
