import { describe, expect, it } from 'vitest'
import type { Channel, Programme } from './api.gen'
import { GuideData } from './guide-data'
import { matchTitles, searchTitles } from './search'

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

function titles(programmes: Programme[], query: string, channels = [one, two]): string[] {
  return searchTitles(guide(programmes), channels, query, now).map((p) => p.title)
}

describe('searchTitles', () => {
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
    const found = searchTitles(guide(programmes), [one], 'bay (12)', now)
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
