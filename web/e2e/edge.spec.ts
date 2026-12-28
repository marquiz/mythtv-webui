// Navigating past the end (or before the start) of the guide data.
import { expect, guideAt, loaded, phone, test } from './fixtures'
import type { Page } from '@playwright/test'

// The test process may not run in Helsinki time, so format explicitly.
const helsinki = { timeZone: 'Europe/Helsinki' }

function localMinute(t: Date) {
  // sv-SE formats as "2026-12-27 02:30".
  return t.toLocaleString('sv-SE', { ...helsinki, dateStyle: 'short', timeStyle: 'short' }).replace(' ', 'T')
}

function localTime(t: Date) {
  return t.toLocaleTimeString('fi-FI', { ...helsinki, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
}

async function dataEnd(page: Page): Promise<Date> {
  const g = await guideAt(page, new Date('2026-12-25T10:00:00Z'), new Date('2026-12-25T11:00:00Z'))
  return new Date(g.dataEnd)
}

test('phone: past the last programme says there is no data', async ({ page }) => {
  await page.setViewportSize(phone)
  await page.goto('/')
  await loaded(page)
  const end = await dataEnd(page)
  const later = new Date(end.getTime() + 2 * 3600_000)
  await page.goto(`/#/guide?t=${localMinute(later)}`)
  const notice = page.getByRole('status').filter({ hasText: 'No guide data after' })
  await expect(notice).toBeVisible()
  await expect(notice).toContainText(localTime(end))
  await expect(page.locator('[data-testid="current"]')).toHaveCount(0)
  await expect(page.locator('.prog.empty').first()).toHaveText('No programme')

  await page.getByRole('button', { name: 'Now', exact: true }).click()
  await expect(notice).toHaveCount(0)
})

test('phone: before the first day says there is no data', async ({ page }) => {
  await page.setViewportSize(phone)
  await page.goto('/#/guide?t=2026-12-23T12:00')
  await loaded(page)
  await expect(page.getByRole('status').filter({ hasText: 'No guide data before Thu 24.12. 00.00' })).toBeVisible()
})

test('grid: the time after the data is shaded and labelled', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  const grid = page.getByTestId('grid')
  await grid.evaluate((el) => (el.scrollLeft = el.scrollWidth))
  const noData = page.locator('.no-data')
  await expect(noData).toBeVisible()
  await expect(noData).toContainText('No guide data after')
  await expect(noData.locator('span')).toBeInViewport()
  await expect(page.getByRole('status').filter({ hasText: 'No guide data after' })).toBeVisible()
})
