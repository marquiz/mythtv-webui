import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api'
import { en, type SeriesMatch } from './en'
import { fi } from './fi'
import { i18n, isLanguage, pickLanguage } from './index.svelte'

describe('pickLanguage', () => {
  it('takes the first supported language', () => {
    expect(pickLanguage(['fi-FI', 'en-US'])).toBe('fi')
    expect(pickLanguage(['en-GB', 'fi'])).toBe('en')
    expect(pickLanguage(['sv-SE', 'FI'])).toBe('fi')
  })

  it('falls back to English', () => {
    expect(pickLanguage([])).toBe('en')
    expect(pickLanguage(['sv', 'fil-PH', 'constructor'])).toBe('en')
  })
})

describe('the saved language', () => {
  afterEach(() => vi.unstubAllGlobals())

  /** Starts the module again with a saved value, in a Finnish browser. */
  async function start(saved: string | null) {
    const setItem = vi.fn()
    vi.stubGlobal('localStorage', { getItem: () => saved, setItem })
    vi.stubGlobal('navigator', { languages: ['fi-FI'] })
    vi.resetModules()
    const module = await import('./index.svelte')
    return { i18n: module.i18n, setItem }
  }

  it('wins over the browser', async () => {
    const { i18n } = await start('"en"')
    expect(i18n.language).toBe('en')
  })

  it.each([null, 'null', '"sv"', '"toString"', '5', '{'])('is ignored when it is %j', async (saved) => {
    const { i18n } = await start(saved)
    expect(i18n.choice).toBeNull()
    expect(i18n.language).toBe('fi')
  })

  it('is saved, and can be given up', async () => {
    const { i18n, setItem } = await start(null)
    i18n.choose('en')
    expect(i18n.t.common.now).toBe('Now')
    expect(setItem).toHaveBeenLastCalledWith('language', '"en"')
    i18n.choose(null)
    expect(i18n.t.common.now).toBe('Nyt')
    expect(setItem).toHaveBeenLastCalledWith('language', 'null')
  })
})

describe('sentences', () => {
  const series = (values: SeriesMatch['values']): SeriesMatch => ({
    title: 'Granite Bay',
    values,
    channel: 'Aurora One',
    weekday: 5,
    time: '21.00',
  })

  it('tells what a series matches in English', () => {
    const { seriesMatch } = en.details
    expect(seriesMatch(series({}))).toBe('Matches by title: every showing of “Granite Bay” on any channel.')
    expect(seriesMatch(series({ thisChannel: true, thisTime: true }))).toBe(
      'Matches by title: every showing of “Granite Bay” on Aurora One, at 21.00.',
    )
    expect(seriesMatch(series({ oneShowing: true, thisEpisode: true, thisWeekday: true }))).toBe(
      'Matches by title: one showing of this episode of “Granite Bay” on any channel, on Fridays at 21.00.',
    )
  })

  it('tells what a series matches in Finnish', () => {
    const { seriesMatch } = fi.details
    expect(seriesMatch(series({}))).toBe(
      'Tallennetaan nimen perusteella kaikki ohjelman ”Granite Bay” lähetykset millä tahansa kanavalla.',
    )
    expect(seriesMatch(series({ oneShowing: true, thisEpisode: true, thisChannel: true, thisWeekday: true }))).toBe(
      'Tallennetaan nimen perusteella yksi ohjelman ”Granite Bay” tämän jakson lähetys kanavalla Aurora One perjantaisin klo 21.00.',
    )
  })

  it('uses the right weekday and number', () => {
    expect(en.options.thisWeekday(0, '9.00')).toBe('Only on Sundays at 9.00')
    expect(fi.options.thisWeekday(0, '9.00')).toBe('Vain sunnuntaisin klo 9.00')
    expect(fi.options.thisWeekday(6, '9.00')).toBe('Vain lauantaisin klo 9.00')
    expect([1, 2].map(en.search.matches)).toEqual(['1 match.', '2 matches.'])
    expect([1, 2].map(fi.search.matches)).toEqual(['1 osuma.', '2 osumaa.'])
  })
})

describe('errors', () => {
  it('are shown in the language of the UI, with the detail as it is', () => {
    const e = new ApiError(400, 'invalidRule', 'invalid rule', "Unknown column 'x'")
    i18n.choose('fi')
    expect(e.fullText).toBe("Virheellinen sääntö: Unknown column 'x'")
    i18n.choose('en')
    expect(e.fullText).toBe("The rule is not valid: Unknown column 'x'")
  })

  it('without a known code are shown as they came', () => {
    expect(new ApiError(502, undefined, 'Bad Gateway').fullText).toBe('Bad Gateway')
    expect(new ApiError(500, 'new' as 'internal', 'Something new').text).toBe('Something new')
  })
})

describe('isLanguage', () => {
  it('knows the supported ones', () => {
    expect(isLanguage('fi')).toBe(true)
    expect(isLanguage('sv')).toBe(false)
  })
})
