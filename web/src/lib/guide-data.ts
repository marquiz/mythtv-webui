// The guide data in the browser: channels and each channel's programmes
// sorted by start time, loaded one local day at a time. A programme is
// identified by its channel ID and UTC start time; programmes that cross
// midnight come with both days and are kept once.

import type { Channel, GuideReply, Programme } from './api.gen'
import { addDays, dayKey, dayStart, parseDayKey } from './time'

/** A programme with its times parsed, for searching. */
export interface Prog extends Programme {
  startMs: number
  endMs: number
}

export function programmeKey(p: { channelId: number; start: string }): string {
  return `${p.channelId}@${p.start}`
}

function toProg(p: Programme): Prog {
  return { ...p, startMs: Date.parse(p.start), endMs: Date.parse(p.end) }
}

/** Returns the index of the first programme that ends after t. */
function firstEndingAfter(progs: Prog[], t: number): number {
  let lo = 0
  let hi = progs.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (progs[mid].endMs > t) hi = mid
    else lo = mid + 1
  }
  return lo
}

export class GuideData {
  channels: Channel[] = []
  /** Programmes per channel ID, sorted by start time. */
  byChannel = new Map<number, Prog[]>()
  /** Loaded local days, as "YYYY-MM-DD". */
  loadedDays = new Set<string>()
  updatedAt = ''
  stale = false
  /** End of the guide data on the server, or 0 if not known yet. */
  dataEndMs = 0

  /** Sets one local day from a guide reply for that day. */
  setDay(day: string, reply: GuideReply) {
    const start = parseDayKey(day)!.getTime()
    const end = addDays(new Date(start), 1).getTime()
    this.channels = reply.channels
    this.updatedAt = reply.updatedAt
    this.stale = reply.stale
    this.dataEndMs = Date.parse(reply.dataEnd)

    const incoming = new Map<number, Prog[]>()
    for (const p of reply.programmes) {
      const list = incoming.get(p.channelId) ?? []
      list.push(toProg(p))
      incoming.set(p.channelId, list)
    }
    for (const ch of this.channels) {
      // Replace what overlaps this day; keep the other days.
      const kept = (this.byChannel.get(ch.id) ?? []).filter((p) => p.endMs <= start || p.startMs >= end)
      const merged = new Map<string, Prog>()
      for (const p of kept) merged.set(programmeKey(p), p)
      for (const p of incoming.get(ch.id) ?? []) merged.set(programmeKey(p), p)
      const list = [...merged.values()].sort((a, b) => a.startMs - b.startMs)
      this.byChannel.set(ch.id, list)
    }
    this.loadedDays.add(day)
  }

  programmes(channelId: number): Prog[] {
    return this.byChannel.get(channelId) ?? []
  }

  /** Returns the programme airing at t on a channel. */
  at(channelId: number, t: number): Prog | undefined {
    const progs = this.programmes(channelId)
    const i = firstEndingAfter(progs, t)
    const p = progs[i]
    return p && p.startMs <= t ? p : undefined
  }

  /** Returns the first programme starting after t on a channel. */
  nextAfter(channelId: number, t: number): Prog | undefined {
    const progs = this.programmes(channelId)
    for (let i = firstEndingAfter(progs, t); i < progs.length; i++) {
      if (progs[i].startMs > t) return progs[i]
    }
    return undefined
  }

  /** Returns the programmes overlapping [from, to) on a channel. */
  inRange(channelId: number, from: number, to: number): Prog[] {
    const progs = this.programmes(channelId)
    const out: Prog[] = []
    for (let i = firstEndingAfter(progs, from); i < progs.length && progs[i].startMs < to; i++) {
      out.push(progs[i])
    }
    return out
  }

  /** Finds a programme by channel ID and ISO start time. */
  find(channelId: number, start: string): Prog | undefined {
    const t = Date.parse(start)
    return this.programmes(channelId).find((p) => p.startMs === t)
  }

  /** Returns the start of the first and the end of the last loaded day. */
  loadedRange(): [number, number] | null {
    if (this.loadedDays.size === 0) return null
    const days = [...this.loadedDays].sort()
    const first = parseDayKey(days[0])!
    const last = parseDayKey(days[days.length - 1])!
    return [first.getTime(), addDays(last, 1).getTime()]
  }
}

/**
 * Returns the days to load, as "YYYY-MM-DD": from yesterday to the day of
 * dataEnd, the day in view first, then the others by distance from it.
 */
export function loadOrder(viewDay: Date, now: Date, dataEndMs: number): string[] {
  const view = dayStart(viewDay)
  const first = addDays(now, -1)
  const last = dataEndMs > 0 ? dayStart(new Date(dataEndMs - 1)) : view
  const days: Date[] = []
  for (let d = first; d.getTime() <= last.getTime(); d = addDays(d, 1)) days.push(d)
  const distance = (d: Date) => Math.abs(d.getTime() - view.getTime())
  days.sort((a, b) => distance(a) - distance(b) || a.getTime() - b.getTime())
  const keys = days.map(dayKey)
  const viewKey = dayKey(view)
  if (!keys.includes(viewKey)) keys.unshift(viewKey)
  return keys
}
