// A server with writes enabled and a fake MythTV that records what it
// receives. Each test has its own.
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { createServer, type AddressInfo } from 'node:net'
import { test as base, expect, type Page } from '@playwright/test'
import { policyViolations } from './fixtures'
import { MockMythTV } from './mock-mythtv'

async function freePort(): Promise<number> {
  const s = createServer().listen(0, '127.0.0.1')
  await once(s, 'listening')
  const port = (s.address() as AddressInfo).port
  s.close()
  await once(s, 'close')
  return port
}

export { expect }

export const test = base.extend<{ settings: Record<string, string>; mock: MockMythTV; app: string }>({
  page: async ({ page }, use) => {
    const violations = policyViolations(page)
    await use(page)
    expect(violations).toEqual([])
  },
  /** More environment variables for the server. */
  settings: [{}, { option: true }],
  mock: async ({}, use) => {
    const mock = new MockMythTV()
    await use(mock)
    mock.stop()
  },
  app: async ({ mock, settings }, use) => {
    const addr = `127.0.0.1:${await freePort()}`
    const server = spawn('../bin/mythtv-guide', {
      env: {
        BACKEND_URL: await mock.start(),
        WRITES_ENABLED: 'true',
        NATIVE_UI_URL: 'http://mythtv.example',
        TZ: 'Europe/Helsinki',
        LISTEN_ADDR: addr,
        ...settings,
      },
      stdio: 'ignore',
    })
    await expect
      .poll(() => fetch(`http://${addr}/api/upcoming`).then((r) => r.status, () => 0))
      .toBe(200)
    // Today is loaded first; the tests use tomorrow.
    const tomorrow = `from=${mock.time('2026-12-26T12:00:00Z')}&to=${mock.time('2026-12-26T21:00:00Z')}`
    await expect
      .poll(() => fetch(`http://${addr}/api/guide?${tomorrow}`).then(async (r) => (await r.json()).programmes?.length))
      .toBeGreaterThan(0)
    await use(`http://${addr}`)
    server.kill()
  },
})

/** Opens a programme's details, and returns them. */
export async function open(page: Page, app: string, mock: MockMythTV, [ch, start]: readonly [number, string]) {
  const at = mock.time(start)
  const local = new Date(at).toLocaleString('sv-SE', { timeZone: 'Europe/Helsinki' }).slice(0, 16).replace(' ', 'T')
  await page.goto(`${app}/#/guide?t=${local}&ch=${ch}&p=${ch}@${at}`)
  const details = page.getByTestId('details')
  await expect(details.getByRole('button', { name: "Show channel's day" })).toBeVisible()
  await expect(details.getByText('Loading…')).toHaveCount(0)
  return details
}

/** Finds a programme without a rule tomorrow. */
export async function findUnscheduled(app: string, mock: MockMythTV, ch: number) {
  const from = mock.time('2026-12-26T12:00:00Z')
  const to = mock.time('2026-12-26T21:00:00Z')
  const reply = await (await fetch(`${app}/api/guide?from=${from}&to=${to}`)).json()
  const p = reply.programmes.find(
    (q: { channelId: number; status: string; start: string }) =>
      q.channelId === ch && q.status === 'none' && q.start >= from,
  )
  expect(p).toBeTruthy()
  return { ref: [ch, mock.fixtureTime(p.start)] as const, title: p.title as string }
}
