import { describe, expect, it } from 'vitest'
import type { Programme, Status } from './api.gen'
import { dayKey } from './time'
import { groupUpcoming } from './upcoming'

function prog(title: string, start: string, end: string, status: Status = 'willRecord'): Programme {
  return { channelId: 1, title, start, end, status }
}

describe('groupUpcoming', () => {
  const now = Date.parse('2026-12-25T16:05:00Z')

  it('puts recordings in progress first and groups the rest by local day', () => {
    const g = groupUpcoming(
      [
        prog('tonight', '2026-12-25T18:00:00Z', '2026-12-25T19:00:00Z'),
        prog('now', '2026-12-25T16:00:00Z', '2026-12-25T17:00:00Z', 'recording'),
        // 00:30 on 26.12. in Helsinki.
        prog('after midnight', '2026-12-25T22:30:00Z', '2026-12-25T23:00:00Z'),
        prog('tomorrow', '2026-12-26T18:00:00Z', '2026-12-26T19:00:00Z'),
      ],
      now,
    )
    expect(g.recording.map((p) => p.title)).toEqual(['now'])
    expect(g.days.map((d) => dayKey(d.day))).toEqual(['2026-12-25', '2026-12-26'])
    expect(g.days[0].programmes.map((p) => p.title)).toEqual(['tonight'])
    expect(g.days[1].programmes.map((p) => p.title)).toEqual(['after midnight', 'tomorrow'])
  })

  it('drops programmes that have ended', () => {
    const ended = prog('ended', '2026-12-25T15:00:00Z', '2026-12-25T16:05:00Z', 'recording')
    expect(groupUpcoming([ended], now)).toEqual({ recording: [], days: [] })
  })
})
