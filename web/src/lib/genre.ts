import type { Genre } from './api.gen'

/** The genres, in legend order. The colours are in app.css. */
export const genres: Exclude<Genre, ''>[] = ['film', 'entertainment', 'news', 'factual', 'sports', 'kids', 'culture']

/** A genre to search for, or "none" for programmes without one. */
export type GenreFilter = Exclude<Genre, ''> | 'none'

export const genreFilters: GenreFilter[] = [...genres, 'none']

export function isGenreFilter(v: string): v is GenreFilter {
  return (genreFilters as string[]).includes(v)
}
