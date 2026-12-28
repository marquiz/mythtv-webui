// The app's reactive state around GuideData. Components read `version` to
// re-render when the guide data changes.

import { addRule, ApiError, deleteRule, getDetails, getGuide, getMode, getUpcoming, toApiError } from './api'
import type { Details, Mode, RuleMatch, UpcomingReply, WriteReply } from './api.gen'
import { GuideData, programmeKey } from './guide-data'
import { i18n } from './i18n/index.svelte'
import { GuideLoader } from './loader'
import type { OptionValues } from './options'
import { dayKey } from './time'

/** A change to the recording schedule. */
export type Change =
  | { kind: 'recordShowing' | 'recordSeries'; channelId: number; start: string; options: OptionValues }
  | { kind: 'skip'; channelId: number; start: string }
  | { kind: 'customRule'; match: RuleMatch; options: OptionValues }
  | { kind: 'removeRule'; ruleId: number }

/** The message shown after a change. Failed changes can be retried. */
export interface Notice {
  /** Returns the text in the current language. */
  text: () => string
  retry?: Change
  /** The change that undoes the one made. */
  undo?: Change
}

/** Reload again this long after a change that MythTV had not applied yet. */
const PENDING_RELOAD = 65_000

function send(c: Change): Promise<WriteReply> {
  if (c.kind === 'removeRule') return deleteRule(c.ruleId)
  if (c.kind === 'skip') return addRule({ channelId: c.channelId, start: c.start, type: 'dontRecord' })
  const { oneShowing, ...options } = c.options
  if (c.kind === 'customRule') return addRule({ match: c.match, type: oneShowing ? 'one' : 'all', options })
  const programme = { channelId: c.channelId, start: c.start }
  if (c.kind === 'recordShowing') return addRule({ ...programme, type: 'single', options })
  return addRule({ ...programme, type: oneShowing ? 'one' : 'all', options })
}

export class Store {
  data = new GuideData()
  loader: GuideLoader
  /** Bumped on every change of data. */
  version = $state(0)
  mode = $state<Mode | null>(null)
  upcoming = $state<UpcomingReply | null>(null)
  /** Error of the first load, shown as a full-page error. */
  loadError = $state<ApiError | null>(null)
  /** Error of the last refresh; the last data stays visible. */
  refreshError = $state<unknown | null>(null)
  /** The change being made; only one is made at a time. */
  changing = $state<Change | null>(null)
  notice = $state<Notice | null>(null)
  /** Bumped when open details should be fetched again. */
  detailsVersion = $state(0)
  private details = new Map<string, Details>()

  constructor() {
    this.loader = new GuideLoader(this.data, getGuide, () => this.version++)
  }

  /** Loads the mode and the guide, the day in view first. */
  async start(viewDay: Date) {
    this.loadError = null
    this.loadUpcoming().catch((e) => (this.refreshError = e))
    try {
      this.mode = await getMode()
      await this.loader.loadAll(viewDay, new Date())
    } catch (e) {
      this.loadError = toApiError(e)
    }
  }

  /** Loads the day containing t and its neighbours, if not loaded yet. */
  ensureDay(viewDay: Date) {
    this.loader.loadAll(viewDay, new Date()).catch(() => {})
  }

  private async loadUpcoming() {
    this.upcoming = await getUpcoming()
  }

  /** Reloads the day in view and the upcoming list. */
  async refresh(viewDay: Date) {
    await Promise.all([this.loader.loadDay(dayKey(viewDay), true), this.loadUpcoming()])
    this.clearDetails()
  }

  /**
   * Makes a change, then reloads what it may affect. Returns the error if the
   * change failed.
   */
  async change(c: Change, viewDay: Date): Promise<ApiError | null> {
    if (this.changing) return new ApiError(0, 'busy', 'Another change is being made')
    this.changing = c
    this.notice = null
    try {
      const reply = await send(c)
      if (reply.pending) {
        this.notice = { text: () => i18n.t.change.pending }
        setTimeout(() => this.reloadSchedule(viewDay).catch(() => {}), PENDING_RELOAD)
      }
      if (reply.ruleId) {
        const undo: Change = { kind: 'removeRule', ruleId: reply.ruleId }
        const matches = reply.matches ?? 0
        this.notice = { text: () => i18n.t.change.saved(matches), undo }
      }
    } catch (e) {
      const err = toApiError(e)
      // The form for custom rules shows its errors itself.
      if (c.kind !== 'customRule') this.notice = { text: () => i18n.t.change.notSaved(err.fullText), retry: c }
      this.changing = null
      // The schedule has changed elsewhere: show its current state.
      if (err.status === 409) this.reloadSchedule(viewDay).catch(() => {})
      return err
    }
    try {
      await this.reloadSchedule(viewDay)
    } catch (e) {
      this.refreshError = e
    } finally {
      this.changing = null
    }
    return null
  }

  /** Reloads every status: the day in view first, the others after it. */
  private async reloadSchedule(viewDay: Date) {
    const view = dayKey(viewDay)
    await Promise.all([this.loader.reloadDay(view), this.loadUpcoming()])
    this.clearDetails()
    this.detailsVersion++
    this.reloadOtherDays(view).catch(() => {})
  }

  private async reloadOtherDays(view: string) {
    for (const day of [...this.data.loadedDays]) {
      if (day !== view) await this.loader.reloadDay(day)
    }
  }

  /** Returns a programme's details, fetched once when first opened. */
  async getDetails(channelId: number, start: string): Promise<Details> {
    const key = programmeKey({ channelId, start })
    const cached = this.details.get(key)
    if (cached) return cached
    const d = await getDetails(channelId, start)
    this.details.set(key, d)
    return d
  }

  /** Forgets fetched details, e.g. after a refresh. */
  clearDetails() {
    this.details.clear()
  }
}

export const store = new Store()
