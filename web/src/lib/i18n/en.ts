// The texts of the UI in English. The other languages have the same type, so
// a missing text is a type error. Write whole sentences rather than parts, as
// languages inflect and order words differently.

import type { ErrorCode, Repeats, RuleType, Status } from '../api.gen'
import type { GenreFilter } from '../genre'
import type { OptionValues } from '../options'

/** Errors found in the browser. */
export type ClientErrorCode = 'offline' | 'busy'

/** What "Record series" would record. */
export interface SeriesMatch {
  title: string
  values: OptionValues
  channel: string
  /** 0 is Sunday. */
  weekday: number
  time: string
}

const onWeekdays = ['Sundays', 'Mondays', 'Tuesdays', 'Wednesdays', 'Thursdays', 'Fridays', 'Saturdays']

const status: Record<Status, string> = {
  none: '',
  willRecord: 'Will record',
  recording: 'Recording now',
  conflict: 'Conflict',
  skipped: "Won't record",
}

const genres: Record<GenreFilter, string> = {
  film: 'Film & drama',
  entertainment: 'Entertainment',
  news: 'News',
  factual: 'Factual',
  sports: 'Sports',
  kids: 'Kids',
  culture: 'Music & arts',
  none: 'No type',
}

const rules: Record<RuleType, string> = {
  '': '',
  single: 'Single Record',
  daily: 'Record Daily',
  all: 'Record All',
  weekly: 'Record Weekly',
  one: 'Record One',
  override: 'Override',
  dontRecord: "Don't Record",
  template: 'Template',
  other: 'Other rule',
}

const repeats: Record<Repeats, string> = {
  none: "Don't skip",
  subtitle: 'Subtitle',
  description: 'Description',
  subtitleAndDescription: 'Subtitle and description',
  subtitleThenDescription: 'Subtitle, or else description',
}

const errors: Record<ErrorCode | ClientErrorCode, string> = {
  offline: 'The server is unreachable',
  busy: 'Another change is being made',
  unreachable: 'MythTV is unreachable',
  timeout: 'MythTV did not respond in time',
  backend: 'MythTV returned an error',
  backendLogin: 'MythTV refused the login',
  loginRequired: 'Login required',
  unknownHost: 'The guide cannot be used with this hostname',
  crossOrigin: 'The request came from another site',
  writesDisabled: 'Scheduling is disabled',
  expressionsDisabled: 'Own expressions are not allowed',
  invalidRequest: 'The request is not valid. Try to reload the page',
  invalidOption: 'A recording option is not valid',
  invalidRule: 'The rule is not valid',
  notFound: 'Not found',
  programmeEnded: 'The programme has ended',
  hasRule: 'The programme already has a recording rule',
  notRecurring: 'The programme is not a part of a recorded series',
  notRemovable: 'This type of rule can only be changed in MythTV',
  ruleExists: 'A rule already records these',
  notLoaded: 'The guide data is not loaded yet',
  internal: 'Internal error of the server',
}

