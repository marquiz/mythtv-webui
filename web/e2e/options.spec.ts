// The recording options: the scenarios of the recording-options spec.
import type { Locator } from '@playwright/test'
import { expect, findUnscheduled, open, test } from './app'

const every =
  'thisChannel,thisTime,thisWeekday,thisEpisode,oneShowing,repeats,keepAtMost,startEarly,endLate,priority,autoExpire'

test.use({ viewport: { width: 1280, height: 800 }, settings: { RECORDING_OPTIONS_MORE: every } })

/** Opens "More options" and returns the section. */
async function openMore(details: Locator) {
  const more = details.getByTestId('more-options')
  await more.locator('summary').click()
  return more
}

test('records in the chosen group', async ({ page, app, mock }) => {
  const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
  const group = d.getByLabel('Group')
  await expect(group).toHaveValue('Films')
  await expect(group.locator('option')).toHaveText(['Default', 'Films', 'Series'])
  await group.selectOption('Series')
  await d.getByRole('button', { name: 'Record series' }).click()
  await expect(d).toContainText('(Record All)')
  expect(mock.posts).toHaveLength(1)
  expect(mock.posts[0].params).toMatchObject({ Type: 'Record All', RecGroup: 'Series', EndOffset: 0 })

  // The next recording starts from the defaults again.
  await d.getByRole('button', { name: 'Stop recording series' }).click()
  await d.getByTestId('confirm').getByRole('button', { name: 'Stop recording series' }).click()
  await expect(group).toHaveValue('Films')
})

test('more options are closed, and tell what is changed', async ({ page, app, mock }) => {
  const { ref, title } = await findUnscheduled(app, mock, 1007)
  const d = await open(page, app, mock, ref)
  const more = d.getByTestId('more-options')
  await expect(more.getByLabel('End late')).toBeHidden()
  await openMore(d)
  await more.getByLabel('End late').selectOption('10')
  await more.getByRole('checkbox', { name: /^Only on (?!.*day)/ }).check()
  await more.getByLabel('Record just one showing').check()
  await expect(d).toContainText(`one showing of “${title}`)
  await more.locator('summary').click()
  await expect(more.getByLabel('End late')).toBeHidden()
  await expect(more.locator('summary')).toContainText('3 changed')

  await d.getByRole('button', { name: 'Record series' }).click()
  await expect(d).toContainText('(Record One)')
  expect(mock.posts[0].params).toMatchObject({
    Type: 'Record One',
    EndOffset: 10,
    Filter: 1024,
    RecGroup: 'Films',
    DupMethod: 'Subtitle and Description',
  })
})

test('series options do not affect one showing', async ({ page, app, mock }) => {
  const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
  const more = await openMore(d)
  await more.getByLabel('Record just one showing').check()
  await more.getByLabel('Keep at most').selectOption('3')
  await more.getByLabel('Priority').selectOption('2')
  await expect(more).toContainText('the oldest recording is deleted')
  await d.getByRole('button', { name: 'Record this showing' }).click()
  await expect(d).toContainText('(Single Record)')
  expect(mock.posts[0].params).toMatchObject({ Type: 'Single Record', RecPriority: 2, MaxEpisodes: 0 })
})

test('the weekday and the time exclude each other', async ({ page, app, mock }) => {
  const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
  const more = await openMore(d)
  const time = more.getByRole('checkbox', { name: /^Only at .*, any day$/ })
  const weekday = more.getByRole('checkbox', { name: /^Only on \w+days at / })
  await time.check()
  await weekday.check()
  await expect(time).not.toBeChecked()
  await expect(more.locator('summary')).toContainText('1 changed')
  await time.check()
  await expect(weekday).not.toBeChecked()
})

test('options are reset for another programme, and kept after a failure', async ({ page, app, mock }) => {
  const { ref } = await findUnscheduled(app, mock, 1007)
  const other = await findUnscheduled(app, mock, 1008)
  const d = await open(page, app, mock, ref)
  await d.getByLabel('Group').selectOption('Series')
  mock.fail = true
  await d.getByRole('button', { name: 'Record this showing' }).click()
  await expect(page.getByTestId('notice')).toContainText('Not saved')
  await expect(d.getByLabel('Group')).toHaveValue('Series')
  mock.fail = false

  await open(page, app, mock, other.ref)
  await expect(d.getByLabel('Group')).toHaveValue('Films')
  await open(page, app, mock, ref)
  await expect(d.getByLabel('Group')).toHaveValue('Films')
})

test('recording works when the options cannot be loaded', async ({ page, app, mock }) => {
  mock.failGroups = true
  const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
  await expect(d.getByRole('alert')).toContainText('options could not be loaded')
  await expect(d.getByLabel('Group')).toHaveCount(0)
  mock.failGroups = false
  await d.getByRole('button', { name: 'Retry' }).click()
  await expect(d.getByLabel('Group')).toHaveValue('Films')

  mock.failGroups = true
  await page.reload()
  await expect(d.getByRole('alert')).toBeVisible()
  await d.getByRole('button', { name: 'Record this showing' }).click()
  await expect(d).toContainText('(Single Record)')
  expect(mock.posts[0].params.RecGroup).toBe('Films')
})

for (const width of [360, 768, 1280, 1920]) {
  test(`the options are big enough and fit at ${width} px`, async ({ page, app, mock }) => {
    await page.setViewportSize({ width, height: 800 })
    const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
    await openMore(d)
    await expect(d.getByLabel('Group')).toBeEnabled()
    for (const control of await d.locator('button, summary, select, label').all()) {
      const box = (await control.boundingBox())!
      expect(box.width).toBeGreaterThanOrEqual(44)
      expect(box.height).toBeGreaterThanOrEqual(43.5)
      expect(box.x + box.width).toBeLessThanOrEqual(width)
    }
    const overflow = await d.locator('.body').evaluate((el) => el.scrollWidth - el.clientWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })
}

test.describe('without configuration', () => {
  test.use({ settings: {} })

  test('the less common options are hidden', async ({ page, app, mock }) => {
    const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
    await expect(d.getByLabel('Group')).toBeVisible()
    const more = await openMore(d)
    await expect(more.getByLabel('Keep at most')).toBeVisible()
    await expect(more.getByLabel('Delete when the disk is full')).toBeVisible()
    for (const hidden of ['Start early', 'End late', 'Priority']) {
      await expect(d.getByLabel(hidden)).toHaveCount(0)
    }
  })
})

test.describe('configured options', () => {
  test.use({ settings: { RECORDING_OPTIONS_MAIN: 'group,endLate', RECORDING_OPTIONS_MORE: 'thisChannel' } })

  test('are where the lists say, and the rest are hidden', async ({ page, app, mock }) => {
    const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
    await expect(d.getByLabel('Group')).toBeVisible()
    await expect(d.getByLabel('End late')).toBeVisible()
    const more = await openMore(d)
    await expect(more.locator('label')).toHaveCount(1)
    await expect(more.getByRole('checkbox', { name: /^Only on/ })).toBeVisible()
    await expect(d.getByLabel('Priority')).toHaveCount(0)
  })
})

test.describe('nothing under "More options"', () => {
  test.use({ settings: { RECORDING_OPTIONS_MORE: 'none' } })

  test('hides the section', async ({ page, app, mock }) => {
    const d = await open(page, app, mock, (await findUnscheduled(app, mock, 1007)).ref)
    await expect(d.getByLabel('Group')).toHaveValue('Films')
    await expect(d.getByTestId('more-options')).toHaveCount(0)
  })
})
