// Client for the app's own API, on the page's origin.

import type { Details, ErrorReply, GuideReply, Mode, UpcomingReply } from './api.gen'
import { toISO } from './time'

/** A failed API call. Status 0 means the server could not be reached. */
export class ApiError extends Error {
  status: number
  detail: string

  constructor(status: number, message: string, detail = '') {
    super(message)
    this.status = status
    this.detail = detail
  }
}

async function getJSON<T>(path: string): Promise<T> {
  let resp: Response
  try {
    resp = await fetch(path, { headers: { Accept: 'application/json' } })
  } catch (e) {
    throw new ApiError(0, 'The server is unreachable', String(e))
  }
  if (!resp.ok) {
    let body: ErrorReply = { error: resp.statusText }
    try {
      body = await resp.json()
    } catch {
      // Not JSON: keep the status text.
    }
    throw new ApiError(resp.status, body.error, body.detail ?? '')
  }
  return resp.json()
}

export function getMode(): Promise<Mode> {
  return getJSON('/api/mode')
}

export function getGuide(from: Date, to: Date): Promise<GuideReply> {
  const q = new URLSearchParams({ from: toISO(from), to: toISO(to) })
  return getJSON(`/api/guide?${q}`)
}

export function getDetails(channelId: number, start: string): Promise<Details> {
  return getJSON(`/api/programmes/${channelId}/${encodeURIComponent(start)}`)
}

export function getUpcoming(): Promise<UpcomingReply> {
  return getJSON('/api/upcoming')
}
