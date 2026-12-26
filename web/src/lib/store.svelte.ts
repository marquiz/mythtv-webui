// The app's reactive state around GuideData. Components read `version` to
// re-render when the guide data changes.

import { ApiError, getDetails, getGuide, getMode, getUpcoming } from './api'
import type { Details, Mode, UpcomingReply } from './api.gen'
import { GuideData, programmeKey } from './guide-data'
import { GuideLoader } from './loader'
import { dayKey } from './time'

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
      this.loadError = e instanceof ApiError ? e : new ApiError(0, String(e))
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
