// Periodic refresh of the data in view, and how fresh it is.

import { i18n } from './i18n/index.svelte'
import { formatTime } from './time'

export const REFRESH_INTERVAL = 5 * 60_000
/** A page that becomes visible refreshes unless it did so this recently. */
const VISIBLE_MIN_AGE = 30_000

/** The parts of document the refresher needs, so tests can fake them. */
export interface PageVisibility {
  visibilityState: DocumentVisibilityState
  addEventListener(type: 'visibilitychange', cb: () => void): void
  removeEventListener(type: 'visibilitychange', cb: () => void): void
}

/**
 * Refresher calls refresh every interval and when the page becomes visible
 * again. Errors are reported through onError and cleared on success.
 */
export class Refresher {
  private timer: ReturnType<typeof setInterval> | null = null
  private last = 0
  private running: Promise<void> | null = null
  private refresh: () => Promise<void>
  private onError: (e: unknown | null) => void
  private page: PageVisibility
  private interval: number
  private now: () => number

  constructor(
    refresh: () => Promise<void>,
    onError: (e: unknown | null) => void,
    page: PageVisibility,
    interval = REFRESH_INTERVAL,
    now: () => number = Date.now,
  ) {
    this.refresh = refresh
    this.onError = onError
    this.page = page
    this.interval = interval
    this.now = now
  }

  private onVisibility = () => {
    if (this.page.visibilityState === 'visible' && this.now() - this.last >= VISIBLE_MIN_AGE) {
      this.run()
    }
  }

  start() {
    this.last = this.now()
    this.timer = setInterval(() => {
      if (this.page.visibilityState === 'visible') this.run()
    }, this.interval)
    this.page.addEventListener('visibilitychange', this.onVisibility)
  }

  stop() {
    if (this.timer) clearInterval(this.timer)
    this.timer = null
    this.page.removeEventListener('visibilitychange', this.onVisibility)
  }

  /** Refreshes now, e.g. from a Retry button. Concurrent calls share one run. */
  run(): Promise<void> {
    if (this.running) return this.running
    this.last = this.now()
    this.running = this.refresh()
      .then(() => this.onError(null))
      .catch((e) => this.onError(e))
      .finally(() => (this.running = null))
    return this.running
  }
}

export interface Freshness {
  stale: boolean
  label: string
}

/**
 * Describes the freshness of the data: when the server last loaded it from
 * MythTV, and whether that or the last request failed.
 */
export function describeFreshness(updatedAt: string, serverStale: boolean, failed: boolean, now: number): Freshness {
  const t = i18n.t.freshness
  if (!updatedAt) return { stale: failed, label: failed ? t.stale : '' }
  const updated = Date.parse(updatedAt)
  if (!serverStale && !failed) return { stale: false, label: t.updated(formatTime(new Date(updated))) }
  const minutes = Math.max(0, Math.round((now - updated) / 60_000))
  let age = t.minutesAgo(minutes)
  if (minutes >= 120) age = t.hoursAgo(Math.round(minutes / 60))
  else if (minutes < 1) age = t.justNow
  return { stale: true, label: t.staleSince(age) }
}
