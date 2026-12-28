import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { isIdList, load, save } from './saved'

/** A localStorage that holds the given items. */
function fakeStorage(items: Record<string, string>) {
  return {
    getItem: (key: string) => items[key] ?? null,
    setItem: (key: string, value: string) => {
      items[key] = value
    },
  }
}

afterEach(() => vi.unstubAllGlobals())

describe('saved settings', () => {
  let items: Record<string, string>

  beforeEach(() => {
    items = {}
    vi.stubGlobal('localStorage', fakeStorage(items))
  })

  it('returns what was saved', () => {
    save('channels', [1002, 1003])
    expect(load('channels', isIdList, [])).toEqual([1002, 1003])
  })

  it('returns the default when nothing is saved', () => {
    expect(load('channels', isIdList, [1])).toEqual([1])
  })

  it.each(['', '[1002', 'null', '{}', '"1002"', '["1002"]', '[1002, null]'])(
    'returns the default for the broken value %j',
    (value) => {
      items.channels = value
      expect(load('channels', isIdList, [])).toEqual([])
    },
  )

  it('keeps the other settings when one is broken', () => {
    items.broken = '['
    items.channels = '[1002]'
    expect(load('broken', isIdList, [])).toEqual([])
    expect(load('channels', isIdList, [])).toEqual([1002])
  })
})

describe('blocked storage', () => {
  it('uses the default and saves nothing when calls fail', () => {
    const refuse = () => {
      throw new Error('blocked')
    }
    vi.stubGlobal('localStorage', { getItem: refuse, setItem: refuse })
    expect(load('channels', isIdList, [])).toEqual([])
    expect(() => save('channels', [1002])).not.toThrow()
  })

  it('does the same when there is no storage at all', () => {
    vi.stubGlobal('localStorage', undefined)
    expect(load('channels', isIdList, [])).toEqual([])
    expect(() => save('channels', [1002])).not.toThrow()
  })
})
