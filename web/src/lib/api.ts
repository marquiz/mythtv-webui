// Client for the app's own API, on the page's origin.

import type { Details, ErrorReply, GuideReply, Mode, OptionsReply, RuleRequest, UpcomingReply, WriteReply } from './api.gen'
import { goToLogin, leavingForLogin } from './login'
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

/** Goes to the login. Fails only if the page stays. */
async function login(): Promise<never> {
  try {
    return await goToLogin()
  } catch (e) {
    throw new ApiError(401, 'Login required', String(e))
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let resp: Response
  try {
    resp = await fetch(path, { method, headers, body: JSON.stringify(body) })
  } catch (e) {
    // The browser cancels the requests of a page that is being replaced.
    if (leavingForLogin()) return login()
    throw new ApiError(0, 'The server is unreachable', String(e))
  }
  if (resp.status === 401) return login()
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

function getJSON<T>(path: string): Promise<T> {
  return request('GET', path)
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

/** Returns the options for a custom rule. */
export function getCustomRuleOptions(): Promise<OptionsReply> {
  return getJSON('/api/rule-options')
}

/** Returns the options for recording a programme that has no rule. */
export function getRuleOptions(channelId: number, start: string): Promise<OptionsReply> {
  const q = new URLSearchParams({ channelId: String(channelId), start })
  return getJSON(`/api/rule-options?${q}`)
}

/**
 * Adds a rule for a programme: records this showing ("single"), every
 * showing with its title ("all") or one of them ("one"), or skips this
 * showing of a series ("dontRecord"). With `match` it is a custom rule, of the
 * type "all" or "one".
 */
export function addRule(req: RuleRequest): Promise<WriteReply> {
  return request('POST', '/api/rules', req)
}

export function deleteRule(id: number): Promise<WriteReply> {
  return request('DELETE', `/api/rules/${id}`)
}
