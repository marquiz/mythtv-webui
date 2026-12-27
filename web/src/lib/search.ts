// Finds programmes by title in the guide data that the browser holds.

import type { Channel } from './api.gen'
import type { GuideData, Prog } from './guide-data'

/** Shorter searches would match nearly everything. */
export const MIN_QUERY = 2

/** Finnish rules, which keep ä and a apart. */
function lower(s: string): string {
  return s.toLocaleLowerCase('fi')
}

/** The title as MythTV has it, with the rating. */
function fullTitle(p: Prog): string {
  return p.rating ? `${p.title} (${p.rating})` : p.title
}

/**
 * Returns the programmes on the given channels that have not ended and whose
 * title contains the query, by start time.
 */
export function searchTitles(data: GuideData, channels: Channel[], query: string, now: number): Prog[] {
  const wanted = lower(query.trim())
  if (wanted.length < MIN_QUERY) return []
  const out: Prog[] = []
  for (const channel of channels) {
    for (const p of data.programmes(channel.id)) {
      if (p.endMs > now && lower(fullTitle(p)).includes(wanted)) out.push(p)
    }
  }
  // The sort is stable, so programmes that start together stay in channel order.
  return out.sort((a, b) => a.startMs - b.startMs)
}
