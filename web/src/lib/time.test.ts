import { describe, expect, it } from 'vitest'
import { i18n } from './i18n/index.svelte'
import {
  addDays,
  dayHours,
  dayKey,
  dayStart,
  formatDay,
  formatDuration,
  formatTime,
  hourMarks,
  localMinute,
  parseDayKey,
  parseLocalMinute,
  toISO,
} from './time'

// The test script runs with TZ=Europe/Helsinki.

describe('time zone', () => {
  it('runs in Europe/Helsinki', () => {
    expect(Intl.DateTimeFormat().resolvedOptions().timeZone).toBe('Europe/Helsinki')
  })
})

describe('formatting', () => {
  it('shows UTC times in local time, 24-hour', () => {
    expect(formatTime(new Date('2026-12-25T16:00:00Z'))).toBe('18.00')
    expect(formatTime(new Date('2026-12-25T21:05:00Z'))).toBe('23.05')
    expect(formatTime(new Date('2026-12-25T22:30:00Z'))).toBe('00.30')
  })

  it('formats days with the weekday in the language of the UI', () => {
    const friday = new Date('2026-12-25T10:00:00Z')
    const monday = new Date('2026-12-28T10:00:00Z')
    i18n.choose('en')
    expect(formatDay(friday)).toBe('Fri 25.12.')
    expect(formatDay(monday)).toBe('Mon 28.12.')
    i18n.choose('fi')
    expect(formatDay(friday)).toBe('pe 25.12.')
    expect(formatDay(monday)).toBe('ma 28.12.')
  })

  it('formats durations', () => {
    expect(formatDuration(5)).toBe('5 min')
    expect(formatDuration(60)).toBe('1 h')
    expect(formatDuration(95)).toBe('1 h 35 min')
    expect(formatDuration(120.4)).toBe('2 h')
  })
})

describe('local days', () => {
  it('starts days at local midnight', () => {
    const t = new Date('2026-12-25T22:30:00Z') // 00:30 on 26.12. locally
    expect(dayKey(t)).toBe('2026-12-26')
    expect(dayStart(t).toISOString()).toBe('2026-12-25T22:00:00.000Z')
    expect(addDays(t, 1).toISOString()).toBe('2026-12-26T22:00:00.000Z')
  })

  it('has a 25-hour DST-end day with the repeated hour', () => {
    const t = new Date('2026-10-25T09:00:00Z')
    expect(dayHours(t)).toBe(25)
    expect(dayStart(t).toISOString()).toBe('2026-10-24T21:00:00.000Z')
    expect(addDays(t, 1).toISOString()).toBe('2026-10-25T22:00:00.000Z')
    const marks = hourMarks(t).map(formatTime)
    expect(marks).toHaveLength(25)
    expect(marks.slice(2, 6)).toEqual(['02.00', '03.00', '03.00', '04.00'])
  })

  it('has a 23-hour DST-start day without the skipped hour', () => {
    const t = new Date('2026-03-29T09:00:00Z')
    expect(dayHours(t)).toBe(23)
    const marks = hourMarks(t).map(formatTime)
    expect(marks).toHaveLength(23)
    expect(marks.slice(2, 4)).toEqual(['02.00', '04.00'])
  })

  it('round-trips day keys', () => {
    const d = parseDayKey('2026-10-25')!
    expect(dayKey(d)).toBe('2026-10-25')
    expect(d.toISOString()).toBe('2026-10-24T21:00:00.000Z')
    expect(parseDayKey('2026-1-5')).toBeNull()
  })
})

describe('URL times', () => {
  it('round-trips local minutes', () => {
    const t = parseLocalMinute('2026-12-25T18:00')!
    expect(toISO(t)).toBe('2026-12-25T16:00:00Z')
    expect(localMinute(t)).toBe('2026-12-25T18:00')
  })

  it('rejects malformed times', () => {
    expect(parseLocalMinute('2026-12-25 18:00')).toBeNull()
    expect(parseLocalMinute('tomorrow')).toBeNull()
  })
})
