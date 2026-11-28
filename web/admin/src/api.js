export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.status = status
  }
}

// api calls the Go backend and returns the response data.
// The backend answers {"message", "data", "error"}. Failed calls throw ApiError.
// A FormData body is sent as a multipart form; anything else as JSON.
export async function api(path, { method = 'GET', body } = {}) {
  const form = body instanceof FormData
  const res = await fetch(`/api${path}`, {
    method,
    headers: body && !form ? { 'Content-Type': 'application/json' } : undefined,
    body: form ? body : body ? JSON.stringify(body) : undefined,
  })
  const json = await res.json().catch(() => ({}))
  // The session or the GitHub token expired: go back to the login page.
  // /me is how the app checks if anyone is signed in, so a 401 there is normal.
  if (res.status === 401 && path !== '/me' && !path.startsWith('/auth/')) {
    location.assign('/login?expired=1')
  }
  if (!res.ok) throw new ApiError(res.status, json.error || res.statusText)
  return json.data
}

// uploadImage commits an image to the blog repo and returns its URL, like /uploads/2026/11/1764316800123.png.
export async function uploadImage(file) {
  const body = new FormData()
  body.append('file', file)
  const { url } = await api('/media', { method: 'POST', body })
  return url
}
