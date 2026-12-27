// Finds programmes by title in the guide data that the browser holds.

import type { Channel, MatchKind } from './api.gen'
import type { GuideData, Prog } from './guide-data'

/** Shorter searches would match nearly everything. */
export const MIN_QUERY = 2
/** The same for custom rules. The server has this limit too. */
export const MIN_RULE_TEXT = 3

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
  return find(data, channels, now, (title) => title.includes(wanted))
}

/**
 * Returns what a custom rule would match. MythTV's database may treat some
 * letters as equal, so this is approximate.
 */
export function matchTitles(data: GuideData, channels: Channel[], kind: MatchKind, text: string, now: number): Prog[] {
  const wanted = lower(text.trim())
  if (wanted.length < MIN_RULE_TEXT) return []
  if (kind === 'startsWith') return find(data, channels, now, (title) => title.startsWith(wanted))
  return find(data, channels, now, (title) => title.includes(wanted))
}

function find(data: GuideData, channels: Channel[], now: number, matches: (title: string) => boolean): Prog[] {
  const out: Prog[] = []
  for (const channel of channels) {
    for (const p of data.programmes(channel.id)) {
      if (p.endMs > now && matches(lower(fullTitle(p)))) out.push(p)
    }
  }
  // The sort is stable, so programmes that start together stay in channel order.
  return out.sort((a, b) => a.startMs - b.startMs)
}