export const en = {
  status,
  genres,
  rules,
  repeats,
  errors,

  common: {
    back: 'Back to the guide',
    close: 'Close',
    dismiss: 'Dismiss',
    loading: 'Loading…',
    now: 'Now',
    retry: 'Retry',
    undo: 'Undo',
    channel: (id: number) => `Channel ${id}`,
    daysLoading: 'Some days are still loading.',
    disabled: 'Scheduling disabled',
  },

  app: {
    title: 'TV Guide',
    cannotLoad: 'Cannot load the guide',
    loading: 'Loading the guide…',
    noDataAfter: (time: string) => `No guide data after ${time}`,
    noDataBefore: (time: string) => `No guide data before ${time}`,
  },

  topBar: {
    replay: 'Replay',
    replayHint: 'Showing saved data, moved to today',
    search: 'Search',
    upcoming: 'Upcoming',
    conflicts: (n: number): string => (n === 1 ? 'conflict' : 'conflicts'),
    settings: 'Settings',
    time: 'Time of day',
  },

  freshness: {
    updated: (time: string) => `Updated ${time}`,
    stale: 'Stale',
    staleSince: (age: string) => `Stale · updated ${age}`,
    justNow: 'just now',
    minutesAgo: (n: number) => `${n} min ago`,
    hoursAgo: (n: number) => `${n} h ago`,
  },

  guide: {
    time: 'Time',
    choose: 'Choose a programme',
    noProgramme: 'No programme',
    noProgrammes: 'No programmes for this day.',
    unknownChannel: 'Unknown channel',
  },

  upcoming: {
    failed: 'Could not load the upcoming recordings.',
    empty: 'Nothing is scheduled to record.',
    conflicts: 'Conflicts',
    recording: 'Recording now',
  },

  search: {
    label: 'Search by title',
    channels: 'Channels',
    types: 'Types',
    clear: 'Clear filters',
    record: 'Record everything matching…',
    idle: (letters: number) => `Type at least ${letters} letters of a title, or choose a filter.`,
    matches: (n: number) => (n === 1 ? '1 match.' : `${n} matches.`),
    tooMany: (n: number, shown: number) => `${n} matches, showing the first ${shown}.`,
    noneYet: 'No matches yet.',
    none: 'No upcoming programme matches.',
    noneFiltered: 'No upcoming programme matches with these filters.',
  },

  settings: {
    title: 'Settings',
    language: 'Language',
    automatic: 'Automatic',
    channels: 'Channels',
    note: 'Hidden channels are not shown in the guide on this device. MythTV is not changed.',
    hidden: 'Hidden',
    show: 'Show',
    allChannels: 'All channels',
    colours: 'Programme colours',
    coloursNote: 'Programmes that the channel sends without a type are grey.',
  },

  details: {
    repeat: 'Repeat',
    failed: (error: string) => `Could not load the details: ${error}`,
    confirmStop: (title: string, upcoming: number) => {
      const question = `Stop recording every showing of “${title}”?`
      if (upcoming === 0) return `${question} It has no upcoming recordings.`
      if (upcoming === 1) return `${question} 1 upcoming recording will be cancelled.`
      return `${question} ${upcoming} upcoming recordings will be cancelled.`
    },
    expression: 'It matches',
    keep: 'Keep',
    recordShowing: 'Record this showing',
    recordSeries: 'Record series',
    skip: "Don't record this showing",
    cancelRecording: 'Cancel recording',
    stopSeries: 'Stop recording series',
    undoSkip: 'Record this showing again',
    removeRule: 'Remove rule',
    openInMythTV: 'Open the rule in MythTV',
    showInGuide: 'Show in guide',
    showChannelDay: "Show channel's day",
    seriesMatch: ({ title, values, channel, weekday, time }: SeriesMatch) => {
      let text = values.oneShowing ? 'one showing' : 'every showing'
      if (values.thisEpisode) text += ' of this episode'
      text += ` of “${title}”`
      text += values.thisChannel ? ` on ${channel}` : ' on any channel'
      if (values.thisWeekday) text += `, on ${onWeekdays[weekday]} at ${time}`
      else if (values.thisTime) text += `, at ${time}`
      return `Matches by title: ${text}.`
    },
  },

  options: {
    more: 'More options',
    changed: (n: number) => `${n} changed`,
    failed: 'The options could not be loaded. Recording uses the defaults.',
    series: 'Series',
    any: 'Any recording',
    group: 'Group',
    thisChannel: (channel: string) => `Only on ${channel}`,
    thisTime: (time: string) => `Only at ${time}, any day`,
    thisWeekday: (weekday: number, time: string) => `Only on ${onWeekdays[weekday]} at ${time}`,
    thisEpisode: 'Only this episode',
    oneShowing: 'Record just one showing',
    repeats: 'Skip repeats by',
    keepAtMost: 'Keep at most',
    keepAll: 'All',
    keepNote: 'With a limit, the oldest recording is deleted to make room for a new one.',
    customRule: 'Custom rule…',
    startEarly: 'Start early',
    endLate: 'End late',
    priority: 'Priority',
    autoExpire: 'Delete when the disk is full',
  },

  rule: {
    title: 'Custom rule',
    kind: 'Record what',
    startsWith: 'Title starts with',
    contains: 'Title contains',
    ownExpression: 'An expression',
    name: 'Name',
    expression: 'Expression',
    expressionNote: 'An SQL condition for MythTV, such as',
    text: 'Text',
    channel: 'Channel',
    anyChannel: 'Any channel',
    recordOne: 'Record one match',
    recordAll: 'Record all matches',
    noPreview: 'There is no preview for an expression. The number of matches is shown after saving.',
    tooShort: (letters: number) => `Type at least ${letters} letters of the title.`,
    matches: (n: number) => {
      if (n === 0) return 'Matches no upcoming programme yet.'
      if (n === 1) return 'Matches about 1 upcoming programme.'
      return `Matches about ${n} upcoming programmes.`
    },
    tooMany: (n: number, shown: number) => `Matches about ${n} upcoming programmes, showing the first ${shown}.`,
  },

  change: {
    pending: 'Saved. MythTV is still updating its schedule.',
    saved: (matches: number) => {
      if (matches === 0) return 'Saved. No upcoming programmes match yet.'
      if (matches === 1) return 'Saved. It applies to 1 upcoming programme so far.'
      return `Saved. It applies to ${matches} upcoming programmes so far.`
    },
    notSaved: (error: string) => `Not saved: ${error}`,
  },
}

/** The texts in one language. */
export type Messages = typeof en
