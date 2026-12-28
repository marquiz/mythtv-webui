// Phone layout (360 x 780): list, scrubber and the guide-browsing scenarios.
import { airingAt, expect, loaded, phone, test } from './fixtures'
import type { Page } from '@playwright/test'

test.use({ viewport: phone, hasTouch: true })

const local = (s: string) => new Date(s + '+02:00')

/** Checks that the rendered rows show the programme airing at t. */
async function expectRowsAt(page: Page, t: Date) {
  const airing = await airingAt(page, t)
  const rows = page.locator('[data-channel]')
  await expect(rows.first()).toBeVisible()
  const ids = await rows.evaluateAll((els) => els.map((e) => Number(e.getAttribute('data-channel'))))
  expect(ids.length).toBeGreaterThan(5)
  for (const id of ids.slice(0, 8)) {
    const p = airing.get(id)
    const current = page.locator(`[data-channel="${id}"] [data-testid="current"]`)
    if (p) await expect(current).toContainText(p.title)
    else await expect(current).toHaveCount(0)
  }
}

test('opens at the current time', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  await expect(page.getByTestId('scrubber')).toContainText('18.05')
  await expect(page.getByRole('button', { name: 'Fri 25.12.' })).toHaveAttribute('aria-pressed', 'true')
  await expectRowsAt(page, local('2026-12-25T18:05'))
})

test('now marker advances', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  await page.clock.fastForward('10:00')
  await expect(page.getByTestId('scrubber')).toContainText('18.15')
})

test('jump to tonight and back to now', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  await page.getByRole('button', { name: 'Sat 26.12.' }).click()
  await page.getByLabel('Time of day').selectOption('21:00')
  await expect(page.getByTestId('scrubber')).toContainText('21.00')
  await expectRowsAt(page, local('2026-12-26T21:00'))
  expect(page.url()).toContain('t=2026-12-26T21:00')

  await page.getByRole('button', { name: 'Now', exact: true }).click()
  await expect(page.getByTestId('scrubber')).toContainText('18.05')
  await expect(page.getByRole('button', { name: 'Fri 25.12.' })).toHaveAttribute('aria-pressed', 'true')
  await expectRowsAt(page, local('2026-12-25T18:05'))
})

test('controls stay visible when scrolled to the last channel', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  const list = page.getByTestId('phone-list')
  await list.evaluate((el) => (el.scrollTop = el.scrollHeight))
  await expect(page.locator('[data-channel]').last()).toBeInViewport()
  await expect(page.getByRole('button', { name: 'Now', exact: true })).toBeInViewport()
  await expect(page.getByRole('button', { name: 'Fri 25.12.' })).toBeInViewport()
  await expect(page.getByTestId('scrubber')).toBeInViewport()
})

test('rows show current and next programme without horizontal scrolling', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  const row = page.locator('[data-channel="1001"]')
  await expect(row.getByTestId('current')).toContainText(/▶ \d\d\.\d\d–\d\d\.\d\d/)
  await expect(row.getByTestId('next')).toContainText(/\d\d\.\d\d/)
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow).toBeLessThanOrEqual(0)
})

test('recording status is shown inline', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  // Recording now at 18:05 on Aurora Two.
  const recording = page.locator('[data-channel="1002"] [data-testid="current"] [data-status]')
  await expect(recording).toHaveAttribute('data-status', 'recording')
  await expect(recording).toContainText('Recording now')

  await page.goto('/#/guide?t=2026-12-26T18:00')
  const will = page.locator('[data-channel="1002"] [data-testid="current"] [data-status]')
  await expect(will).toHaveAttribute('data-status', 'willRecord')
  await expect(will).toContainText('Will record')

  await page.goto('/#/guide?t=2026-12-26T19:05')
  const conflict = page.locator('[data-channel="1004"] [data-testid="current"] [data-status]')
  await expect(conflict).toHaveAttribute('data-status', 'conflict')
  await expect(conflict).toContainText('Conflict')
})

test('scrubbing moves every row to the new time', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  const scrubber = page.getByTestId('scrubber')
  const box = (await scrubber.boundingBox())!
  // 24 hours across the width: 18:05 to 21:30 is 205 minutes.
  const dx = (205 / 1440) * box.width
  const y = box.y + box.height / 2
  const x = box.x + box.width / 2
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x - dx / 2, y, { steps: 5 })
  await page.mouse.move(x - dx, y, { steps: 5 })
  await page.mouse.up()
  // A pixel is 4 minutes, and browsers round the mouse position to pixels.
  await expect(page).toHaveURL(/t=2026-12-25T21:(25|30|35)/)
  const t = /t=([\d-]+T[\d:]+)/.exec(page.url())![1]
  await expect(scrubber).toContainText(t.slice(11).replace(':', '.'))
  await expectRowsAt(page, local(t))
})

test('the top bar fits with the replay badge and a conflict', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  await expect(page.getByTestId('conflict-count')).toBeVisible()
  await expect(page.getByText('Replay', { exact: true })).toBeVisible()
  const cut = await page.locator('.title-row').evaluate((row) => {
    const parts = [...row.querySelectorAll<HTMLElement>('button, .badge, .freshness')]
    return parts.filter((el) => el.scrollWidth > el.clientWidth).map((el) => el.textContent)
  })
  expect(cut).toEqual([])
})
