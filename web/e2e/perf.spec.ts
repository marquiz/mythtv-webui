// Scroll performance of the grid on a slow device: with the CPU throttled
// 4x, flinging both ways keeps at most 400 programme cells rendered and no
// main-thread task over 100 ms. Chromium only (CPU throttling is a CDP
// feature); the perf project runs it after the other tests, alone.
import { expect, loaded, test } from './fixtures'
import type { Page } from '@playwright/test'

const MAX_CELLS = 400
const MAX_TASK_MS = 100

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
  await page.goto('/')
  await loaded(page)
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
