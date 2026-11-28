import { useEffect, useRef, useState } from 'react'
import { api } from '../api.js'
import TopBar from '../components/TopBar.jsx'
import Setting from '../components/Setting.jsx'
import ChipInput from '../components/ChipInput.jsx'
import Editor from '../components/Editor.jsx'
import EntryActions from '../components/EntryActions.jsx'
import { Notice, useNotice } from '../components/Notice.jsx'

const EMPTY_JOB = { role: '', company: '', period: '', description: '' }
const EMPTY_SCHOOL = { school: '', degree: '', period: '' }

// lists makes sure the list fields are arrays, even for an empty profile.
const lists = (p) => ({
  ...p,
  links: p.links ?? [],
  skills: p.skills ?? [],
  experience: p.experience ?? [],
  education: p.education ?? [],
})

// Profile edits the personal information shown on the blog's About page.
export default function Profile({ me }) {
  const [profile, setProfile] = useState(null)
  const [error, setError] = useState('')
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [importing, setImporting] = useState(false)
  // The bio editor only reads its first value; a new key loads a new bio (after an import).
  const [bioKey, setBioKey] = useState(0)
  const bio = useRef()
  const [notice, show] = useNotice()

  useEffect(() => {
    api('/profile')
      .then((p) => setProfile(lists(p)))
      .catch((err) => setError(err.message))
  }, [])

  const update = (fn) => {
    setProfile((p) => {
      const next = structuredClone(p)
      fn(next)
      return next
    })
    setDirty(true)
  }
  const text = (key) => ({ value: profile[key] ?? '', onChange: (e) => update((p) => (p[key] = e.target.value)) })

  const importFromGitHub = async () => {
    setImporting(true)
    try {
      setProfile(lists(await api('/profile/import', { method: 'POST' })))
      setBioKey((k) => k + 1)
      setDirty(true)
      show('Filled in from GitHub. Check it, then save.')
    } catch (err) {
      show(err.message, 'error')
    } finally {
      setImporting(false)
    }
  }

  const save = async () => {
    setSaving(true)
    try {
      const saved = await api('/profile', { method: 'PUT', body: { ...profile, bio: bio.current?.getMarkdown() ?? profile.bio } })
      setProfile(lists(saved))
      setDirty(false)
      show('Saved. Your About page updates in about a minute.')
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
        {!profile && !error && <p className="muted">Loading…</p>}
        {profile && (
          <>
            <div className="page-head">
              <h1>Profile</h1>
              <button type="button" className="pill pill-outline pill-small" onClick={importFromGitHub} disabled={importing}>
                {importing ? 'Importing…' : 'Import from GitHub'}
              </button>
            </div>
            <p className="page-intro">This is your About page. Turn it on or off under Appearance → Menu.</p>

            <Setting title="About you">
              <div className="avatar-row">
                {profile.avatar ? <img src={profile.avatar} alt="" width="72" height="72" /> : <span className="avatar-empty" aria-hidden="true" />}
                <div>
                  <label className="field-label" htmlFor="p-avatar">Photo URL</label>
                  <input id="p-avatar" className="line-input" type="url" {...text('avatar')} placeholder="https://…" />
                </div>
              </div>
              <label className="field-label" htmlFor="p-name">Name</label>
              <input id="p-name" className="line-input" {...text('name')} />
              <label className="field-label" htmlFor="p-headline">Headline</label>
              <input id="p-headline" className="line-input" {...text('headline')} placeholder="Backend engineer, writing about Go" />
              <div className="two-cols">
                <div>
                  <label className="field-label" htmlFor="p-location">Location</label>
                  <input id="p-location" className="line-input" {...text('location')} />
                </div>
                <div>
                  <label className="field-label" htmlFor="p-email">Email</label>
                  <input id="p-email" className="line-input" type="email" {...text('email')} />
                </div>
              </div>
            </Setting>

            <Setting title="Bio" hint="A few paragraphs about you. Select text to format it.">
              <div className="bio-editor">
                <Editor key={bioKey} ref={bio} initial={profile.bio} onChange={() => setDirty(true)} placeholder="Write about yourself…" className="story-body bio-body" />
              </div>
            </Setting>

            <Setting title="Links" hint="GitHub, LinkedIn, your website…">
              {profile.links.map((l, i) => (
                <div key={i} className="link-row">
                  <input className="line-input" aria-label="Label" value={l.label} placeholder="Label" onChange={(e) => update((p) => (p.links[i].label = e.target.value))} />
                  <input className="line-input" aria-label="URL" type="url" value={l.url} placeholder="https://…" onChange={(e) => update((p) => (p.links[i].url = e.target.value))} />
                  <button type="button" className="icon-button" aria-label="Remove link" onClick={() => update((p) => p.links.splice(i, 1))}>×</button>
                </div>
              ))}
              <button type="button" className="text-button add-button" onClick={() => update((p) => p.links.push({ label: '', url: '' }))}>+ Add link</button>
            </Setting>

            <Setting title="Experience" hint="Newest first.">
              {profile.experience.map((job, i) => (
                <div key={i} className="entry">
                  <div className="two-cols">
                    <input className="line-input" aria-label="Role" value={job.role} placeholder="Role" onChange={(e) => update((p) => (p.experience[i].role = e.target.value))} />
                    <input className="line-input" aria-label="Company" value={job.company} placeholder="Company" onChange={(e) => update((p) => (p.experience[i].company = e.target.value))} />
                  </div>
                  <input className="line-input" aria-label="Period" value={job.period} placeholder="2022 – now" onChange={(e) => update((p) => (p.experience[i].period = e.target.value))} />
                  <textarea className="line-input" rows="2" aria-label="Description" value={job.description} placeholder="What you did there" onChange={(e) => update((p) => (p.experience[i].description = e.target.value))} />
                  <EntryActions list="experience" i={i} length={profile.experience.length} update={update} />
                </div>
              ))}
              <button type="button" className="text-button add-button" onClick={() => update((p) => p.experience.push({ ...EMPTY_JOB }))}>+ Add experience</button>
            </Setting>

            <Setting title="Skills">
              <ChipInput id="p-skills" values={profile.skills} onChange={(skills) => update((p) => (p.skills = skills))} placeholder="Add a skill…" />
            </Setting>

            <Setting title="Education">
              {profile.education.map((ed, i) => (
                <div key={i} className="entry">
                  <input className="line-input" aria-label="School" value={ed.school} placeholder="School" onChange={(e) => update((p) => (p.education[i].school = e.target.value))} />
                  <div className="two-cols">
                    <input className="line-input" aria-label="Degree" value={ed.degree} placeholder="Degree" onChange={(e) => update((p) => (p.education[i].degree = e.target.value))} />
                    <input className="line-input" aria-label="Period" value={ed.period} placeholder="2014 – 2018" onChange={(e) => update((p) => (p.education[i].period = e.target.value))} />
                  </div>
                  <EntryActions list="education" i={i} length={profile.education.length} update={update} />
                </div>
              ))}
              <button type="button" className="text-button add-button" onClick={() => update((p) => p.education.push({ ...EMPTY_SCHOOL }))}>+ Add education</button>
            </Setting>
          </>
        )}
      </main>
      <Notice notice={notice} />
    </>
  )
}
