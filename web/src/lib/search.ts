// Finds programmes by title, genre and channel in the guide data that the browser holds.

import type { Channel, MatchKind } from './api.gen'
import type { GenreFilter } from './genre'
import type { GuideData, Prog } from './guide-data'

/** Shorter searches would match nearly everything. */
export const MIN_QUERY = 2
/** The same for custom rules. The server has this limit too. */
export const MIN_RULE_TEXT = 3

/** What to search for. An empty list matches everything. */
export interface SearchFilter {
  /** A part of the title; ignored if shorter than MIN_QUERY. */
  q: string
  genres: GenreFilter[]
  /** Channel IDs. */
  on: number[]
}

/** Finnish rules, which keep ä and a apart. */
function lower(s: string): string {
  return s.toLocaleLowerCase('fi')
}

/** The title as MythTV has it, with the rating. */
function fullTitle(p: Prog): string {
  return p.rating ? `${p.title} (${p.rating})` : p.title
}

/**
 * Returns the programmes on the given channels that have not ended and match
 * the filter, by start time. Without a text or a filter there are none.
 */
export function searchGuide(data: GuideData, channels: Channel[], filter: SearchFilter, now: number): Prog[] {
  const text = lower(filter.q.trim())
  const wanted = text.length < MIN_QUERY ? '' : text
  if (!wanted && filter.genres.length === 0 && filter.on.length === 0) return []
  const searched = filter.on.length > 0 ? channels.filter((c) => filter.on.includes(c.id)) : channels
  const found = find(data, searched, now, (title) => title.includes(wanted))
  if (filter.genres.length === 0) return found
  return found.filter((p) => filter.genres.includes(p.genre || 'none'))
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
