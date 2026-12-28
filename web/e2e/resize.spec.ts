// Rotation and resizing across the 600 and 1024 px breakpoints keep the
// selected time, the channel in focus, open details and the scroll position.
import { expect, loaded, test } from './fixtures'
import type { Page } from '@playwright/test'

const harbour = 1004 // Harbour TV
const at2100 = '2026-12-25T21:00'

async function gridState(page: Page) {
  return page.getByTestId('grid').evaluate((el) => ({ left: el.scrollLeft, top: el.scrollTop }))
}

test('rotating a phone from portrait to landscape keeps time, channel and details', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 })
  await page.goto(`/#/guide?t=${at2100}&ch=${harbour}`)
  await loaded(page)
  // Harbour TV is scrolled to the top of the list.
  await expect(page.locator(`[data-channel="${harbour}"]`)).toBeInViewport()
  const current = page.locator(`[data-channel="${harbour}"] [data-testid="current"]`)
  const title = (await current.locator('.title').textContent())!
  await current.click()
  await expect(page.getByTestId('details')).toHaveAttribute('data-placement', 'sheet')

  await page.setViewportSize({ width: 780, height: 360 })
  await expect(page.getByTestId('grid')).toBeVisible()
  const details = page.getByTestId('details')
  await expect(details).toHaveAttribute('data-placement', 'modal')
  await expect(details.getByRole('heading')).toContainText(title)
  await expect(page).toHaveURL(new RegExp(`t=${at2100}&ch=${harbour}&p=`))
  const opened = new URL(page.url()).hash.split('p=')[1]

  // Behind the details, the grid shows 21:00 with Harbour TV in view.
  await page.getByRole('button', { name: 'Close', exact: true }).click()
  await expect(page.locator(`[data-channel-label="${harbour}"]`)).toBeInViewport()
  await expect(page.locator(`[data-programme="${opened}"]`)).toBeInViewport()
  await expect(page.getByLabel('Time of day')).toHaveValue('21:00')

  // And back to portrait.
  await page.setViewportSize({ width: 360, height: 780 })
  await expect(page.getByTestId('phone-list')).toBeVisible()
  await expect(page.locator(`[data-channel="${harbour}"]`)).toBeInViewport()
  await expect(page.getByTestId('scrubber')).toContainText('21.00')
})

test('resizing across 1024 px keeps the grid scroll position and open details', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto(`/#/guide?t=${at2100}`)
  await loaded(page)
  const grid = page.getByTestId('grid')
  await grid.evaluate((el) => (el.scrollTop = 300))
  await expect(page).toHaveURL(/ch=/)
  await page.locator('[data-testid="cells"] .cell:not(.short)').nth(30).click()
  await expect(page.getByTestId('details')).toHaveAttribute('data-placement', 'side')
  // Clicking may have scrolled the cell into view.
  const before = await gridState(page)
  const title = (await page.getByTestId('details').getByRole('heading').textContent())!

  await page.setViewportSize({ width: 900, height: 800 })
  await expect(page.getByTestId('details')).toHaveAttribute('data-placement', 'modal')
  await expect(page.getByTestId('details').getByRole('heading')).toHaveText(title)
  expect(await gridState(page)).toEqual(before)

  await page.setViewportSize({ width: 1280, height: 800 })
  await expect(page.getByTestId('details')).toHaveAttribute('data-placement', 'side')
  expect(await gridState(page)).toEqual(before)
  // Closing leaves the grid where it is.
  await page.getByRole('button', { name: 'Close', exact: true }).click()
  await expect(page.getByTestId('details')).toHaveCount(0)
  await expect(page).not.toHaveURL(/p=/)
  await page.waitForTimeout(400) // longer than a scroll takes to settle
  expect(await gridState(page)).toEqual(before)
})

for (const how of ['Close button', 'browser back']) {
  test(`closing details keeps a grid scrolled meanwhile (${how})`, async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 })
    await page.goto(`/#/guide?t=${at2100}`)
    await loaded(page)
    await page.locator('[data-testid="cells"] .cell:not(.short)').nth(5).click()
    await expect(page.getByTestId('details')).toHaveAttribute('data-placement', 'side')
    await page.getByTestId('grid').evaluate((el) => {
      el.scrollLeft += 240 * 3 // three hours later
      el.scrollTop = 64 * 6
    })
    await expect(page).toHaveURL(/t=2026-12-26T00:.*ch=1007/)
    const before = await gridState(page)
    if (how === 'browser back') await page.goBack()
    else await page.getByRole('button', { name: 'Close', exact: true }).click()
    await expect(page.getByTestId('details')).toHaveCount(0)
    await page.waitForTimeout(400)
    expect(await gridState(page)).toEqual(before)
    await expect(page).toHaveURL(/t=2026-12-26T00:.*ch=1007/)
  })
}

test('resizing across 600 px keeps the time and channel', async ({ page }) => {
  await page.setViewportSize({ width: 800, height: 700 })
  await page.goto('/')
  await loaded(page)
  // Scroll the grid to another time and channel.
  const grid = page.getByTestId('grid')
  await grid.evaluate((el) => {
    el.scrollLeft += 240 * 3 // three hours later
    el.scrollTop = 64 * 6
  })
  await expect(page).toHaveURL(/t=2026-12-25T21:05/)
  await expect(page).toHaveURL(/ch=1007/) // row 6: Sport Live

  await page.setViewportSize({ width: 500, height: 700 })
  await expect(page.getByTestId('phone-list')).toBeVisible()
  await expect(page.getByTestId('scrubber')).toContainText('21.05')
  const row = await page.locator('[data-channel="1007"]').boundingBox()
  const list = await page.getByTestId('phone-list').boundingBox()
  expect(row!.y).toBeCloseTo(list!.y, 0)

  await page.setViewportSize({ width: 800, height: 700 })
  await expect(grid).toBeVisible()
  await expect(page.locator('[data-channel-label="1007"]')).toBeInViewport()
  await expect(page).toHaveURL(/t=2026-12-25T21:05/)
})

test('reload keeps tomorrow 20:00', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 })
  await page.goto('/')
  await loaded(page)
  await page.getByRole('button', { name: 'Sat 26.12.' }).click()
  await page.getByLabel('Time of day').selectOption('20:00')
  await page.reload()
  await loaded(page)
  await expect(page.getByTestId('scrubber')).toContainText('20.00')
  await expect(page.getByRole('button', { name: 'Sat 26.12.' })).toHaveAttribute('aria-pressed', 'true')
})
