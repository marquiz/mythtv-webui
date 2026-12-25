import { describe, expect, it } from 'vitest'
import { hitArea, scrollLeftFor, tapCandidates, timeForScroll, xOf } from './grid'

const origin = Date.parse('2026-12-24T22:00:00Z')
const min = (m: number) => origin + m * 60_000

describe('grid geometry', () => {
  it('uses 4 px per minute', () => {
    expect(xOf(min(60), origin)).toBe(240)
  })

  it('round-trips scroll position and time', () => {
    const t = min(18 * 60 + 5)
    expect(timeForScroll(scrollLeftFor(t, origin), origin)).toBe(t)
    expect(scrollLeftFor(min(10), origin)).toBe(0)
  })

  it('extends the hit area of short programmes to 44 px', () => {
    expect(hitArea({ start: min(0), end: min(30) }, origin)).toEqual([0, 120])
    // 5 minutes = 20 px, centred at 10.
    expect(hitArea({ start: min(0), end: min(5) }, origin)).toEqual([-12, 32])
  })

  it('opens a lone short programme and offers a choice between short neighbours', () => {
    const long1 = { id: 'a', start: min(0), end: min(30) }
    const short1 = { id: 'b', start: min(30), end: min(35) } // 120-140 px, hit 108-152
    const short2 = { id: 'c', start: min(35), end: min(40) } // 140-160 px, hit 128-172
    const long2 = { id: 'd', start: min(40), end: min(90) }
    const row = [long1, short1, short2, long2]
    expect(tapCandidates(row, 115, origin).map((p) => p.id)).toEqual(['b'])
    expect(tapCandidates(row, 140, origin).map((p) => p.id)).toEqual(['b', 'c'])
    expect(tapCandidates(row, 165, origin).map((p) => p.id)).toEqual(['c'])
    expect(tapCandidates(row, 60, origin)).toEqual([])
  })
})
