// Single-channel day view.
import { expect, loaded, phone, test } from './fixtures'

for (const viewport of [phone, { width: 1280, height: 800 }]) {
  test(`tapping a channel at 20:00 lists its day at 20:00 (${viewport.width} px)`, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto('/#/guide?t=2026-12-25T20:00')
    await loaded(page)
    const label = viewport.width < 600 ? '[data-channel="1003"] .channel' : '[data-channel-label="1003"]'
    await page.locator(label).click()
    const view = page.getByTestId('channel-day')
    await expect(view.getByRole('heading')).toContainText('Channel Three')
    await expect(view.getByRole('heading')).toContainText('Fri 25.12.')
    await expect(page).toHaveURL(/#\/channel\?t=2026-12-25T20:00&ch=1003/)

    // The programme airing at 20:00 is scrolled to the top, as far as the list scrolls.
    const airing = view.locator('.prog.selected')
    await expect(airing).toHaveCount(1)
    const times = (await airing.locator('.time').textContent())!.split('–')
    expect(times[0] <= '20.00' && times[1] > '20.00').toBeTruthy()
    await expect(airing).toBeInViewport()
    await expect
      .poll(() =>
        view.locator('.list').evaluate((el) => {
          const target = (el.querySelector('.prog.selected') as HTMLElement).offsetTop
          return el.scrollTop - Math.min(target, el.scrollHeight - el.clientHeight)
        }),
      )
      .toBeCloseTo(0, 0)

    // Every programme of the day is listed in order, from the night.
    const first = (await view.locator('.prog .time').first().textContent())!
    expect(first.startsWith('0') || first.startsWith('23')).toBeTruthy()

    // Back to the guide keeps the time.
    await page.goBack()
    await expect(page).toHaveURL(/#\/guide\?t=2026-12-25T20:00/)
  })
}

test('picking the next day lists the next day', async ({ page }) => {
  await page.setViewportSize(phone)
  await page.goto('/#/channel?t=2026-12-25T20:00&ch=1003')
  await loaded(page)
  const view = page.getByTestId('channel-day')
  await expect(view.getByRole('heading')).toContainText('Fri 25.12.')
  const today = await view.locator('.prog .title').allTextContents()
  await page.getByRole('button', { name: 'Sat 26.12.' }).click()
  await expect(view.getByRole('heading')).toContainText('Sat 26.12.')
  await expect(page).toHaveURL(/t=2026-12-26T20:00/)
  const tomorrow = await view.locator('.prog .title').allTextContents()
  expect(tomorrow.length).toBeGreaterThan(5)
  expect(tomorrow).not.toEqual(today)
  await expect(view.locator('.prog.selected')).toHaveCount(1)
})

test("details' Show channel's day opens the channel at the programme", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/#/guide?p=1002@2026-12-25T16:00:00Z')
  await loaded(page)
  await page.getByRole('button', { name: "Show channel's day" }).click()
  const view = page.getByTestId('channel-day')
  await expect(view.getByRole('heading')).toContainText('Aurora Two')
  await expect(view.locator('.prog.selected .title')).toHaveText('The Snow Queen')
  await expect(page.getByTestId('details')).toHaveCount(0)
})
