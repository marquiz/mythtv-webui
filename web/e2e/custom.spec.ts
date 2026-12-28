// Custom rules: the scenarios of the custom-rules spec.
import type { Page } from '@playwright/test'
import { expect, findUnscheduled, open, test } from './app'

test.use({ viewport: { width: 1280, height: 800 } })

/** Opens the form directly, and returns it. */
async function openForm(page: Page, app: string, query = '') {
  await page.goto(`${app}/#/rule${query}`)
  const form = page.getByTestId('custom-rule')
  await expect(form.getByLabel('Group')).toBeEnabled()
  // Every day has to be loaded for the number of matches.
  await expect(form.getByRole('status')).not.toContainText('still loading')
  return form
}

test('makes a rule from a programme, and undoes it', async ({ page, app, mock }) => {
  const { ref, title } = await findUnscheduled(app, mock, 1007)
  const d = await open(page, app, mock, ref)
  await d.getByTestId('more-options').locator('summary').click()
  await d.getByRole('button', { name: 'Custom rule…' }).click()
  const form = page.getByTestId('custom-rule')
  await expect(form.getByLabel('Record what')).toHaveValue('startsWith')
  await expect(form.getByLabel('Text')).toHaveValue(title)
  await expect(form.getByRole('status')).toContainText(/Matches about \d+ upcoming programme/)
  await expect(form.locator('.item').first()).toContainText(title)
  // The options that compare with a programme are not offered.
  await form.getByTestId('more-options').locator('summary').click()
  await expect(form.getByLabel('Keep at most')).toBeVisible()
  await expect(form.getByRole('checkbox', { name: /^Only/ })).toHaveCount(0)

  await form.getByLabel('Group').selectOption('Series')
  await form.getByRole('button', { name: 'Record all matches' }).click()
  await expect(page).toHaveURL(/#\/upcoming/)
  const notice = page.getByTestId('notice')
  await expect(notice).toContainText(/Saved\. It applies to \d+ upcoming programme/)
  expect(mock.posts).toHaveLength(1)
  expect(mock.posts[0].params).toMatchObject({
    Type: 'Record All',
    SearchType: 'Power Search',
    Title: `${title} (Power Search)`,
    Description: `program.title LIKE '${title}%' ESCAPE '!'`,
    RecGroup: 'Series',
  })

  await notice.getByRole('button', { name: 'Undo' }).click()
  await expect(notice).toHaveCount(0)
  await expect.poll(() => mock.posts.length).toBe(2)
  expect(mock.posts[1].path).toBe('/Dvr/RemoveRecordSchedule')
})

test('makes a rule from a search, on one channel', async ({ page, app, mock }) => {
  await page.goto(`${app}/#/search?q=ne`)
  const search = page.getByTestId('search')
  const link = search.getByRole('button', { name: 'Record everything matching…' })
  await expect(search.locator('.item').first()).toBeVisible()
  await expect(link).toHaveCount(0)
  await search.getByRole('searchbox').fill('news')
  await link.click()

  const form = page.getByTestId('custom-rule')
  await expect(form.getByLabel('Record what')).toHaveValue('contains')
  await expect(form.getByLabel('Text')).toHaveValue('news')
  await expect(form.getByRole('status')).not.toContainText('still loading')
  const all = await form.locator('.item').count()
  await form.getByLabel('Channel').selectOption('1007')
  await expect.poll(() => form.locator('.item').count()).toBeLessThan(all)
  await form.getByTestId('more-options').locator('summary').click()
  await form.getByLabel('Record just one showing').check()
  await form.getByRole('button', { name: 'Record one match' }).click()
  await expect(page.getByTestId('notice')).toContainText('Saved.')
  expect(mock.posts[0].params).toMatchObject({ Type: 'Record One' })
  expect(mock.posts[0].params.Description).toMatch(/^program\.title LIKE '%news%' ESCAPE '!' AND channel\.callsign = '.+'$/)
})

test('takes one channel from the search, and is not offered for other filters', async ({ page, app }) => {
  await page.goto(`${app}/#/search?q=news&on=1007`)
  const link = page.getByRole('button', { name: 'Record everything matching…' })
  const types = page.getByRole('group', { name: 'Types' })
  await expect(link).toBeVisible()
  await types.getByRole('button', { name: 'Sports' }).click()
  await expect(link).toHaveCount(0)
  await types.getByRole('button', { name: 'Sports' }).click()
  await expect(link).toBeVisible()
  await page.getByRole('button', { name: 'Channels' }).click()
  const second = page.getByRole('button', { name: '1 Aurora One', exact: true })
  await second.click()
  await expect(link).toHaveCount(0)
  await second.click()
  await link.click()

  const channel = page.getByTestId('custom-rule').getByLabel('Channel')
  await expect(channel).toHaveValue('1007')
  await page.reload()
  await expect(channel).toHaveValue('1007')
  await channel.selectOption('0')
  await expect(page).toHaveURL(/#\/rule\?m=contains&q=news$/)
})

test('needs three letters, and says when nothing matches yet', async ({ page, app, mock }) => {
  const form = await openForm(page, app)
  const save = form.getByRole('button', { name: 'Record all matches' })
  await form.getByLabel('Text').fill('zz')
  await expect(form.getByRole('status')).toContainText('at least 3 letters')
  await expect(save).toBeDisabled()
  await form.getByLabel('Text').fill("100% Rock'n'Roll")
  await expect(form.getByRole('status')).toContainText('Matches no upcoming programme yet')
  await save.click()
  await expect(page.getByTestId('notice')).toContainText('No upcoming programmes match yet')
  expect(mock.posts[0].params.Description).toBe("program.title LIKE '100!% Rock''n''Roll%' ESCAPE '!'")
})

test('a failure keeps the form, and the same rule is not made twice', async ({ page, app, mock }) => {
  const form = await openForm(page, app, '?m=contains&q=news')
  const save = form.getByRole('button', { name: 'Record all matches' })
  mock.fail = true
  await save.click()
  await expect(form.getByRole('alert')).toContainText('DATABASE ERROR')
  await expect(form.getByLabel('Text')).toHaveValue('news')
  mock.fail = false
  await save.click()
  await expect(page).toHaveURL(/#\/upcoming/)

  await openForm(page, app, '?m=contains&q=news')
  await save.click()
  await expect(form.getByRole('alert')).toContainText('already records these')
  expect(mock.posts).toHaveLength(2)
})

test('own expressions are not offered by default', async ({ page, app }) => {
  const form = await openForm(page, app, '?m=expression')
  await expect(form.getByLabel('Record what')).toHaveValue('startsWith')
  await expect(form.getByLabel('Record what').locator('option')).toHaveCount(2)
})

test.describe('with own expressions', () => {
  test.use({ settings: { CUSTOM_EXPRESSIONS: 'true' } })

  test('shows a syntax error, and saves when it is fixed', async ({ page, app, mock }) => {
    const form = await openForm(page, app)
    await form.getByLabel('Record what').selectOption('expression')
    await form.getByLabel('Name').fill('All news')
    await form.getByRole('textbox', { name: 'Expression' }).fill("program.nope LIKE '%News%'")
    await form.getByRole('button', { name: 'Record all matches' }).click()
    await expect(form.getByRole('alert')).toContainText("Unknown column 'program.nope'")
    await expect(form.getByRole('textbox', { name: 'Expression' })).toHaveValue("program.nope LIKE '%News%'")
    await form.getByRole('textbox', { name: 'Expression' }).fill("program.title LIKE '%News%'")
    await form.getByRole('button', { name: 'Record all matches' }).click()
    await expect(page.getByTestId('notice')).toContainText(/It applies to \d+ upcoming/)
    expect(mock.posts.at(-1)!.params).toMatchObject({
      Title: 'All news (Power Search)',
      Description: "program.title LIKE '%News%'",
    })
  })
})

test.describe('hidden by the configuration', () => {
  test.use({ settings: { RECORDING_OPTIONS_MORE: 'thisChannel' } })

  test('has no links to the form', async ({ page, app, mock }) => {
    const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
    await d.getByTestId('more-options').locator('summary').click()
    await expect(d.getByRole('checkbox', { name: /^Only on/ })).toBeVisible()
    await expect(d.getByRole('button', { name: 'Custom rule…' })).toHaveCount(0)
    await page.goto(`${app}/#/search?q=news`)
    await expect(page.getByTestId('search').locator('.item').first()).toBeVisible()
    await expect(page.getByRole('button', { name: 'Record everything matching…' })).toHaveCount(0)
  })
})

for (const width of [360, 768, 1280]) {
  test(`the form fits at ${width} px`, async ({ page, app }) => {
    await page.setViewportSize({ width, height: 800 })
    const form = await openForm(page, app, '?m=contains&q=news')
    await form.getByTestId('more-options').locator('summary').click()
    for (const control of await form.locator('button, summary, select, input:not([type=checkbox]), label').all()) {
      const box = (await control.boundingBox())!
      expect(box.width).toBeGreaterThanOrEqual(44)
      expect(box.height).toBeGreaterThanOrEqual(43.5)
      expect(box.x + box.width).toBeLessThanOrEqual(width)
    }
    const overflow = await form.locator('.body').evaluate((el) => el.scrollWidth - el.clientWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })
}
