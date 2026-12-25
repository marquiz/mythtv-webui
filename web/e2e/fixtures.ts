import { test as base, expect, type Page } from '@playwright/test'
import type { GuideReply, Programme } from '../src/lib/api.gen'
import { NOW } from './clock'

export { expect }

/** Every test starts with the browser clock at NOW. */
export const test = base.extend({
  page: async ({ page }, use) => {
    await page.clock.install({ time: new Date(NOW) })
    await use(page)
  },
})

export const phone = { width: 360, height: 780 }

function iso(t: Date): string {
  return t.toISOString().replace(/\.\d+Z$/, 'Z')
}

/** Fetches the guide for a range from the server, for expected values. */
export async function guideAt(page: Page, from: Date, to: Date): Promise<GuideReply> {
  const q = new URLSearchParams({ from: iso(from), to: iso(to) })
  const resp = await page.request.get(`/api/guide?${q}`)
  expect(resp.ok()).toBeTruthy()
  return resp.json()
}

/** Returns the programme airing at t on each channel, by channel ID. */
export async function airingAt(page: Page, t: Date): Promise<Map<number, Programme>> {
  const g = await guideAt(page, t, new Date(t.getTime() + 1000))
  const out = new Map<number, Programme>()
  for (const p of g.programmes) {
    if (Date.parse(p.start) <= t.getTime() && Date.parse(p.end) > t.getTime()) out.set(p.channelId, p)
  }
  return out
}

/** Waits until the guide has loaded. */
export async function loaded(page: Page) {
  await expect(page.getByText('Loading the guide')).toHaveCount(0)
}
