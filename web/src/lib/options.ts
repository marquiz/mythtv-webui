// The recording options: their order, and which of them the user has changed.

import type { Option, RecordingOptions } from './api.gen'

/** What the user can choose: the options of a rule, and its type. */
export interface OptionValues extends RecordingOptions {
  /** Record one showing of the series instead of all. */
  oneShowing?: boolean
}

/** Options that apply to a series only, in the order of the UI. */
export const seriesOptions: Option[] = [
  'thisChannel',
  'thisTime',
  'thisWeekday',
  'thisEpisode',
  'oneShowing',
  'repeats',
  'keepAtMost',
  'customRule',
]

/** Options that compare with a programme. */
export const programmeOptions: Option[] = ['thisChannel', 'thisTime', 'thisWeekday', 'thisEpisode']

/** Options that apply to any recording, after the group. */
export const commonOptions: Option[] = ['startEarly', 'endLate', 'priority', 'autoExpire']

/** Returns the choice with a change made, without values equal to the defaults. */
export function choose(choice: OptionValues, change: OptionValues, defaults: RecordingOptions): OptionValues {
  const all: OptionValues = { ...choice, ...change }
  const base: OptionValues = { oneShowing: false, ...defaults }
  const entries = Object.entries(all).filter(([name, value]) => value !== base[name as keyof OptionValues])
  return Object.fromEntries(entries)
}

/** Returns how many of the given options the user has changed. */
export function countChanged(choice: OptionValues, options: Option[]): number {
  return options.filter((option) => option in choice).length
}

/** Returns the values for a select, with the current one added if missing. */
export function withCurrent(values: number[], current: number | undefined): number[] {
  if (current === undefined || values.includes(current)) return values
  return [...values, current].sort((a, b) => a - b)
}

/** What "Record series" matches with these options. */
export function describeSeries(title: string, values: OptionValues, channel: string, weekday: string, time: string): string {
  let text = values.oneShowing ? 'one showing' : 'every showing'
  if (values.thisEpisode) text += ' of this episode'
  text += ` of “${title}”`
  text += values.thisChannel ? ` on ${channel}` : ' on any channel'
  if (values.thisWeekday) text += `, on ${weekday}s at ${time}`
  else if (values.thisTime) text += `, at ${time}`
  return `Matches by title: ${text}.`
}
