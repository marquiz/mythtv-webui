// The view state lives in the URL hash, e.g.
//   #/guide?t=2026-12-25T18:00&ch=1005&p=1004@2026-12-25T11:25:00Z
// t is the selected local time, ch the channel in focus and p the open
// programme (channel ID @ UTC start). The search view also has its text, q,
// and its filters: genre, and on for the channels. The form for a custom rule
// has its text, the kind of match, m, and its channel, on.
// Layouts read and write this state, so
// resize, rotation, reload and back/forward restore it.

import type { MatchKind } from './api.gen'
import { isGenreFilter, type GenreFilter } from './genre'
import { localMinute, parseLocalMinute } from './time'

export type View = 'guide' | 'channel' | 'upcoming' | 'search' | 'rule' | 'settings'

const views: View[] = ['guide', 'channel', 'upcoming', 'search', 'rule', 'settings']
const matchKinds: MatchKind[] = ['startsWith', 'contains', 'expression']

export interface ProgrammeRef {
  channelId: number
  start: string
}

export interface ViewState {
  view: View
  /** Selected time; null means now. */
  t: Date | null
  ch: number | null
  p: ProgrammeRef | null
  /** The text searched for, or of a custom rule. */
  q: string
  /** How a custom rule matches. */
  match: MatchKind
  /** The genres searched for; empty means all. */
  genres: GenreFilter[]
  /** The channels searched, or the one of a custom rule; empty means all. */
  on: number[]
}

export function defaultState(): ViewState {
  return { view: 'guide', t: null, ch: null, p: null, q: '', match: 'startsWith', genres: [], on: [] }
}

function parseIds(list: string): number[] {
  return list
    .split(',')
    .map(Number)
    .filter((id) => Number.isInteger(id) && id > 0)
}

export function parseHash(hash: string): ViewState {
  const s = defaultState()
  const m = /^#\/([a-z]+)(?:\?(.*))?$/.exec(hash)
  if (!m) return s
  if (views.includes(m[1] as View)) s.view = m[1] as View
  const q = new URLSearchParams(m[2] ?? '')
  const t = q.get('t')
  if (t) s.t = parseLocalMinute(t)
  const ch = Number(q.get('ch'))
  if (Number.isInteger(ch) && ch > 0) s.ch = ch
  const p = /^(\d+)@(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z)$/.exec(q.get('p') ?? '')
  if (p) s.p = { channelId: Number(p[1]), start: p[2] }
  if (s.view === 'search' || s.view === 'rule') {
    s.q = q.get('q') ?? ''
    s.on = parseIds(q.get('on') ?? '')
  }
  if (s.view === 'search') s.genres = (q.get('genre') ?? '').split(',').filter(isGenreFilter)
  const match = q.get('m') as MatchKind
  if (s.view === 'rule' && matchKinds.includes(match)) s.match = match
  return s
}

export function formatHash(s: ViewState): string {
  // Built by hand to keep ":", "@" and "," readable in the URL.
  const parts: string[] = []
  if (s.view === 'rule') parts.push(`m=${s.match}`)
  if ((s.view === 'search' || s.view === 'rule') && s.q) parts.push(new URLSearchParams({ q: s.q }).toString())
  if (s.view === 'search' && s.genres.length > 0) parts.push(`genre=${s.genres.join(',')}`)
  if ((s.view === 'search' || s.view === 'rule') && s.on.length > 0) parts.push(`on=${s.on.join(',')}`)
  if (s.t) parts.push(`t=${localMinute(s.t)}`)
  if (s.ch) parts.push(`ch=${s.ch}`)
  if (s.p) parts.push(`p=${s.p.channelId}@${s.p.start}`)
  return `#/${s.view}${parts.length ? '?' + parts.join('&') : ''}`
}

/** The browser history, behind an interface so it can be faked in tests. */
export interface History {
  hash(): string
  push(hash: string): void
  replace(hash: string): void
  back(): void
  onPop(cb: () => void): void
}

export function browserHistory(): History {
  return {
    hash: () => location.hash,
    push: (h) => history.pushState(null, '', h),
    replace: (h) => history.replaceState(null, '', h),
    back: () => history.back(),
    onPop: (cb) => window.addEventListener('popstate', cb),
  }
}

/**
 * Router keeps the view state and the URL in step. Opening details pushes a
 * history entry, so back closes them; other changes, such as scrubbing the
 * time, replace the current entry.
 */
export class Router {
  state: ViewState
  private h: History
  private onChange: (s: ViewState) => void
  /** Set while the open details were opened with a push. */
  private pushedDetails = false
  /** Set while closing details, until the browser has gone back. */
  private closing = false

  constructor(h: History, onChange: (s: ViewState) => void) {
    this.h = h
    this.onChange = onChange
    this.state = parseHash(h.hash())
    h.onPop(() => {
      const last = this.state
      this.state = parseHash(h.hash())
      if (this.pushedDetails && last.p && !this.state.p && last.view === this.state.view) {
        // The view may have been scrolled since the details were opened,
        // so keep its place instead of the older one in this entry.
        this.state = { ...last, p: null }
        h.replace(formatHash(this.state))
      }
      this.pushedDetails = false
      this.closing = false
      this.onChange(this.state)
    })
  }

  private set(s: ViewState, push: boolean) {
    this.state = s
    const hash = formatHash(s)
    if (push) this.h.push(hash)
    else this.h.replace(hash)
    this.onChange(s)
  }

  /** Changes the state in place, e.g. while scrubbing. */
  update(change: Partial<ViewState>) {
    this.set({ ...this.state, ...change }, false)
  }

  /** Moves to another view, as a new history entry. */
  go(change: Partial<ViewState>) {
    this.pushedDetails = false
    this.set({ ...this.state, p: null, ...change }, true)
  }

  openDetails(p: ProgrammeRef) {
    const push = this.state.p === null
    this.set({ ...this.state, p }, push)
    if (push) this.pushedDetails = true
  }

  closeDetails() {
    if (this.state.p === null || this.closing) return
    if (this.pushedDetails) {
      // Going back fires a pop, which updates the state.
      this.closing = true
      this.h.back()
    } else {
      this.set({ ...this.state, p: null }, false)
    }
  }
}
