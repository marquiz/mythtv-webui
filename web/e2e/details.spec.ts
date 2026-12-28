// Programme details: placement by width, content, read-only state, and
// closing without losing the place.
import { expect, loaded, phone, test } from './fixtures'

const recording = '1002@2026-12-25T16:00:00Z'

test.describe('phone', () => {
  test.use({ viewport: phone, hasTouch: true })

  test('opens as a bottom sheet with the details', async ({ page }) => {
    await page.goto('/')
    await loaded(page)
    await page.locator('[data-channel="1002"] [data-testid="current"]').tap()
    const d = page.getByTestId('details')
    await expect(d).toHaveAttribute('data-placement', 'sheet')
    await expect(d.getByRole('heading')).toContainText('The Snow Queen')
    await expect(d.getByRole('heading')).toContainText('(7)')
    await expect(d).toContainText('Aurora Two · Fri 25.12. 18.00–19.20')
    await expect(d).toContainText('1 h 20 min')
    await expect(d).toContainText('Recording now')
    await expect(d).toContainText('(Single Record)')
    await expect(d.locator('.description')).not.toBeEmpty()
    // Read-only: no actions, a note instead.
    await expect(d.getByTestId('scheduling-disabled')).toHaveText('Scheduling disabled')
    await expect(d.getByRole('button', { name: /record/i })).toHaveCount(0)
    await expect(d.getByRole('button', { name: "Show channel's day" })).toBeVisible()
    const box = (await d.boundingBox())!
    expect(box.y + box.height).toBeCloseTo(phone.height, 0)
  })

  test('closing keeps time, channel and scroll position', async ({ page }) => {
    await page.goto('/#/guide?t=2026-12-25T20:00')
    await loaded(page)
    const list = page.getByTestId('phone-list')
    await list.evaluate((el) => (el.scrollTop = 116 * 7))
    await expect(page).toHaveURL(/ch=1008/) // the channel in focus settles
    const before = { url: page.url(), top: await list.evaluate((el) => el.scrollTop) }

    await page.locator('[data-testid="current"]').nth(8).tap()
    await expect(page.getByTestId('details')).toBeVisible()
    await page.getByRole('button', { name: 'Close', exact: true }).tap()
    await expect(page.getByTestId('details')).toHaveCount(0)
    expect(page.url()).toBe(before.url)
    expect(await list.evaluate((el) => el.scrollTop)).toBe(before.top)

    // Back closes it too.
    await page.locator('[data-testid="current"]').nth(8).tap()
    await expect(page.getByTestId('details')).toBeVisible()
    await page.goBack()
    await expect(page.getByTestId('details')).toHaveCount(0)
    expect(page.url()).toBe(before.url)
    expect(await list.evaluate((el) => el.scrollTop)).toBe(before.top)
  })

  test('swiping the sheet down dismisses it', async ({ page }) => {
    await page.goto('/')
    await loaded(page)
    await page.locator('[data-testid="current"]').first().tap()
    const head = page.getByTestId('details-head')
    const box = (await head.boundingBox())!
    const x = box.x + box.width / 2
    const y = box.y + 10
    await page.mouse.move(x, y)
    await page.mouse.down()
    await page.mouse.move(x, y + 60, { steps: 4 })
    await page.mouse.move(x, y + 150, { steps: 4 })
    await page.mouse.up()
    await expect(page.getByTestId('details')).toHaveCount(0)
    await expect(page).not.toHaveURL(/p=/)
  })
})

test('opens as a modal sheet on a tablet and returns to the same place', async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 1024 })
  await page.goto('/')
  await loaded(page)
  const grid = page.getByTestId('grid')
  const before = await grid.evaluate((el) => [el.scrollLeft, el.scrollTop])
  await page.locator(`[data-programme="${recording}"]`).click()
  const d = page.getByTestId('details')
  await expect(d).toHaveAttribute('data-placement', 'modal')
  await expect(d).toContainText('Recording now')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  expect(await grid.evaluate((el) => [el.scrollLeft, el.scrollTop])).toEqual(before)
})

test('opens as a side panel on a desktop, with the grid still usable', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  await page.locator(`[data-programme="${recording}"]`).click()
  const d = page.getByTestId('details')
  await expect(d).toHaveAttribute('data-placement', 'side')
  const grid = page.getByTestId('grid')
  await expect(grid).toBeVisible()
  const panel = (await d.boundingBox())!
  const g = (await grid.boundingBox())!
  expect(g.x + g.width).toBeLessThanOrEqual(panel.x + 1)

  // The grid scrolls, and another programme can be opened.
  await grid.evaluate((el) => (el.scrollTop = 200))
  await expect.poll(() => grid.evaluate((el) => el.scrollTop)).toBe(200)
  const other = page.locator('[data-programme^="1007@2026-12-25T"]').filter({ hasNot: page.locator('.short') })
  const cell = other.nth(2)
  const title = (await cell.getAttribute('title'))!.slice(6)
  await cell.click()
  await expect(d.getByRole('heading')).toContainText(title.replace(/ \((S|7|12|16|18)\)$/, ''))
  await page.goBack()
  await expect(d).toHaveCount(0)
})

test('reloading with details open keeps them open', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto(`/#/guide?t=2026-12-25T18:05&p=${recording}`)
  await loaded(page)
  await expect(page.getByTestId('details')).toContainText('Snow Queen')
  await page.getByRole('button', { name: 'Close', exact: true }).click()
  await expect(page.getByTestId('details')).toHaveCount(0)
  await expect(page).toHaveURL(/#\/guide\?t=2026-12-25T18:05(&ch=\d+)?$/)
})
