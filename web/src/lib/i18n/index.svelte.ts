// The language of the UI: the user's choice, kept on this device, or else the
// browser's. Code that reads i18n.t while rendering follows a change.

import { load, save } from '../saved'
import { en, type Messages } from './en'
import { fi } from './fi'

export type Language = 'en' | 'fi'

const KEY = 'language'

const messages: Record<Language, Messages> = { en, fi }

/** The languages by their own names. */
export const languageNames: Record<Language, string> = { en: 'English', fi: 'Suomi' }

export function isLanguage(v: unknown): v is Language {
  return typeof v === 'string' && Object.hasOwn(messages, v)
}

/** Returns the first supported language of a list like ["fi-FI", "en"]. */
export function pickLanguage(preferred: readonly string[]): Language {
  for (const tag of preferred) {
    const language = tag.toLowerCase().split('-')[0]
    if (isLanguage(language)) return language
  }
  return 'en'
}

class I18n {
  /** The user's choice, or null to follow the browser. */
  choice = $state<Language | null>(load<Language | null>(KEY, isLanguage, null))
  language = $derived<Language>(this.choice ?? pickLanguage(navigator.languages))
  t = $derived<Messages>(messages[this.language])

  choose(language: Language | null) {
    this.choice = language
    save(KEY, language)
  }
}

export const i18n = new I18n()
