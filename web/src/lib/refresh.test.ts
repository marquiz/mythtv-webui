import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from './i18n/index.svelte'
import { describeFreshness, Refresher, REFRESH_INTERVAL, type PageVisibility } from './refresh'

class FakePage implements PageVisibility {
  visibilityState: DocumentVisibilityState = 'visible'
  private cbs: (() => void)[] = []
  addEventListener(_: 'visibilitychange', cb: () => void) {
    this.cbs.push(cb)
  }
  removeEventListener(_: 'visibilitychange', cb: () => void) {
    this.cbs = this.cbs.filter((c) => c !== cb)
  }
  set(state: DocumentVisibilityState) {
    this.visibilityState = state
    for (const cb of this.cbs) cb()
  }
}

describe('Refresher', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('refreshes every 5 minutes while visible', async () => {
    const refresh = vi.fn(() => Promise.resolve())
    const page = new FakePage()
    const r = new Refresher(refresh, () => {}, page)
    r.start()
    await vi.advanceTimersByTimeAsync(REFRESH_INTERVAL - 1)
    expect(refresh).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(refresh).toHaveBeenCalledTimes(1)

    page.set('hidden')
    await vi.advanceTimersByTimeAsync(3 * REFRESH_INTERVAL)
    expect(refresh).toHaveBeenCalledTimes(1)
    r.stop()
  })

  it('refreshes when the page becomes visible after a while', async () => {
    const refresh = vi.fn(() => Promise.resolve())
    const page = new FakePage()
    const r = new Refresher(refresh, () => {}, page)
    r.start()

    page.set('hidden')
    page.set('visible') // right away: no refresh
    expect(refresh).not.toHaveBeenCalled()

    page.set('hidden')
    await vi.advanceTimersByTimeAsync(30 * 60_000)
    page.set('visible')
    expect(refresh).toHaveBeenCalledTimes(1)
    r.stop()
  })

  it('reports a failed refresh and clears it on success', async () => {
    let fail = true
    const refresh = vi.fn(() => (fail ? Promise.reject(new Error('unreachable')) : Promise.resolve()))
    const errors: (unknown | null)[] = []
    const r = new Refresher(refresh, (e) => errors.push(e), new FakePage())
    await r.run()
    expect(errors).toHaveLength(1)
    expect(String(errors[0])).toContain('unreachable')

    fail = false
    await r.run() // Retry
    expect(errors[1]).toBeNull()
  })

  it('shares one run between concurrent calls', async () => {
    let resolve = () => {}
    const refresh = vi.fn(() => new Promise<void>((r) => (resolve = r)))
    const r = new Refresher(refresh, () => {}, new FakePage())
    const a = r.run()
    const b = r.run()
    resolve()
    await Promise.all([a, b])
    expect(refresh).toHaveBeenCalledTimes(1)
  })
})

describe('describeFreshness', () => {
  beforeEach(() => i18n.choose('en'))

  const now = Date.parse('2026-12-25T16:17:00Z')

  it('shows the update time when fresh', () => {
    expect(describeFreshness('2026-12-25T16:05:00Z', false, false, now)).toEqual({
      stale: false,
      label: 'Updated 18.05',
    })
  })

  it('shows the age when the server data is stale', () => {
    expect(describeFreshness('2026-12-25T16:05:00Z', true, false, now)).toEqual({
      stale: true,
      label: 'Stale · updated 12 min ago',
    })
  })

  it('shows the age when a request failed', () => {
    expect(describeFreshness('2026-12-25T13:05:00Z', false, true, now).label).toBe('Stale · updated 3 h ago')
    expect(describeFreshness('2026-12-25T16:16:50Z', false, true, now).label).toBe('Stale · updated just now')
  })
})
