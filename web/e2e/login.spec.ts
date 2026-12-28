// Going to the login when the server asks for it, and back to the same view.
// The login itself is faked here; internal/auth tests it.
import type { Page } from '@playwright/test'
import { expect, loaded, phone, test } from './fixtures'

const programme = '/#/guide?t=2026-12-26T19:00&ch=1004&p=1004@2026-12-26T17:00:00Z'

/** Fakes a server that requires a login, which succeeds unless it is held. */
async function requireLogin(page: Page) {
  const fake = { signedIn: false, hold: false, logins: 0 }
  await page.route('**/api/**', async (route) => {
    if (fake.signedIn) await route.fallback()
    else await route.fulfill({ status: 401, json: { error: 'login required' } })
  })
  await page.route('**/auth/login', async (route) => {
    fake.logins++
    if (fake.hold) {
      await route.fulfill({ contentType: 'text/html', body: 'Sign in' })
      return
    }
    fake.signedIn = true
    await route.fulfill({ contentType: 'text/html', body: '<script>location.replace("/")</script>' })
  })
  return fake
}

test.beforeEach(({ page }) => page.setViewportSize(phone))

test('a link to a programme opens it after the login', async ({ page }) => {
  const fake = await requireLogin(page)
  await page.goto(programme)
  await expect(page.getByTestId('details')).toContainText('Home for the Holidays')
  await expect(page).toHaveURL(/p=1004@2026-12-26T17:00:00Z/)
  expect(fake.logins).toBe(1)
})

test('the login is opened once, without an error', async ({ page }) => {
  let navigations = 0
  await page.route('**/api/**', (route) => route.fulfill({ status: 401, json: { error: 'login required' } }))
  // No content: the browser stays on the page.
  await page.route('**/auth/login', async (route) => {
    navigations++
    await route.fulfill({ status: 204 })
  })
  await page.goto('/')
  await expect.poll(() => navigations).toBe(1)
  await page.waitForTimeout(500)
  await expect(page.getByText('Loading the guide')).toBeVisible()
  await expect(page.getByText('Cannot load the guide')).toHaveCount(0)
  expect(navigations).toBe(1)

  // The back button brings the page back as it was left: it starts again.
  await page.evaluate(() => window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true })))
  await expect.poll(() => navigations).toBe(2)
})

test('a request cancelled by leaving for the login shows no error', async ({ page }) => {
  let navigations = 0
  let cancelled = 0
  await page.route('**/api/**', (route) => route.fulfill({ status: 401, json: { error: 'login required' } }))
  await page.route('**/api/mode', async (route) => {
    await expect.poll(() => navigations).toBe(1)
    await route.abort()
    cancelled++
  })
  await page.route('**/auth/login', async (route) => {
    navigations++
    await route.fulfill({ status: 204 })
  })
  await page.goto('/')
  await expect.poll(() => cancelled).toBeGreaterThan(0)
  await page.waitForTimeout(500)
  await expect(page.getByText('Loading the guide')).toBeVisible()
  await expect(page.getByText('Cannot load the guide')).toHaveCount(0)
})

test('the session ends while the guide is open', async ({ page }) => {
  const fake = await requireLogin(page)
  fake.signedIn = true
  await page.goto('/#/upcoming')
  await loaded(page)
  await expect(page.getByTestId('upcoming')).toContainText('Home for the Holidays')
  // The other days are loaded in the background.
  await page.waitForLoadState('networkidle')
  fake.signedIn = false
  await page.clock.runFor(5 * 60_000)
  await expect.poll(() => fake.logins).toBe(1)
  await expect(page.getByTestId('upcoming')).toContainText('Home for the Holidays')
  await expect(page).toHaveURL(/#\/upcoming/)
})

test('errors are shown again if the login does not open', async ({ page }) => {
  const fake = await requireLogin(page)
  fake.signedIn = true
  await page.goto('/#/upcoming')
  await loaded(page)
  // The other days are loaded in the background.
  await page.waitForLoadState('networkidle')
  let navigations = 0
  // No content: the browser stays on the page.
  await page.route('**/auth/login', async (route) => {
    navigations++
    await route.fulfill({ status: 204 })
  })
  fake.signedIn = false
  await page.clock.runFor(5 * 60_000)
  await expect.poll(() => navigations).toBe(1)
  const retry = page.getByRole('button', { name: 'Retry' })
  await expect(retry).toHaveCount(0)
  await page.clock.runFor(30_000)
  await expect(retry).toBeVisible()

  // Signed in from another tab: the page works again.
  fake.signedIn = true
  await retry.click()
  await expect(retry).toHaveCount(0)

  await page.route('**/api/**', (route) => route.abort())
  await page.clock.runFor(5 * 60_000)
  await expect(retry).toBeVisible()
  expect(navigations).toBe(1)
})

test('a link wins over the view of an abandoned login', async ({ page }) => {
  const fake = await requireLogin(page)
  fake.hold = true
  await page.goto('/#/settings')
  await expect(page.getByText('Sign in')).toBeVisible()
  fake.signedIn = true
  await page.goto(programme)
  await expect(page.getByTestId('details')).toContainText('Home for the Holidays')
  // Nor does it come back later.
  await page.goto('about:blank')
  await page.goto('/')
  await loaded(page)
  await expect(page).not.toHaveURL(/settings/)
})
