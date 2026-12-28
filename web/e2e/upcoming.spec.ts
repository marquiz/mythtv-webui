// Upcoming recordings, conflicts and the way back to the guide.
import { expect, loaded, phone, test } from './fixtures'
import type { UpcomingReply } from '../src/lib/api.gen'

const desktop = { width: 1280, height: 800 }

for (const viewport of [phone, desktop]) {
  test(`lists conflicts, then recording now, then days (${viewport.width} px)`, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto('/')
    await loaded(page)
    await page.getByRole('button', { name: /^Upcoming/ }).click()
    const view = page.getByTestId('upcoming')
    await expect(view.getByRole('heading')).toHaveText(['Conflicts', 'Recording now', 'Sat 26.12.'])
    // The conflict is on top and not repeated; the skipped showing is not listed.
    await expect(view.locator('.title')).toHaveText([
      'Home for the Holidays',
      'The Snow Queen',
      'Winter Tales',
      'Sing Along',
      'Late News',
    ])
    const first = view.locator('.item').first()
    await expect(first).toContainText('Sat 26.12. 19.00–20.45 · Harbour TV')
    await expect(first.locator('[data-status="conflict"]')).toBeVisible()
    await expect(view.locator('.item').nth(1).locator('[data-status="recording"]')).toBeVisible()
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })

  test(`details lead to the programme in the guide (${viewport.width} px)`, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto('/#/upcoming')
    await loaded(page)
    await page.getByTestId('upcoming').getByText('Home for the Holidays').click()
    const details = page.getByTestId('details')
    await expect(details).toContainText('Scheduling disabled')
    await details.getByRole('button', { name: 'Show in guide' }).click()
    await expect(page).toHaveURL(/#\/guide\?t=2026-12-26T19:00&ch=1004/)
    await expect(details).toHaveCount(0)
    const programme =
      viewport.width < 600
        ? page.locator('[data-channel="1004"] [data-testid="current"]')
        : page.locator('[data-programme="1004@2026-12-26T17:00:00Z"]')
    await expect(programme).toContainText('Home for the Holidays')
    await expect(programme).toBeInViewport()
  })
}

test('the conflict count shows in every view', async ({ page }) => {
  await page.setViewportSize(phone)
  for (const view of ['guide', 'channel?ch=1001', 'upcoming', 'search', 'settings']) {
    await page.goto(`/#/${view}`)
    await loaded(page)
    await expect(page.getByTestId('conflict-count')).toHaveText('1')
  }
})

test('no conflicts: no count and no section', async ({ page }) => {
  await page.route('**/api/upcoming', async (route) => {
    const resp = await route.fetch()
    const reply: UpcomingReply = await resp.json()
    await route.fulfill({ response: resp, json: { ...reply, conflicts: [] } })
  })
  await page.goto('/#/upcoming')
  await expect(page.getByTestId('upcoming').getByRole('heading').first()).toHaveText('Recording now')
  await expect(page.getByTestId('conflicts')).toHaveCount(0)
  await expect(page.getByTestId('conflict-count')).toHaveCount(0)
})

test('nothing scheduled says so', async ({ page }) => {
  await page.route('**/api/upcoming', async (route) => {
    const resp = await route.fetch()
    const reply: UpcomingReply = await resp.json()
    await route.fulfill({ response: resp, json: { ...reply, recordings: [], conflicts: [] } })
  })
  await page.goto('/#/upcoming')
  await expect(page.getByTestId('upcoming')).toContainText('Nothing is scheduled')
})

test('a failed request says so and can be retried', async ({ page }) => {
  let fail = true
  await page.route('**/api/upcoming', (route) =>
    fail ? route.fulfill({ status: 503, json: { error: 'guide data not loaded yet' } }) : route.continue(),
  )
  await page.goto('/#/upcoming')
  await expect(page.getByTestId('upcoming')).toContainText('Could not load')
  fail = false
  await page.getByRole('button', { name: 'Retry' }).click()
  await expect(page.getByTestId('upcoming')).toContainText('Winter Tales')
})

test('picking a day in Upcoming goes to the guide', async ({ page }) => {
  await page.setViewportSize(desktop)
  await page.goto('/#/upcoming')
  await loaded(page)
  await page.getByRole('button', { name: 'Sat 26.12.', exact: true }).click()
  await expect(page.getByTestId('grid')).toBeVisible()
  await expect(page).toHaveURL(/#\/guide\?t=2026-12-26T/)
})
