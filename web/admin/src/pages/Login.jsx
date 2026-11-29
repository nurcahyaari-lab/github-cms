import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api.js'

const TOKEN_URL = 'https://github.com/settings/tokens/new?scopes=repo&description=GitHub%20CMS'

// Login signs in with a GitHub username and personal access token, then sets up the
// blog repo if needed.
export default function Login({ onDone }) {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const [login, setLogin] = useState('')
  const [token, setToken] = useState('')
  const [step, setStep] = useState('idle') // idle | checking | provisioning
  const [error, setError] = useState(params.get('expired') ? 'Your session or GitHub token expired. Please sign in again.' : '')

  const submit = async (e) => {
    e.preventDefault()
    setError('')
    try {
      setStep('checking')
      await api('/auth/login', { method: 'POST', body: { login, token } })
      // Set up the repo only when something is missing, so a sign in doesn't add a commit.
      const status = await api('/site/status')
      if (!status.provisioned || status.pages?.build_type !== 'legacy') {
        setStep('provisioning')
        await api('/site/provision', { method: 'POST' })
      }
      await onDone()
      navigate('/', { replace: true })
    } catch (err) {
      setError(err.message)
      setStep('idle')
    }
  }

  return (
    <main className="login">
      <form onSubmit={submit}>
        <p className="wordmark">GitHub CMS</p>
        <h1>Welcome back.</h1>
        <p className="login-lead">
          Sign in with your GitHub username and a token. Your posts are saved to{' '}
          <strong>{login.trim().replace(/^@/, '') || '<username>'}.github.io</strong> and published with GitHub Pages.
        </p>

        <label className="field-label" htmlFor="login">GitHub username</label>
        <input
          id="login"
          className="line-input"
          type="text"
          value={login}
          onChange={(e) => setLogin(e.target.value)}
          placeholder="octocat"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          autoFocus
          required
        />

        <label className="field-label" htmlFor="token">Personal access token</label>
        <input
          id="token"
          className="line-input"
          type="password"
          value={token}
          onChange={(e) => setToken(e.target.value)}
          placeholder="ghp_…"
          autoComplete="current-password"
          required
        />
        <p className="hint">
          <a href={TOKEN_URL} target="_blank" rel="noopener noreferrer">Create a classic token</a> with the{' '}
          <code>repo</code> scope. It is encrypted and kept on this server.
        </p>

        {error && <p className="error-text" role="alert">{error}</p>}

        <button className="pill pill-dark" disabled={step !== 'idle' || !login.trim() || !token}>
          {step === 'checking' && 'Checking token…'}
          {step === 'provisioning' && 'Setting up your blog…'}
          {step === 'idle' && 'Sign in'}
        </button>
      </form>
    </main>
  )
}
