// Touch-first rules: every interactive element is at least 44 x 44 px, or
// has a hit area that large, and nothing depends on hover.
import { expect, loaded, test } from './fixtures'
import type { Page } from '@playwright/test'

const widths = [
  { width: 360, height: 780 },
  { width: 768, height: 1024 },
  { width: 1280, height: 800 },
  { width: 1920, height: 1080 },
]

/** Returns the interactive elements in view that are smaller than 44 x 44. */
async function smallTargets(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const MIN = 44
    const selector = 'button, a[href], input, select, textarea, [role="slider"], [tabindex]:not([tabindex="-1"])'
    const out: string[] = []
    for (const el of document.querySelectorAll<HTMLElement>(selector)) {
      const r = el.getBoundingClientRect()
      const inView = r.bottom > 0 && r.right > 0 && r.top < innerHeight && r.left < innerWidth
      if (!inView || r.width === 0 || r.height === 0) continue
      // A control inside a label is hit through the whole label.
      const label = el.closest('label')
      let w = r.width
      let h = r.height
      if (label) {
        const lr = label.getBoundingClientRect()
        w = Math.max(w, lr.width)
        h = Math.max(h, lr.height)
      }
      // Short grid cells extend their hit area with ::after.
      const after = getComputedStyle(el, '::after')
      if (after.content !== 'none' && after.position === 'absolute') {
        w = Math.max(w, parseFloat(after.width) || 0)
      }
      if (w < MIN - 0.5 || h < MIN - 0.5) {
        const name = (el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 30)
        out.push(`${el.tagName.toLowerCase()}.${el.className} "${name}" ${w.toFixed(0)}x${h.toFixed(0)}`)
      }
    }
    return out
  })
}

/** Returns CSS rules that use :hover, which would hide something from touch. */
async function hoverRules(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const out: string[] = []
    const walk = (rules: CSSRuleList) => {
      for (const rule of rules) {
        if (rule instanceof CSSStyleRule && rule.selectorText.includes(':hover')) out.push(rule.selectorText)
        if ('cssRules' in rule && rule.cssRules) walk(rule.cssRules as CSSRuleList)
      }
    }
    for (const sheet of document.styleSheets) walk(sheet.cssRules)
    return out
  })
}

for (const viewport of widths) {
  test(`touch targets and no hover at ${viewport.width} px`, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto('/')
    await loaded(page)
    expect(await smallTargets(page), 'guide').toEqual([])
    expect(await hoverRules(page)).toEqual([])

    // Details open.
    const target = viewport.width < 600 ? '[data-testid="current"]' : '[data-testid="cells"] .cell:not(.short)'
    await page.locator(target).first().click()
    await expect(page.getByTestId('details')).toContainText('Scheduling disabled')
    expect(await smallTargets(page), 'details').toEqual([])
    await page.getByRole('button', { name: 'Close', exact: true }).click()

    // Upcoming, search, the channel's day and settings.
    await page.goto('/#/upcoming')
    await expect(page.getByTestId('upcoming').locator('.item').first()).toBeVisible()
    expect(await smallTargets(page), 'upcoming').toEqual([])
    await page.goto('/#/search?q=news')
    await expect(page.getByTestId('search').locator('.item').first()).toBeVisible()
    expect(await smallTargets(page), 'search').toEqual([])
    await page.getByRole('button', { name: 'Channels' }).click()
    await page.getByRole('button', { name: '1 Aurora One', exact: true }).click()
    await expect(page.getByRole('button', { name: 'Clear filters' })).toBeVisible()
    expect(await smallTargets(page), 'search filters').toEqual([])
    await page.goto('/#/channel?ch=1001')
    await expect(page.getByTestId('channel-day')).toBeVisible()
    expect(await smallTargets(page), 'channel day').toEqual([])
    await page.goto('/#/settings')
    await expect(page.getByTestId('settings')).toBeVisible()
    expect(await smallTargets(page), 'settings').toEqual([])
  })
}

for (const viewport of widths) {
  test(`fits in Finnish at ${viewport.width} px`, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.addInitScript(() => localStorage.setItem('language', '"fi"'))
    const check = async (view: string) => {
      expect(await smallTargets(page), view).toEqual([])
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      expect(overflow, view).toBeLessThanOrEqual(0)
    }
    await page.goto('/')
    await expect(page.getByText('Ladataan ohjelmaopasta')).toHaveCount(0)
    // The top bar has everything: the badge, the conflicts and the last button.
    await expect(page.getByText('Toisto')).toBeInViewport({ ratio: 1 })
    await expect(page.getByTestId('conflict-count')).toBeInViewport({ ratio: 1 })
    await expect(page.getByRole('button', { name: 'Asetukset' })).toBeInViewport({ ratio: 1 })
    await check('guide')

    const target = viewport.width < 600 ? '[data-testid="current"]' : '[data-testid="cells"] .cell:not(.short)'
    await page.locator(target).first().click()
    await expect(page.getByTestId('details')).toContainText('Ajastus ei ole käytössä')
    await check('details')

    await page.goto('/#/search?q=news&genre=news')
    await expect(page.getByTestId('search').locator('.item').first()).toBeVisible()
    await page.getByRole('button', { name: 'Kanavat' }).click()
    await expect(page.getByRole('button', { name: 'Poista suodattimet' })).toBeVisible()
    await check('search')
    await page.goto('/#/settings')
    await expect(page.getByRole('combobox', { name: 'Kieli' })).toBeVisible()
    await check('settings')
  })
}

test('short-programme chooser options are big enough', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await loaded(page)
  await page.locator('[data-programme="1005@2026-12-25T15:55:00Z"]').click()
  await expect(page.getByRole('dialog', { name: 'Choose a programme' })).toBeVisible()
  expect(await smallTargets(page)).toEqual([])
})

test('the audit catches a small target', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 780 })
  await page.goto('/')
  await loaded(page)
  await page.evaluate(() => {
    const b = document.createElement('button')
    b.textContent = 'tiny'
    b.style.cssText = 'position:fixed;top:300px;left:10px;min-width:0;min-height:0;width:20px;height:20px;padding:0'
    document.body.append(b)
  })
  expect(await smallTargets(page)).toEqual([expect.stringContaining('"tiny" 20x20')])
})
