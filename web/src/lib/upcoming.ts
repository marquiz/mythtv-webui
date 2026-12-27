// Groups lists of programmes for display: by local day, and in the upcoming
// list the recordings in progress first.

import type { Programme } from './api.gen'
import { dayKey, dayStart } from './time'

export interface ProgrammeDay {
  day: Date
  programmes: Programme[]
}

export interface UpcomingGroups {
  recording: Programme[]
  days: ProgrammeDay[]
}

/** Drops programmes that have ended since the list was fetched. */
export function notEnded(programmes: Programme[], now: number): Programme[] {
  return programmes.filter((p) => Date.parse(p.end) > now)
}

/** Groups programmes, which are sorted by start time, by local day. */
export function groupByDay(programmes: Programme[]): ProgrammeDay[] {
  const days: ProgrammeDay[] = []
  for (const p of programmes) {
    const start = new Date(p.start)
    let last = days.at(-1)
    if (!last || dayKey(last.day) !== dayKey(start)) {
      last = { day: dayStart(start), programmes: [] }
      days.push(last)
    }
    last.programmes.push(p)
  }
  return days
}

/** Groups recordings, which are sorted by start time. */
export function groupUpcoming(recordings: Programme[], now: number): UpcomingGroups {
  const current = notEnded(recordings, now)
  return {
    recording: current.filter((p) => p.status === 'recording'),
    days: groupByDay(current.filter((p) => p.status !== 'recording')),
  }
}
