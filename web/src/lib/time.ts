// Local-time helpers. The API uses ISO-8601 UTC; everything shown uses the
// device time zone, a 24-hour clock and Finnish date formatting, with weekdays
// in the language of the UI. Local days are computed in the device time zone, so DST days are 23 or 25 hours long.

import { i18n } from './i18n/index.svelte'

const MINUTE = 60_000

const timeFormat = new Intl.DateTimeFormat('fi-FI', {
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})
const weekdayFormats = {
  en: new Intl.DateTimeFormat('en-GB', { weekday: 'short' }),
  fi: new Intl.DateTimeFormat('fi-FI', { weekday: 'short' }),
}
const dateFormat = new Intl.DateTimeFormat('fi-FI', { day: 'numeric', month: 'numeric' })

/** Formats the local time of day, e.g. "18.05". */
export function formatTime(t: Date): string {
  return timeFormat.format(t)
}

/** Formats the short name of the weekday, e.g. "Fri" or "pe". */
export function formatWeekday(t: Date): string {
  return weekdayFormats[i18n.language].format(t)
}

/** Formats a day for a day chip, e.g. "Fri 25.12." */
export function formatDay(t: Date): string {
  return `${formatWeekday(t)} ${dateFormat.format(t)}`
}

/** Formats a duration in minutes, e.g. "1 h 35 min". */
export function formatDuration(minutes: number): string {
  const m = Math.round(minutes)
  const h = Math.floor(m / 60)
  if (h === 0) return `${m} min`
  if (m % 60 === 0) return `${h} h`
  return `${h} h ${m % 60} min`
}

/** Returns the start of the local day containing t. */
export function dayStart(t: Date): Date {
  return new Date(t.getFullYear(), t.getMonth(), t.getDate())
}

/** Returns the start of the local day n days after the day containing t. */
export function addDays(t: Date, n: number): Date {
  return new Date(t.getFullYear(), t.getMonth(), t.getDate() + n)
}

/** Returns the local day containing t as "YYYY-MM-DD". */
export function dayKey(t: Date): string {
  const y = t.getFullYear()
  const m = String(t.getMonth() + 1).padStart(2, '0')
  const d = String(t.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

/** Parses a "YYYY-MM-DD" day key as the start of that local day. */
export function parseDayKey(key: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(key)
  if (!m) return null
  return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]))
}

/** Formats t as a local time "YYYY-MM-DDTHH:MM", as used in the URL. */
export function localMinute(t: Date): string {
  const h = String(t.getHours()).padStart(2, '0')
  const min = String(t.getMinutes()).padStart(2, '0')
  return `${dayKey(t)}T${h}:${min}`
}

/** Parses a local time "YYYY-MM-DDTHH:MM". */
export function parseLocalMinute(s: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(s)
  if (!m) return null
  const t = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]), Number(m[4]), Number(m[5]))
  return isNaN(t.getTime()) ? null : t
}

/** Returns the minutes from a to b. */
export function minutesBetween(a: Date, b: Date): number {
  return (b.getTime() - a.getTime()) / MINUTE
}

/** Returns t moved by the given number of minutes. */
export function addMinutes(t: Date, minutes: number): Date {
  return new Date(t.getTime() + minutes * MINUTE)
}

/** Returns the local day's length in hours: 24, or 23/25 on DST days. */
export function dayHours(t: Date): number {
  const start = dayStart(t)
  return minutesBetween(start, addDays(start, 1)) / 60
}

/**
 * Returns the hour marks of the local day containing t: the instant of each
 * full hour, in order. On the DST-end day the repeated hour appears twice;
 * on the DST-start day the skipped hour is missing.
 */
export function hourMarks(t: Date): Date[] {
  const start = dayStart(t)
  const end = addDays(start, 1)
  const marks: Date[] = []
  for (let m = start.getTime(); m < end.getTime(); m += 60 * MINUTE) {
    marks.push(new Date(m))
  }
  return marks
}

/** Parses an ISO-8601 time from the API. */
export function parseISO(s: string): Date {
  return new Date(s)
}

/** Formats t as ISO-8601 UTC without milliseconds, as the API expects. */
export function toISO(t: Date): string {
  return t.toISOString().replace(/\.\d{3}Z$/, 'Z')
}
