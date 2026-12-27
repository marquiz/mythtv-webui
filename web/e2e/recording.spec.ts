// Recording actions, against a server with writes enabled and a fake MythTV
// that records what it receives. Each test has its own server.
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { createServer, type AddressInfo } from 'node:net'
import { test as base, expect, type Page } from '@playwright/test'
import { MockMythTV } from './mock-mythtv'

async function freePort(): Promise<number> {
  const s = createServer().listen(0, '127.0.0.1')
  await once(s, 'listening')
  const port = (s.address() as AddressInfo).port
  s.close()
  await once(s, 'close')
  return port
}

const test = base.extend<{ mock: MockMythTV; app: string }>({
  mock: async ({}, use) => {
    const mock = new MockMythTV()
    await use(mock)
    mock.stop()
  },
  app: async ({ mock }, use) => {
    const addr = `127.0.0.1:${await freePort()}`
    const server = spawn('../bin/mythtv-guide', {
      env: {
        BACKEND_URL: await mock.start(),
        WRITES_ENABLED: 'true',
        NATIVE_UI_URL: 'http://mythtv.example',
        TZ: 'Europe/Helsinki',
        LISTEN_ADDR: addr,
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

test.use({ viewport: { width: 1280, height: 800 } })

// Tomorrow's programmes in the fixtures.
const recordAll = [1003, '2026-12-26T17:40:00Z'] as const // Sing Along
const weekly = [1001, '2026-12-26T18:30:00Z'] as const // Late News
const skipped = [1001, '2026-12-26T17:45:00Z'] as const // Granite Bay
const single = [1002, '2026-12-26T16:00:00Z'] as const // Winter Tales

/** Opens a programme's details, and returns them. */
async function open(page: Page, app: string, mock: MockMythTV, [ch, start]: readonly [number, string]) {
  const at = mock.time(start)
  const local = new Date(at).toLocaleString('sv-SE', { timeZone: 'Europe/Helsinki' }).slice(0, 16).replace(' ', 'T')
  await page.goto(`${app}/#/guide?t=${local}&ch=${ch}&p=${ch}@${at}`)
  const details = page.getByTestId('details')
  await expect(details.getByRole('button', { name: "Show channel's day" })).toBeVisible()
  await expect(details.getByText('Loading…')).toHaveCount(0)
  return details
}

/** Finds a programme without a rule tomorrow. */
async function findUnscheduled(app: string, mock: MockMythTV, ch: number) {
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

test('records one showing, and cancels it', async ({ page, app, mock }) => {
  const { ref } = await findUnscheduled(app, mock, 1007)
  const d = await open(page, app, mock, ref)
  await expect(d.getByTestId('scheduling-disabled')).toHaveCount(0)
  await expect(d.getByRole('button', { name: 'Record series' })).toBeVisible()
  await d.getByRole('button', { name: 'Record this showing' }).click()
  await expect(d).toContainText('Will record')
  await expect(d).toContainText('(Single Record)')
  expect(mock.posts).toHaveLength(1)
  expect(mock.posts[0]).toMatchObject({
    path: '/Dvr/AddRecordSchedule',
    params: { Type: 'Single Record', ChanId: ref[0], StartTime: mock.time(ref[1]), RecGroup: 'Films' },
  })
  // The grid shows it too.
  const cell = page.locator(`[data-programme="${ref[0]}@${mock.time(ref[1])}"]`)
  await expect(cell.locator('[data-status="willRecord"]')).toBeVisible()

  await d.getByRole('button', { name: 'Cancel recording' }).click()
  await expect(d.getByRole('button', { name: 'Record this showing' })).toBeVisible()
  await expect(d).not.toContainText('Will record')
  await expect(cell.locator('[data-status="willRecord"]')).toHaveCount(0)
  expect(mock.posts[1].path).toBe('/Dvr/RemoveRecordSchedule')
})

test('records a series, matched by its full title', async ({ page, app, mock }) => {
  const { ref, title } = await findUnscheduled(app, mock, 1007)
  const d = await open(page, app, mock, ref)
  await expect(d).toContainText('Matches by title: every showing of')
  await expect(d.locator('.note')).toContainText(title)
  await d.getByRole('button', { name: 'Record series' }).click()
  await expect(d).toContainText('(Record All)')
  expect(mock.posts).toHaveLength(1)
  expect(mock.posts[0].params.Type).toBe('Record All')
})

test('a double tap creates one rule', async ({ page, app, mock }) => {
  mock.delay = 500
  const { ref } = await findUnscheduled(app, mock, 1007)
  const d = await open(page, app, mock, ref)
  const button = d.getByRole('button', { name: 'Record this showing' })
  await button.dblclick()
  await expect(button).toBeDisabled()
  await expect(d).toContainText('Will record')
  expect(mock.posts).toHaveLength(1)
})

test('skips a showing of a series, and undoes it', async ({ page, app, mock }) => {
  const d = await open(page, app, mock, recordAll)
  await d.getByRole('button', { name: "Don't record this showing" }).click()
  await expect(d).toContainText("Won't record")
  expect(mock.posts[0]).toEqual({
    path: '/Dvr/AddDontRecordSchedule',
    params: { ChanId: 1003, StartTime: mock.time(recordAll[1]), NeverRecord: false },
  })
  await d.getByRole('button', { name: 'Record this showing again' }).click()
  await expect(d).toContainText('Will record')
  await expect(d).toContainText('(Record All)')
})

test('undoes a skip made elsewhere', async ({ page, app, mock }) => {
  const d = await open(page, app, mock, skipped)
  await d.getByRole('button', { name: 'Record this showing again' }).click()
  await expect(d).not.toContainText("Won't record")
  expect(mock.posts).toEqual([{ path: '/Dvr/RemoveRecordSchedule', params: { RecordId: 9005 } }])
})

test('removing a series asks first', async ({ page, app, mock }) => {
  const d = await open(page, app, mock, recordAll)
  await d.getByRole('button', { name: 'Stop recording series' }).click()
  const confirm = d.getByTestId('confirm')
  await expect(confirm).toContainText('“Sing Along”')
  await expect(confirm).toContainText('1 upcoming recording will be cancelled')
  await confirm.getByRole('button', { name: 'Keep' }).click()
  await expect(confirm).toHaveCount(0)
  expect(mock.posts).toHaveLength(0)

  await d.getByRole('button', { name: 'Stop recording series' }).click()
  await confirm.getByRole('button', { name: 'Stop recording series' }).click()
  await expect(d.getByRole('button', { name: 'Record series' })).toBeVisible()
  expect(mock.posts).toEqual([{ path: '/Dvr/RemoveRecordSchedule', params: { RecordId: 9003 } }])
})

test('other rules link to MythTV instead', async ({ page, app, mock }) => {
  mock.makePowerSearch(9003)
  for (const [ref, rule] of [
    [weekly, 'Record Weekly'],
    [recordAll, 'Record All'],
  ] as const) {
    const d = await open(page, app, mock, ref)
    await expect(d).toContainText(`(${rule})`)
    await expect(d.getByRole('button', { name: "Don't record this showing" })).toBeVisible()
    await expect(d.getByRole('button', { name: /Stop|Cancel/ })).toHaveCount(0)
    const link = d.getByRole('link', { name: 'Open the rule in MythTV' })
    const url = new URL((await link.getAttribute('href'))!)
    expect(url.origin + url.pathname).toBe('http://mythtv.example/dashboard/program-guide')
    expect(Object.fromEntries(url.searchParams)).toEqual({
      Chanid: String(ref[0]),
      StartTime: mock.time(ref[1]),
      Schedule: '1',
    })
  }
})

test('a failure keeps the status and can be retried', async ({ page, app, mock }) => {
  mock.fail = true
  const d = await open(page, app, mock, single)
  await d.getByRole('button', { name: 'Cancel recording' }).click()
  const notice = page.getByTestId('notice')
  await expect(notice).toContainText('Not saved')
  await expect(notice).toContainText('DATABASE ERROR')
  await expect(d).toContainText('Will record')
  mock.fail = false
  await notice.getByRole('button', { name: 'Retry' }).click()
  await expect(notice).toHaveCount(0)
  await expect(d.getByRole('button', { name: 'Record this showing' })).toBeVisible()
  expect(mock.posts).toHaveLength(2)
})

test('the actions are big enough and fit on a phone', async ({ page, app, mock }) => {
  await page.setViewportSize({ width: 360, height: 780 })
  const d = await open(page, app, mock, recordAll)
  for (const control of await d.locator('button, a').all()) {
    const box = (await control.boundingBox())!
    expect(box.width).toBeGreaterThanOrEqual(44)
    expect(box.height).toBeGreaterThanOrEqual(43.5)
    expect(box.x + box.width).toBeLessThanOrEqual(360)
  }

  mock.fail = true
  await d.getByRole('button', { name: "Don't record this showing" }).click()
  const notice = page.getByTestId('notice')
  await expect(notice).toBeVisible()
  for (const control of await notice.locator('button').all()) {
    const fits = await control.evaluate((el) => el.scrollWidth <= el.clientWidth)
    expect(fits).toBe(true)
    const box = (await control.boundingBox())!
    expect(box.x + box.width).toBeLessThanOrEqual(360)
  }
})

test('recording from the search results updates them', async ({ page, app, mock }) => {
  const { ref, title } = await findUnscheduled(app, mock, 1007)
  await page.goto(`${app}/#/search?q=${encodeURIComponent(title)}`)
  const start = new Date(mock.time(ref[1]))
  const time = start.toLocaleTimeString('fi-FI', { timeZone: 'Europe/Helsinki', hour: '2-digit', minute: '2-digit' })
  const item = page.getByTestId('search').locator('.item', { hasText: `${time}–` }).first()
  await item.click()
  await page.getByTestId('details').getByRole('button', { name: 'Record this showing' }).click()
  await expect(item.locator('[data-status="willRecord"]')).toBeVisible()
})
