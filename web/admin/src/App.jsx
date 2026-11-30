import { useCallback, useEffect, useState } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { api } from './api.js'
import Login from './pages/Login.jsx'
import Stories from './pages/Stories.jsx'
import Write from './pages/Write.jsx'
import Appearance from './pages/Appearance.jsx'
import Profile from './pages/Profile.jsx'
import Projects from './pages/Projects.jsx'
import SearchEngines from './pages/SearchEngines.jsx'
import Stats from './pages/Stats.jsx'

export default function App() {
  // undefined: loading, null: signed out
  const [me, setMe] = useState()

  const loadMe = useCallback(
    () =>
      api('/me')
        .then(setMe)
        .catch(() => setMe(null)),
    [],
  )
  useEffect(() => {
    loadMe()
  }, [loadMe])

  if (me === undefined) return <div className="splash" aria-busy="true" />
  if (!me) {
    return (
      <Routes>
        <Route path="/login" element={<Login onDone={loadMe} />} />
        <Route path="*" element={<Navigate to="/login" replace />} />
      </Routes>
    )
  }

  return (
    <Routes>
      <Route path="/" element={<Stories me={me} collection="posts" />} />
      <Route path="/pages" element={<Stories me={me} collection="pages" />} />
      {['posts', 'pages'].flatMap((c) => [
        <Route key={`${c}-new`} path={`/${c}/new`} element={<Write me={me} collection={c} />} />,
        <Route key={`${c}-edit`} path={`/${c}/:slug`} element={<Write me={me} collection={c} />} />,
      ])}
      <Route path="/appearance" element={<Appearance me={me} />} />
      <Route path="/profile" element={<Profile me={me} />} />
      <Route path="/projects" element={<Projects me={me} />} />
      <Route path="/search-engines" element={<SearchEngines me={me} />} />
      <Route path="/stats" element={<Stats me={me} />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
