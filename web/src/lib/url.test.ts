import { describe, expect, it } from 'vitest'
import { defaultState, formatHash, parseHash, Router, type History, type ViewState } from './url'
import { parseLocalMinute } from './time'

describe('hash', () => {
  it('round-trips the full state', () => {
    const hash = '#/guide?t=2026-12-25T18:00&ch=1005&p=1004@2026-12-25T11:25:00Z'
    const s = parseHash(hash)
    expect(s.view).toBe('guide')
    expect(s.t?.toISOString()).toBe('2026-12-25T16:00:00.000Z')
    expect(s.ch).toBe(1005)
    expect(s.p).toEqual({ channelId: 1004, start: '2026-12-25T11:25:00Z' })
    expect(formatHash(s)).toBe(hash)
  })

  it('round-trips each view', () => {
    for (const view of ['guide', 'channel', 'upcoming', 'settings'] as const) {
      const s: ViewState = { ...defaultState(), view, t: parseLocalMinute('2026-12-26T20:00'), ch: 4 }
      expect(parseHash(formatHash(s))).toEqual(s)
    }
  })

  it('round-trips the search text', () => {
    for (const q of ['yö & päivä', '100% a+b #1?', "it's=x"]) {
      const s: ViewState = { ...defaultState(), view: 'search', q }
      expect(parseHash(formatHash(s))).toEqual(s)
    }
  })

  it('round-trips a custom rule', () => {
    const s: ViewState = { ...defaultState(), view: 'rule', q: 'Granite & Bay', match: 'contains' }
    expect(formatHash(s)).toBe('#/rule?m=contains&q=Granite+%26+Bay')
    expect(parseHash(formatHash(s))).toEqual(s)
    expect(parseHash('#/rule?m=junk').match).toBe('startsWith')
  })

  it('round-trips the search filters', () => {
    const hash = '#/search?q=bay&genre=film,none&on=1002,1003'
    const s = parseHash(hash)
    expect(s.genres).toEqual(['film', 'none'])
    expect(s.on).toEqual([1002, 1003])
    expect(formatHash(s)).toBe(hash)
  })

  it('ignores unknown filters', () => {
    const s = parseHash('#/search?genre=film,junk,&on=x,-1,1002,,1.5')
    expect(s.genres).toEqual(['film'])
    expect(s.on).toEqual([1002])
    expect(formatHash(parseHash('#/search?genre=junk&on='))).toBe('#/search')
  })

  it('has the channel of a custom rule, but no genre', () => {
    const s = parseHash('#/rule?m=contains&q=bay&genre=film&on=1002')
    expect(s.genres).toEqual([])
    expect(formatHash({ ...s, genres: ['film'] })).toBe('#/rule?m=contains&q=bay&on=1002')
  })

  it('has the search only in the search view', () => {
    const s: ViewState = { ...defaultState(), ch: 4, q: 'bay', genres: ['film'], on: [1002] }
    expect(formatHash(s)).toBe('#/guide?ch=4')
    expect(parseHash('#/guide?q=bay&genre=film&on=1002')).toEqual(defaultState())
  })

  it('defaults to the guide at now', () => {
    for (const hash of ['', '#', '#/', '#/nonsense', '#/guide?t=junk&ch=-1&p=x']) {
      const s = parseHash(hash)
      expect(s.t).toBeNull()
      expect(s.ch).toBeNull()
      expect(s.p).toBeNull()
      expect(s.view).toBe('guide')
    }
    expect(formatHash(parseHash(''))).toBe('#/guide')
  })
})

/** A fake history with a stack of entries. */
class FakeHistory implements History {
  entries: string[]
  index = 0
  private pop: () => void = () => {}

  constructor(initial: string) {
    this.entries = [initial]
  }
  hash() {
    return this.entries[this.index]
  }
  push(h: string) {
    this.entries = this.entries.slice(0, this.index + 1)
    this.entries.push(h)
    this.index++
  }
  replace(h: string) {
    this.entries[this.index] = h
  }
  back() {
    if (this.index > 0) {
      this.index--
      this.pop()
    }
  }
  forward() {
    if (this.index < this.entries.length - 1) {
      this.index++
      this.pop()
    }
  }
  onPop(cb: () => void) {
    this.pop = cb
  }
}

describe('Router', () => {
  const start = '#/guide?t=2026-12-25T20:00&ch=4'
  const p = { channelId: 4, start: '2026-12-25T18:00:00Z' }

  it('closes details on back and keeps the place', () => {
    const h = new FakeHistory(start)
    const r = new Router(h, () => {})
    r.openDetails(p)
    expect(h.entries).toHaveLength(2)
    expect(r.state.p).toEqual(p)

    h.back()
    expect(r.state.p).toBeNull()
    expect(r.state.ch).toBe(4)
    expect(formatHash(r.state)).toBe(start)

    h.forward()
    expect(r.state.p).toEqual(p)
  })

  it('closes pushed details by going back', () => {
    const h = new FakeHistory(start)
    const r = new Router(h, () => {})
    r.openDetails(p)
    r.closeDetails()
    expect(h.index).toBe(0)
    expect(r.state.p).toBeNull()
    expect(h.entries[0]).toBe(start)
  })

  it('keeps the place scrolled to while details were open', () => {
    const h = new FakeHistory(start)
    const r = new Router(h, () => {})
    r.openDetails(p)
    r.update({ t: parseLocalMinute('2026-12-25T23:00'), ch: 7 })
    r.closeDetails()
    expect(h.index).toBe(0)
    expect(h.entries[0]).toBe('#/guide?t=2026-12-25T23:00&ch=7')
    expect(formatHash(r.state)).toBe(h.entries[0])
  })

  it('replaces the entry while scrubbing', () => {
    const h = new FakeHistory(start)
    const changes: ViewState[] = []
    const r = new Router(h, (s) => changes.push(s))
    r.update({ t: parseLocalMinute('2026-12-25T21:30') })
    r.update({ t: parseLocalMinute('2026-12-25T22:00') })
    expect(h.entries).toEqual(['#/guide?t=2026-12-25T22:00&ch=4'])
    expect(changes).toHaveLength(2)
  })

  it('switching details while open does not stack entries', () => {
    const h = new FakeHistory(start)
    const r = new Router(h, () => {})
    r.openDetails(p)
    r.openDetails({ channelId: 5, start: '2026-12-25T19:00:00Z' })
    expect(h.entries).toHaveLength(2)
    h.back()
    expect(r.state.p).toBeNull()
  })

  it('closes details opened from a reloaded URL without leaving the app', () => {
    const h = new FakeHistory(start + '&p=4@2026-12-25T18:00:00Z')
    const r = new Router(h, () => {})
    expect(r.state.p).toEqual(p)
    r.closeDetails()
    expect(h.entries).toEqual([start])
    expect(r.state.p).toBeNull()
  })

  it('goes to another view as a new entry', () => {
    const h = new FakeHistory(start)
    const r = new Router(h, () => {})
    r.go({ view: 'channel', ch: 3 })
    expect(h.entries[1]).toBe('#/channel?t=2026-12-25T20:00&ch=3')
    h.back()
    expect(r.state.view).toBe('guide')
  })
})
