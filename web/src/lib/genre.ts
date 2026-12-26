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
