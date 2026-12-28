// Grid layout from 600 px: visible hours, cell size, sticky controls and
// short programmes.
import { expect, loaded, test } from './fixtures'
import type { Page } from '@playwright/test'

async function gridMetrics(page: Page) {
  const grid = page.getByTestId('grid')
  await expect(grid.locator('.cell').first()).toBeVisible()
  return grid.evaluate((el) => {
    const cell = el.querySelector('.cell:not(.short)') as HTMLElement
    return {
      hours: (el.clientWidth - 96) / 240,
      rows: (el.clientHeight - 32) / 64,
      cellHeight: cell.getBoundingClientRect().height,
      fontSize: getComputedStyle(cell).fontSize,
    }
  })
}

for (const [width, height, hours] of [
  [768, 1024, 2.5],
  [1280, 800, 4.5],
  [1920, 1080, 6],
] as const) {
  test(`grid at ${width} px shows at least ${hours} hours`, async ({ page }) => {
    await page.setViewportSize({ width, height })
    await page.goto('/')
    await loaded(page)
    const m = await gridMetrics(page)
    expect(m.hours).toBeGreaterThanOrEqual(hours)
    expect(m.cellHeight).toBe(64)
    expect(m.fontSize).toBe('16px')
    if (width === 1920) expect(m.rows).toBeGreaterThanOrEqual(15)
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })
}

test('widening adds hours, not size', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  const narrow = await gridMetrics(page)
  await page.setViewportSize({ width: 1920, height: 800 })
  await expect.poll(async () => (await gridMetrics(page)).hours).toBeGreaterThan(narrow.hours + 2)
  const wide = await gridMetrics(page)
  expect(wide.cellHeight).toBe(narrow.cellHeight)
  expect(wide.fontSize).toBe(narrow.fontSize)
})

test('entries show the time above the title, coloured by genre', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  const film = page.locator('[data-programme="1002@2026-12-25T16:00:00Z"]')
  const news = page.locator('[data-programme="1001@2026-12-25T16:00:00Z"]')
  await expect(film.locator('.time')).toHaveText('18.00–19.20')
  await expect(film.locator('.title')).toHaveText('The Snow Queen')
  const time = (await film.locator('.time').boundingBox())!
  const title = (await film.locator('.title').boundingBox())!
  expect(title.y).toBeGreaterThanOrEqual(time.y + time.height)

  await expect(film).toHaveAttribute('data-genre', 'film')
  await expect(news).toHaveAttribute('data-genre', 'news')
  const colour = (el: Element) => getComputedStyle(el).backgroundColor
  expect(await film.evaluate(colour)).not.toBe(await news.evaluate(colour))
})

test('a programme that started before the visible part keeps its text in view', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  // The Snow Queen, 18.00-19.20: scroll its start out of view.
  const film = page.locator('[data-programme="1002@2026-12-25T16:00:00Z"]')
  await expect(film).toBeInViewport()
  await page.getByTestId('grid').evaluate((el) => (el.scrollLeft += 220))
  const channel = (await page.locator('[data-channel-label="1002"]').boundingBox())!
  const edge = channel.x + channel.width
  expect((await film.boundingBox())!.x).toBeLessThan(edge - 50)
  const title = (await film.locator('.title').boundingBox())!
  expect(title.x).toBeGreaterThanOrEqual(edge)
  expect(title.x).toBeLessThan(edge + 20)
})

test('grid opens at the current time with the now line', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  // The programme airing at 18:05 on Aurora One is in view, and so is the now line.
  await expect(page.locator('[data-programme="1001@2026-12-25T16:00:00Z"]')).toBeInViewport()
  await expect(page.getByTestId('now-line')).toBeInViewport()
  // The line moves 4 px per minute along the time axis (the grid follows now).
  const lineX = () => page.getByTestId('now-line').evaluate((el) => (el as HTMLElement).style.transform)
  expect(await lineX()).toMatch(/translateX\(/)
  const x1 = parseFloat((await lineX()).slice(11))
  await page.clock.fastForward('10:00')
  await expect.poll(async () => parseFloat((await lineX()).slice(11))).toBeCloseTo(x1 + 40, 0)
  await expect(page.getByTestId('now-line')).toBeInViewport()
})

test('controls, time header and channels stay visible when scrolled', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 600 })
  await page.goto('/')
  await loaded(page)
  const grid = page.getByTestId('grid')
  await grid.evaluate((el) => {
    el.scrollTop = el.scrollHeight
    el.scrollLeft += 2000
  })
  await expect(page.locator('[data-channel-label="1022"]')).toBeInViewport()
  await expect(page.getByRole('button', { name: 'Now', exact: true })).toBeInViewport()
  const head = (await page.locator('.head-row').boundingBox())!
  const gridBox = (await grid.boundingBox())!
  expect(head.y).toBeCloseTo(gridBox.y, 0)
  const label = await page.locator('[data-channel-label="1022"]').boundingBox()
  expect(label!.x).toBeLessThan(10)
})

test('selecting a day and time scrolls the grid there', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  await page.getByRole('button', { name: 'Sat 26.12.' }).click()
  await page.getByLabel('Time of day').selectOption('21:00')
  // 21:00 on 26.12. is 19:00Z; Aurora One has a programme then.
  const cell = page.locator('[data-programme^="1001@2026-12-26T19:"], [data-programme^="1001@2026-12-26T18:"]')
  await expect(cell.first()).toBeInViewport()
  await page.getByRole('button', { name: 'Now', exact: true }).click()
  await expect(page.getByTestId('now-line')).toBeInViewport()
})

test.describe('touch', () => {
  test.use({ hasTouch: true })

  test('adjacent 5-minute programmes can each be opened', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 })
    await page.goto('/')
    await loaded(page)
    const first = '1005@2026-12-25T15:50:05Z'
    const second = '1005@2026-12-25T15:55:00Z'
    for (const id of [first, second]) {
      const box = (await page.locator(`[data-programme="${id}"]`).boundingBox())!
      expect(box.width).toBeLessThan(44)
      await page.touchscreen.tap(box.x + box.width / 2, box.y + box.height / 2)
      const chooser = page.getByRole('dialog', { name: 'Choose a programme' })
      await expect(chooser.getByRole('button')).toHaveCount(2)
      const index = id === first ? 0 : 1
      await chooser.getByRole('button').nth(index).tap()
      await expect(page).toHaveURL(new RegExp(`p=${id}`))
      await page.goBack()
      await expect(page).not.toHaveURL(/p=/)
    }

    // Tapping just outside the first one, over its long neighbour, opens it directly.
    const box = (await page.locator(`[data-programme="${first}"]`).boundingBox())!
    await page.touchscreen.tap(box.x - 8, box.y + box.height / 2)
    await expect(page).toHaveURL(new RegExp(`p=${first}`))
  })
})
