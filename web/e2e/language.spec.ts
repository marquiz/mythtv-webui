// The language of the UI: the scenarios of the ui-language spec.
import { expect, loaded, phone, test } from './fixtures'

test.beforeEach(({ page }) => page.setViewportSize(phone))

test.describe('with a Finnish browser', () => {
  test.use({ locale: 'fi-FI' })

  test('is in Finnish on the first visit', async ({ page }) => {
    await page.goto('/#/guide?p=1002@2026-12-25T16:00:00Z')
    const details = page.getByTestId('details')
    await expect(details).toContainText('Aurora Two · pe 25.12. 18.00–19.20')
    await expect(details).toContainText('Elokuvat ja draama')
    await expect(details).toContainText('Tallennus käynnissä')
    await expect(details.getByRole('button', { name: 'Näytä kanavan päivä' })).toBeVisible()
    // What comes from MythTV is not translated.
    await expect(details).toContainText('The Snow Queen')
    await expect(page.locator('html')).toHaveAttribute('lang', 'fi')
    await expect(page).toHaveTitle('TV-opas')
  })

  test('can be changed to English and back to automatic', async ({ page }) => {
    await page.goto('/#/settings')
    await page.getByRole('combobox', { name: 'Kieli' }).selectOption('English')
    await page.reload()
    const language = page.getByRole('combobox', { name: 'Language' })
    await expect(language).toHaveValue('en')
    await language.selectOption('Automatic')
    await expect(page.getByRole('heading', { name: 'Asetukset' })).toBeVisible()
    await page.reload()
    await expect(page.getByRole('combobox', { name: 'Kieli' })).toHaveValue('')
  })

  test('shows errors of the server in Finnish', async ({ page }) => {
    await page.route('**/api/mode', (route) =>
      route.fulfill({ status: 502, json: { code: 'unreachable', error: 'MythTV is unreachable' } }),
    )
    await page.goto('/')
    await expect(page.getByRole('alert')).toContainText('Ohjelmaopasta ei voi ladata')
    await expect(page.getByRole('alert')).toContainText('MythTV:hen ei saada yhteyttä')
    await expect(page.getByRole('button', { name: 'Yritä uudelleen' })).toBeVisible()
  })
})

test.describe('with a Swedish browser', () => {
  test.use({ locale: 'sv-SE' })

  test('is in English', async ({ page }) => {
    await page.goto('/')
    await loaded(page)
    await expect(page.getByRole('button', { name: 'Upcoming' })).toBeVisible()
    await expect(page.locator('html')).toHaveAttribute('lang', 'en')
  })
})

test('changes at once, and is remembered', async ({ page }) => {
  const writes: string[] = []
  page.on('request', (r) => {
    if (r.method() !== 'GET') writes.push(`${r.method()} ${r.url()}`)
  })
  await page.goto('/')
  await loaded(page)
  await expect(page.getByRole('button', { name: 'Fri 25.12.' })).toBeVisible()
  await page.getByRole('button', { name: 'Settings' }).click()
  // Lost if the page were loaded again.
  await page.evaluate(() => Object.assign(window, { sameDocument: true }))
  await page.getByRole('combobox', { name: 'Language' }).selectOption('Suomi')
  await expect(page.getByRole('heading', { name: 'Asetukset' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'pe 25.12.' })).toBeVisible()
  expect(await page.evaluate(() => 'sameDocument' in window)).toBe(true)
  await expect(page).toHaveURL(/#\/settings/)

  await page.reload()
  await expect(page.getByRole('button', { name: 'Tulevat' })).toBeVisible()
  expect(writes).toEqual([])
})
