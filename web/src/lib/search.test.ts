import { describe, expect, it } from 'vitest'
import type { Channel, Genre, Programme } from './api.gen'
import { GuideData } from './guide-data'
import { matchTitles, searchGuide, type SearchFilter } from './search'

const one: Channel = { id: 1, number: '1', name: 'One' }
const two: Channel = { id: 2, number: '2', name: 'Two' }
const now = Date.parse('2026-12-25T16:05:00Z')

function prog(channelId: number, title: string, start: string, end: string, rating?: string): Programme {
  return { channelId, title, rating, start: `2026-12-25T${start}:00Z`, end: `2026-12-25T${end}:00Z`, status: 'none' }
}

function guide(programmes: Programme[]): GuideData {
  const data = new GuideData()
  data.setDay('2026-12-25', {
    channels: [one, two],
    programmes,
    updatedAt: '2026-12-25T16:00:00Z',
    stale: false,
    dataEnd: '2026-12-25T22:00:00Z',
  })
  return data
}

function search(programmes: Programme[], filter: Partial<SearchFilter>, channels = [one, two]): Programme[] {
  return searchGuide(guide(programmes), channels, { q: '', genres: [], on: [], ...filter }, now)
}

function titles(programmes: Programme[], query: string, channels = [one, two]): string[] {
  return search(programmes, { q: query }, channels).map((p) => p.title)
}

describe('searchGuide', () => {
  it('matches a part of the title in any case', () => {
    const programmes = [prog(1, 'Granite Bay', '17:00', '18:00'), prog(1, 'Late News', '18:00', '19:00')]
    expect(titles(programmes, 'BAY')).toEqual(['Granite Bay'])
    expect(titles(programmes, ' bay ')).toEqual(['Granite Bay'])
    expect(titles(programmes, 'nothing')).toEqual([])
  })

  it('keeps Finnish letters apart', () => {
    const programmes = [prog(1, 'Yön ääni', '17:00', '18:00'), prog(1, 'Aanisen aallot', '18:00', '19:00')]
    expect(titles(programmes, 'ÄÄNI')).toEqual(['Yön ääni'])
    expect(titles(programmes, 'aani')).toEqual(['Aanisen aallot'])
  })

  it('matches the rating', () => {
    const programmes = [prog(1, 'Granite Bay', '17:00', '18:00', '12'), prog(1, 'Granite Bay', '18:00', '19:00', '7')]
    const found = search(programmes, { q: 'bay (12)' }, [one])
    expect(found.map((p) => p.rating)).toEqual(['12'])
  })

  it('needs two characters', () => {
    const programmes = [prog(1, 'Bay', '17:00', '18:00')]
    expect(titles(programmes, '')).toEqual([])
    expect(titles(programmes, 'b ')).toEqual([])
    expect(titles(programmes, 'ba')).toEqual(['Bay'])
  })

  it('leaves out programmes that have ended and channels not given', () => {
    const programmes = [
      prog(1, 'News ended', '15:00', '16:05'),
      prog(1, 'News on now', '16:05', '17:00'),
      prog(2, 'News on two', '17:00', '18:00'),
    ]
    expect(titles(programmes, 'news')).toEqual(['News on now', 'News on two'])
    expect(titles(programmes, 'news', [one])).toEqual(['News on now'])
  })

  it('sorts by start time, then by channel', () => {
    const programmes = [
      prog(1, 'News b', '18:00', '19:00'),
      prog(2, 'News a', '17:00', '18:00'),
      prog(2, 'News c', '18:00', '19:00'),
    ]
    expect(titles(programmes, 'news')).toEqual(['News a', 'News b', 'News c'])
  })
})

describe('searchGuide with filters', () => {
  const typed = (p: Programme, genre: Genre): Programme => ({ ...p, genre })
  const programmes = [
    typed(prog(1, 'Granite Bay', '17:00', '18:00'), 'film'),
    typed(prog(2, 'Bay Watchers', '17:30', '18:00'), 'factual'),
    typed(prog(1, 'Late News', '18:00', '19:00'), 'news'),
    prog(2, 'Bay Radio', '19:00', '20:00'),
    typed(prog(2, 'Old Film', '15:00', '16:00'), 'film'),
  ]
  const found = (filter: Partial<SearchFilter>, channels = [one, two]) =>
    search(programmes, filter, channels).map((p) => p.title)

  it('lists any of the genres without a text', () => {
    expect(found({ genres: ['film'] })).toEqual(['Granite Bay'])
    expect(found({ genres: ['film', 'news'] })).toEqual(['Granite Bay', 'Late News'])
  })

  it('finds programmes without a genre', () => {
    expect(found({ genres: ['none'] })).toEqual(['Bay Radio'])
  })

  it('lists any of the channels without a text', () => {
    expect(found({ on: [2] })).toEqual(['Bay Watchers', 'Bay Radio'])
    expect(found({ on: [1, 2] })).toHaveLength(4)
  })

  it('needs the text, a genre and a channel to match', () => {
    expect(found({ q: 'bay', genres: ['film', 'factual'] })).toEqual(['Granite Bay', 'Bay Watchers'])
    expect(found({ q: 'bay', on: [2] })).toEqual(['Bay Watchers', 'Bay Radio'])
    expect(found({ q: 'bay', genres: ['film', 'factual'], on: [2] })).toEqual(['Bay Watchers'])
  })

  it('ignores a text of one letter', () => {
    expect(found({ q: 'x', genres: ['news'] })).toEqual(['Late News'])
    expect(found({ q: 'x' })).toEqual([])
  })

  it('leaves out channels not given', () => {
    expect(found({ on: [1, 2] }, [one])).toEqual(['Granite Bay', 'Late News'])
  })
})

describe('matchTitles', () => {
  const data = guide([
    prog(1, 'Granite Bay', '17:00', '18:00', '7'),
    prog(2, 'Granite Bay', '17:00', '18:00', '12'),
    prog(2, 'The Granite Bay Story', '18:00', '19:00'),
  ])
  const count = (kind: 'startsWith' | 'contains', text: string, channels = [one, two]) =>
    matchTitles(data, channels, kind, text, now).length

  it('matches the start or any part of the title', () => {
    expect(count('startsWith', 'granite bay')).toBe(2)
    expect(count('contains', 'granite bay')).toBe(3)
    expect(count('startsWith', 'granite bay', [two])).toBe(1)
  })

  it('needs three characters, and has no wildcards', () => {
    expect(count('contains', 'ba')).toBe(0)
    expect(count('contains', 'gra%bay')).toBe(0)
  })
})
