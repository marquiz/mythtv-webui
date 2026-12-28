import type { Genre } from './api.gen'

/** Genre names, in legend order. The colours are in app.css. */
export const genreLabels: Record<Exclude<Genre, ''>, string> = {
  film: 'Film & drama',
  entertainment: 'Entertainment',
  news: 'News',
  factual: 'Factual',
  sports: 'Sports',
  kids: 'Kids',
  culture: 'Music & arts',
}

/** A genre to search for, or "none" for programmes without one. */
export type GenreFilter = Exclude<Genre, ''> | 'none'

export const genreFilters: [GenreFilter, string][] = [
  ...(Object.entries(genreLabels) as [GenreFilter, string][]),
  ['none', 'No type'],
]

export function isGenreFilter(v: string): v is GenreFilter {
  return genreFilters.some(([genre]) => genre === v)
}
