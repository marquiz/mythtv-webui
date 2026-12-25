// Hiding channels on the device.
import { expect, loaded, phone, test } from './fixtures'

test('hiding channel 3030 persists across reload and sends nothing to the server', async ({ page }) => {
  const writes: string[] = []
  page.on('request', (r) => {
    if (r.method() !== 'GET') writes.push(`${r.method()} ${r.url()}`)
  })
  await page.setViewportSize(phone)
  await page.goto('/')
  await loaded(page)
  await expect(page.locator('[data-channel="1022"]')).toHaveCount(0) // below the fold
  await page.getByTestId('phone-list').evaluate((el) => (el.scrollTop = el.scrollHeight))
  await expect(page.locator('[data-channel="1022"]')).toBeVisible()

  await page.getByRole('button', { name: 'Settings' }).click()
  const settings = page.getByTestId('settings')
  await settings.getByRole('checkbox', { name: '3030 Info Loop' }).uncheck()
  await expect(settings.getByRole('heading', { name: 'Hidden' })).toBeVisible()

  await page.reload()
  await loaded(page)
  await expect(page.getByTestId('settings').getByRole('checkbox', { name: '3030 Info Loop' })).not.toBeChecked()
  await page.getByRole('button', { name: 'Back to the guide' }).click()
  await page.getByTestId('phone-list').evaluate((el) => (el.scrollTop = el.scrollHeight))
  await expect(page.locator('[data-channel="1021"]')).toBeVisible() // Local Weather
  await expect(page.locator('[data-channel="1022"]')).toHaveCount(0)
  expect(writes).toEqual([])
})

test('hidden channels are listed and can be shown again', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await page.evaluate(() => localStorage.setItem('hiddenChannels', '[1022, 1021]'))
  await page.goto('/#/settings')
  await page.reload()
  await loaded(page)
  const hiddenList = page.locator('.hidden-list')
  await expect(hiddenList.locator('li')).toHaveCount(2)
  await hiddenList.locator('li', { hasText: 'info' }).getByRole('button', { name: 'Show' }).click()
  await expect(hiddenList.locator('li')).toHaveCount(1)
  await page.getByRole('button', { name: 'Back to the guide' }).click()
  await page.getByTestId('grid').evaluate((el) => (el.scrollTop = el.scrollHeight))
  await expect(page.locator('[data-channel-label="1022"]')).toBeVisible()
  await expect(page.locator('[data-channel-label="1021"]')).toHaveCount(0)
})
