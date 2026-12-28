// Leaving the page for the server's login, and coming back to the same view.

const KEY = 'login-view'
/** The page has stayed, e.g. as the user stopped the loading, after this. */
const LEAVE_TIMEOUT = 30_000

let leaving: Promise<never> | null = null

// The back button can bring the page back as it was left, still waiting.
function reloadRestored(e: PageTransitionEvent) {
  if (e.persisted) location.reload()
}

/**
 * Saves the view and goes to the login. The returned promise is pending while
 * the page is being replaced, so that the callers show no error meanwhile. It
 * is rejected if the page stays.
 */
export function goToLogin(): Promise<never> {
  if (leaving) return leaving
  leaving = new Promise((_, reject) => {
    setTimeout(() => {
      leaving = null
      reject(new Error('The login did not open'))
    }, LEAVE_TIMEOUT)
  })
  try {
    sessionStorage.setItem(KEY, location.hash)
  } catch {
    // Storage is blocked: the login leads to the default view.
  }
  window.addEventListener('pageshow', reloadRestored)
  location.replace('/auth/login')
  return leaving
}

/** Tells if the page is being replaced by the login. */
export function leavingForLogin(): boolean {
  return leaving !== null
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
