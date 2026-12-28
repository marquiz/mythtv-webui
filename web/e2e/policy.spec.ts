// The content policy is in use, and the check for violations in the other tests
// notices them.
import { expect, test } from '@playwright/test'
import { policyViolations } from './fixtures'

test('content from elsewhere is blocked and noticed', async ({ page }) => {
  const violations = policyViolations(page)
  await page.goto('/')
  expect(violations).toEqual([])
  await page.evaluate(() => {
    const script = document.createElement('script')
    script.textContent = 'document.title = "changed"'
    document.head.append(script)
  })
  await expect.poll(() => violations.length).toBeGreaterThan(0)
  await expect(page).not.toHaveTitle('changed')
})
