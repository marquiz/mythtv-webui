import { describe, expect, it } from 'vitest'
import { choose, countChanged, withCurrent } from './options'

describe('choose', () => {
  const defaults = { group: 'Default', endLate: 0, thisTime: false }

  it('keeps only what differs from the defaults', () => {
    let choice = choose({}, { group: 'Series' }, defaults)
    choice = choose(choice, { endLate: 10 }, defaults)
    choice = choose(choice, { oneShowing: true }, defaults)
    expect(choice).toEqual({ group: 'Series', endLate: 10, oneShowing: true })
    expect(countChanged(choice, ['endLate', 'oneShowing', 'priority'])).toBe(2)

    choice = choose(choice, { group: 'Default', oneShowing: false }, defaults)
    expect(choice).toEqual({ endLate: 10 })
  })

  it('can turn off what is on by default', () => {
    expect(choose({}, { thisTime: false, thisWeekday: true }, { thisTime: true })).toEqual({
      thisTime: false,
      thisWeekday: true,
    })
  })
})

describe('withCurrent', () => {
  it('adds a value that is not in the list', () => {
    expect(withCurrent([0, 5, 10], 7)).toEqual([0, 5, 7, 10])
    expect(withCurrent([0, 5, 10], 5)).toEqual([0, 5, 10])
    expect(withCurrent([0, 5, 10], undefined)).toEqual([0, 5, 10])
  })
})
