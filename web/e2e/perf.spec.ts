// Scroll performance of the grid on a slow device: with the CPU throttled
// 4x, flinging both ways keeps at most 400 programme cells rendered and no
// main-thread task over 100 ms (200 ms in CI). Chromium only (CPU throttling
// is a CDP feature); the perf project runs it after the other tests, alone.
import { expect, loaded, test } from './fixtures'
import type { Page } from '@playwright/test'
import type { GuideReply } from '../src/lib/api.gen'

const MAX_CELLS = 400
// GitHub's runners are about twice as slow, on top of the throttling.
const MAX_TASK_MS = process.env.CI ? 200 : 100

const DAY_MS = 24 * 3_600_000
const FIRST_DAY = Date.parse('2026-12-25T00:00:00+02:00')

function shifted(iso: string, ms: number): string {
  return new Date(Date.parse(iso) + ms).toISOString().replace('.000Z', 'Z')
}

/** Repeats the two days of the fixtures to make a week of guide data. */
async function serveWeek(page: Page) {
  await page.route('**/api/guide?*', async (route) => {
    const url = new URL(route.request().url())
    const from = url.searchParams.get('from')!
    const to = url.searchParams.get('to')!
    const day = Math.round((Date.parse(from) - FIRST_DAY) / DAY_MS)
    const shift = day < 2 ? 0 : (day - (day % 2)) * DAY_MS
    url.searchParams.set('from', shifted(from, -shift))
    url.searchParams.set('to', shifted(to, -shift))
    const resp = await route.fetch({ url: url.toString() })
    const reply: GuideReply = await resp.json()
    for (const p of reply.programmes) {
      p.start = shifted(p.start, shift)
      p.end = shifted(p.end, shift)
    }
    reply.dataEnd = new Date(FIRST_DAY + 7 * DAY_MS).toISOString()
    await route.fulfill({ response: resp, json: reply })
  })
}

/** Flings with wheel events, like a fast swipe, and lets it settle. */
async function fling(page: Page, dx: number, dy: number, steps = 30) {
  for (let i = 0; i < steps; i++) {
    await page.mouse.wheel(dx, dy)
    await page.waitForTimeout(16)
  }
  await page.waitForTimeout(300)
}

test('flinging the grid with a 4x slower CPU stays smooth', async ({ page }) => {
  test.setTimeout(90_000)
  await page.setViewportSize({ width: 1920, height: 1080 })
  await serveWeek(page)
  await page.goto('/')
  await loaded(page)
  // Yesterday and the week are loaded.
  await expect(page.locator('.chip')).toHaveCount(8)
  await page.waitForLoadState('networkidle')
  const grid = page.getByTestId('grid')
  await expect(grid.locator('.cell').first()).toBeVisible()

  // Record long tasks and the most cells rendered in any frame.
  await page.evaluate(() => {
    const w = window as unknown as { longTasks: number[]; maxCells: number }
    w.longTasks = []
    w.maxCells = 0
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) w.longTasks.push(e.duration)
    }).observe({ type: 'longtask' })
    const count = () => {
      w.maxCells = Math.max(w.maxCells, document.querySelectorAll('[data-testid="cells"] .cell').length)
      requestAnimationFrame(count)
    }
    requestAnimationFrame(count)
  })

  const cdp = await page.context().newCDPSession(page)
  await cdp.send('Emulation.setCPUThrottlingRate', { rate: 4 })
  const box = (await grid.boundingBox())!
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)

  const start = await grid.evaluate((el) => [el.scrollLeft, el.scrollTop])
  await fling(page, 400, 0) // later
  await fling(page, 0, 200) // down
  await fling(page, -400, 0) // earlier
  await fling(page, 0, -200) // up
  await fling(page, -400, 0) // past the start
  const end = await grid.evaluate((el) => [el.scrollLeft, el.scrollTop])
  await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 })

  // The flings did move the grid.
  expect(end[0]).toBeLessThan(start[0])

  const stats = await page.evaluate(() => {
    const w = window as unknown as { longTasks: number[]; maxCells: number }
    return { longTasks: w.longTasks, maxCells: w.maxCells }
  })
  test.info().annotations.push({ type: 'perf', description: JSON.stringify(stats) })
  console.log('scroll performance', JSON.stringify(stats))
  expect(stats.maxCells).toBeGreaterThan(0)
  expect(stats.maxCells).toBeLessThanOrEqual(MAX_CELLS)
  expect(Math.max(0, ...stats.longTasks)).toBeLessThanOrEqual(MAX_TASK_MS)
})
