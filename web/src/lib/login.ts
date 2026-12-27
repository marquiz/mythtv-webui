// Leaving the page for the server's login, and coming back to the same view.

const KEY = 'login-view'

let leaving: Promise<never> | null = null

/**
 * Saves the view and goes to the login. The returned promise never settles, as
 * the page is being replaced: the callers show no error meanwhile.
 */
export function goToLogin(): Promise<never> {
  if (leaving) return leaving
  leaving = new Promise(() => {})
  try {
    sessionStorage.setItem(KEY, location.hash)
  } catch {
    // Storage is blocked: the login leads to the default view.
  }
  // The back button can bring the page back as it was left, still waiting.
  window.addEventListener('pageshow', (e) => {
    if (e.persisted) location.reload()
  })
  location.replace('/auth/login')
  return leaving
}

/** Restores the view saved before a login, unless the URL already has one. */
export function restoreView() {
  let hash: string | null = null
  try {
    hash = sessionStorage.getItem(KEY)
    sessionStorage.removeItem(KEY)
  } catch {
    // Storage is blocked.
  }
  if (hash && !location.hash) history.replaceState(null, '', hash)
}
