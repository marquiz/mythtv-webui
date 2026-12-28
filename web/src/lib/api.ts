// Client for the app's own API, on the page's origin.

import type { Details, ErrorCode, ErrorReply, GuideReply, Mode, OptionsReply, RuleRequest, UpcomingReply, WriteReply } from './api.gen'
import type { ClientErrorCode } from './i18n/en'
import { i18n } from './i18n/index.svelte'
import { goToLogin, leavingForLogin } from './login'
import { toISO } from './time'

/** A failed API call. Status 0 means that the server did not answer. */
export class ApiError extends Error {
  status: number
  /** Not set if the error did not come from the guide's server. */
  code?: ErrorCode | ClientErrorCode
  /** Technical, and not translated. */
  detail: string

  constructor(status: number, code: ErrorCode | ClientErrorCode | undefined, message: string, detail = '') {
    super(message)
    this.status = status
    this.code = code
    this.detail = detail
  }

  /** The kind of error in the user's language, if it is known. */
  get text(): string {
    const known = this.code ? i18n.t.errors[this.code] : undefined
    return known ?? this.message
  }

  /** The text with the detail. */
  get fullText(): string {
    return this.detail ? `${this.text}: ${this.detail}` : this.text
  }
}

/** Returns anything thrown as an ApiError. */
export function toApiError(e: unknown): ApiError {
  return e instanceof ApiError ? e : new ApiError(0, undefined, String(e))
}

/** Goes to the login. Fails only if the page stays. */
async function login(): Promise<never> {
  try {
    return await goToLogin()
  } catch (e) {
    throw new ApiError(401, 'loginRequired', 'Login required', String(e))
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
    throw new ApiError(0, 'offline', 'The server is unreachable', String(e))
  }
  if (resp.status === 401) return login()
  if (!resp.ok) {
    let body: Partial<ErrorReply> = { error: resp.statusText }
    try {
      body = await resp.json()
    } catch {
      // Not JSON: keep the status text.
    }
    throw new ApiError(resp.status, body.code, body.error ?? resp.statusText, body.detail)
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
