import { describe, expect, it } from 'vitest'
import type { GuideReply, Programme } from './api.gen'
import { GuideData, loadOrder } from './guide-data'
import { GuideLoader } from './loader'
import { addDays, dayKey, toISO } from './time'

const channels = [
  { id: 1, number: '1', name: 'Aurora One' },
  { id: 2, number: '2', name: 'Aurora Two' },
]

function prog(channelId: number, start: string, end: string, title: string): Programme {
  return { channelId, start, end, title, status: 'none' }
}

function reply(programmes: Programme[], dataEnd = '2026-12-31T22:00:00Z'): GuideReply {
  return { channels, programmes, updatedAt: '2026-12-25T16:00:00Z', stale: false, dataEnd }
}

// 23:30-00:30 local, crossing into 26.12.
const night = prog(1, '2026-12-25T21:30:00Z', '2026-12-25T22:30:00Z', 'Night')
const evening = prog(1, '2026-12-25T16:00:00Z', '2026-12-25T16:30:00Z', 'Evening')
const after = prog(1, '2026-12-25T16:30:00Z', '2026-12-25T17:00:00Z', 'After')
const morning = prog(1, '2026-12-26T06:00:00Z', '2026-12-26T07:00:00Z', 'Morning')

describe('GuideData', () => {
  it('keeps programmes crossing midnight once', () => {
    const g = new GuideData()
    g.setDay('2026-12-25', reply([evening, after, night]))
    g.setDay('2026-12-26', reply([night, morning]))
    expect(g.programmes(1).map((p) => p.title)).toEqual(['Evening', 'After', 'Night', 'Morning'])
    expect(g.loadedDays).toEqual(new Set(['2026-12-25', '2026-12-26']))
  })

  it('replaces a reloaded day and keeps the others', () => {
    const g = new GuideData()
    g.setDay('2026-12-25', reply([evening, after, night]))
    g.setDay('2026-12-26', reply([night, morning]))
    const recording = { ...evening, status: 'willRecord' as const }
    g.setDay('2026-12-25', reply([recording, night]))
    expect(g.programmes(1).map((p) => `${p.title}:${p.status}`)).toEqual([
      'Evening:willRecord',
      'Night:none',
      'Morning:none',
    ])
  })

  it('finds the programme airing at a time and the next one', () => {
    const g = new GuideData()
    g.setDay('2026-12-25', reply([evening, after, night]))
    const at = (s: string) => Date.parse(s)
    expect(g.at(1, at('2026-12-25T16:00:00Z'))?.title).toBe('Evening')
    expect(g.at(1, at('2026-12-25T16:29:59Z'))?.title).toBe('Evening')
    expect(g.at(1, at('2026-12-25T16:30:00Z'))?.title).toBe('After')
    expect(g.at(1, at('2026-12-25T18:00:00Z'))).toBeUndefined() // a gap
    expect(g.at(1, at('2026-12-25T15:00:00Z'))).toBeUndefined()
    expect(g.at(2, at('2026-12-25T16:00:00Z'))).toBeUndefined()
    expect(g.nextAfter(1, at('2026-12-25T16:10:00Z'))?.title).toBe('After')
    expect(g.nextAfter(1, at('2026-12-25T18:00:00Z'))?.title).toBe('Night')
    expect(g.nextAfter(1, at('2026-12-25T22:00:00Z'))).toBeUndefined()
  })

  it('lists programmes in a range', () => {
    const g = new GuideData()
    g.setDay('2026-12-25', reply([evening, after, night]))
    const titles = g
      .inRange(1, Date.parse('2026-12-25T16:15:00Z'), Date.parse('2026-12-25T21:30:00Z'))
      .map((p) => p.title)
    expect(titles).toEqual(['Evening', 'After'])
  })

  it('finds a programme by identity', () => {
    const g = new GuideData()
    g.setDay('2026-12-25', reply([evening]))
    expect(g.find(1, '2026-12-25T16:00:00Z')?.title).toBe('Evening')
    expect(g.find(1, '2026-12-25T16:00:01Z')).toBeUndefined()
  })
})

describe('loadOrder', () => {
  it('loads the day in view first, then by distance', () => {
    const now = new Date('2026-12-25T16:00:00Z')
    const view = new Date('2026-12-27T18:00:00Z')
    expect(loadOrder(view, now, Date.parse('2026-12-29T22:00:00Z'))).toEqual([
      '2026-12-27',
      '2026-12-26',
      '2026-12-28',
      '2026-12-25',
      '2026-12-29',
      '2026-12-24',
    ])
  })

  it('loads only the day in view before the data end is known', () => {
    const now = new Date('2026-12-25T16:00:00Z')
    expect(loadOrder(now, now, 0)).toEqual(['2026-12-25', '2026-12-24'])
  })
})

describe('GuideLoader', () => {
  it('loads the day in view, then the rest, without duplicate requests', async () => {
    const requested: string[] = []
    const fetchGuide = async (from: Date, to: Date) => {
      requested.push(dayKey(from))
      expect(to.getTime()).toBe(addDays(from, 1).getTime())
      return reply([], '2026-12-27T22:00:00Z')
    }
    const g = new GuideData()
    let changes = 0
    const loader = new GuideLoader(g, fetchGuide, () => changes++)
    const now = new Date('2026-12-25T16:00:00Z')
    await Promise.all([loader.loadAll(now, now), loader.loadDay('2026-12-25')])
    expect(requested).toEqual(['2026-12-25', '2026-12-24', '2026-12-26', '2026-12-27'])
    expect(changes).toBe(4)

    await loader.loadAll(now, now)
    expect(requested).toHaveLength(4)
    await loader.loadDay('2026-12-25', true)
    expect(requested).toHaveLength(5)
  })

  it('throws when the day in view fails', async () => {
    const loader = new GuideLoader(new GuideData(), () => Promise.reject(new Error('down')), () => {})
    const now = new Date()
    await expect(loader.loadAll(now, now)).rejects.toThrow('down')
  })

  it('asks for UTC times', async () => {
    let from = ''
    const loader = new GuideLoader(
      new GuideData(),
      async (f) => {
        from = toISO(f)
        return reply([], '2026-12-25T22:00:00Z')
      },
      () => {},
    )
    await loader.loadDay('2026-12-25')
    expect(from).toBe('2026-12-24T22:00:00Z')
  })
})
