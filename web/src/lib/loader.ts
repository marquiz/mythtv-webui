// Loads guide days into GuideData: the day in view first, then the other
// days in the background, one request at a time.

import type { GuideReply } from './api.gen'
import { GuideData, loadOrder } from './guide-data'
import { addDays, parseDayKey } from './time'

export type FetchGuide = (from: Date, to: Date) => Promise<GuideReply>

export class GuideLoader {
  private inflight = new Map<string, Promise<void>>()
  private data: GuideData
  private fetchGuide: FetchGuide
  private onChange: () => void

  constructor(data: GuideData, fetchGuide: FetchGuide, onChange: () => void) {
    this.data = data
    this.fetchGuide = fetchGuide
    this.onChange = onChange
  }

  /** Loads one day, or reloads it if force is set. Concurrent calls share a request. */
  loadDay(day: string, force = false): Promise<void> {
    if (!force && this.data.loadedDays.has(day)) return Promise.resolve()
    const pending = this.inflight.get(day)
    if (pending) return pending
    const start = parseDayKey(day)!
    const p = this.fetchGuide(start, addDays(start, 1))
      .then((reply) => {
        this.data.setDay(day, reply)
        this.onChange()
      })
      .finally(() => this.inflight.delete(day))
    this.inflight.set(day, p)
    return p
  }

  /** Reloads one day with a request made after this call. */
  async reloadDay(day: string): Promise<void> {
    await this.inflight.get(day)?.catch(() => {})
    await this.loadDay(day, true)
  }

  /**
   * Loads the day in view, then every other day of the guide data. Errors
   * of the day in view are thrown; later days are retried on the next call.
   */
  async loadAll(viewDay: Date, now: Date): Promise<void> {
    const first = loadOrder(viewDay, now, this.data.dataEndMs)[0]
    await this.loadDay(first)
    for (const day of loadOrder(viewDay, now, this.data.dataEndMs)) {
      try {
        await this.loadDay(day)
      } catch {
        return
      }
    }
  }
}
