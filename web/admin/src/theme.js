// Color mode: "system", "light" or "dark". The choice is kept per browser.
const KEY = 'theme'

export function storedMode() {
  try {
    return localStorage.getItem(KEY) || 'system'
  } catch {
    return 'system'
  }
}

export function applyMode(mode) {
  try {
    if (mode === 'system') localStorage.removeItem(KEY)
    else localStorage.setItem(KEY, mode)
  } catch {
    // Storage can be blocked. The mode still applies to this page.
  }
  const dark = mode === 'dark' || (mode === 'system' && matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.dataset.theme = dark ? 'dark' : 'light'
}

export const nextMode = (mode) => ({ system: 'light', light: 'dark', dark: 'system' })[mode] ?? 'system'
