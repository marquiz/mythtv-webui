// Search by title: the scenarios of the guide-search spec.
import type { Page } from '@playwright/test'
import { expect, loaded, phone, test } from './fixtures'

const desktop = { width: 1280, height: 800 }

function field(page: Page) {
  return page.getByRole('searchbox', { name: 'Search by title' })
}

for (const viewport of [phone, desktop]) {
  test(`finds programmes and opens one (${viewport.width} px)`, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto('/')
    await loaded(page)
    await page.getByRole('button', { name: 'Search' }).click()
    await expect(field(page)).toBeFocused()
    await expect(page.getByRole('status')).toContainText('at least 2 letters')

    await field(page).fill('winter t')
    const view = page.getByTestId('search')
    await expect(view.getByRole('status')).toHaveText('1 match.')
    await expect(view.getByRole('heading')).toHaveText(['la 26.12.'])
    const item = view.locator('.item')
    await expect(item).toContainText('18.00–19.30 · Aurora Two')
    await expect(item).toContainText('Winter Tales (S)')
    await expect(item.locator('[data-status="willRecord"]')).toBeVisible()
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(0)

    await item.click()
    const details = page.getByTestId('details')
    await expect(details).toContainText('Winter Tales')
    await page.goBack()
    await expect(details).toHaveCount(0)
    await expect(item).toHaveCount(1)

    await item.click()
    await details.getByRole('button', { name: 'Show in guide' }).click()
    await expect(page).toHaveURL(/#\/guide\?t=2026-12-26T18:00&ch=1002$/)
  })
}

test('the text is kept in the URL, and typing adds no history', async ({ page }) => {
  await page.setViewportSize(phone)
  await page.goto('/#/guide?t=2026-12-26T20:00&ch=1003')
  await loaded(page)
  await page.getByRole('button', { name: 'Search' }).click()
  await field(page).pressSequentially('sing along')
  await expect(page.getByTestId('search').locator('.item').first()).toBeVisible()

  await page.reload()
  await loaded(page)
  await expect(field(page)).toHaveValue('sing along')
  await expect(page.getByTestId('search').locator('.item').first()).toBeVisible()

  await page.goBack()
  await expect(page).toHaveURL(/#\/guide\?t=2026-12-26T20:00&ch=1003$/)
})

test('the back button returns to the guide at the same place', async ({ page }) => {
  await page.setViewportSize(phone)
  await page.goto('/#/guide?t=2026-12-26T20:00&ch=1003')
  await loaded(page)
  await page.getByRole('button', { name: 'Search' }).click()
  await field(page).fill('bay')
  await page.getByRole('button', { name: 'Back to the guide' }).click()
  await expect(page.getByTestId('phone-list')).toBeVisible()
  await expect(page).toHaveURL(/#\/guide\?t=2026-12-26T20:00&ch=1003$/)
})

test('says when nothing matches', async ({ page }) => {
  await page.goto('/#/search?q=nosuchtitle')
  await expect(page.getByTestId('search').getByRole('status')).toHaveText('No upcoming programme matches.')
})

test('limits a long list', async ({ page }) => {
  await page.goto('/#/search?q=th')
  const view = page.getByTestId('search')
  await expect(view.getByRole('status')).toHaveText(/^\d{3} matches, showing the first 200\.\s*$/)
  await expect(view.locator('.item')).toHaveCount(200)
})

test('leaves out hidden channels', async ({ page }) => {
  await page.goto('/')
  await page.evaluate(() => localStorage.setItem('hiddenChannels', '[1002]'))
  await page.goto('/#/search?q=winter%20tales%20(s)')
  await page.reload()
  await expect(page.getByTestId('search').getByRole('status')).toHaveText('No upcoming programme matches.')
})

test('says that days are still loading, and adds matches as they arrive', async ({ page }) => {
  // Hold back every day but the first one requested, which is today.
  let release = () => {}
  const held = new Promise<void>((resolve) => (release = resolve))
  let requests = 0
  await page.route('**/api/guide?*', async (route) => {
    requests++
    if (requests > 1) await held
    await route.continue()
  })
  await page.goto('/#/search?q=winter%20tales%20(s)')
  const status = page.getByTestId('search').getByRole('status')
  await expect(status).toHaveText('No matches yet. Some days are still loading.')
  release()
  await expect(status).toHaveText('1 match.')
})
