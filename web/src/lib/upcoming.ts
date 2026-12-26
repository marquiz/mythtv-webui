// Groups the upcoming list for display: recordings in progress first, then
// the rest by local day.

import type { Programme } from './api.gen'
import { dayKey, dayStart } from './time'

export interface UpcomingDay {
  day: Date
  programmes: Programme[]
}

export interface UpcomingGroups {
  recording: Programme[]
  days: UpcomingDay[]
}

/** Drops programmes that have ended since the list was fetched. */
export function notEnded(programmes: Programme[], now: number): Programme[] {
  return programmes.filter((p) => Date.parse(p.end) > now)
}

/** Groups recordings, which are sorted by start time. */
export function groupUpcoming(recordings: Programme[], now: number): UpcomingGroups {
  const out: UpcomingGroups = { recording: [], days: [] }
  for (const p of notEnded(recordings, now)) {
    if (p.status === 'recording') {
      out.recording.push(p)
      continue
    }
    const start = new Date(p.start)
    let last = out.days.at(-1)
    if (!last || dayKey(last.day) !== dayKey(start)) {
      last = { day: dayStart(start), programmes: [] }
      out.days.push(last)
    }
    last.programmes.push(p)
  }
  return out
}
