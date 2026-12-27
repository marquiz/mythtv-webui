<!-- Programme details: a bottom sheet below 600 px (swipe down or close), a
     modal sheet from 600 to 1023 px, and a side panel from 1024 px that
     leaves the grid usable. Fields known from the guide show at once; the
     rest are filled in from the details endpoint. -->
<script lang="ts" module>
  export type Placement = 'sheet' | 'modal' | 'side'
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import RecordingOptions from './RecordingOptions.svelte'
  import StatusIcon from './StatusIcon.svelte'
  import type { Action, Channel, Details, Mode, OptionsReply, Programme, RuleType } from '../lib/api.gen'
  import { ApiError } from '../lib/api'
  import { genreLabels } from '../lib/genre'
  import { describeSeries, type OptionValues } from '../lib/options'
  import { formatDay, formatDuration, formatTime, formatWeekday, minutesBetween } from '../lib/time'
  import type { Change } from '../lib/store.svelte'
  import type { ProgrammeRef } from '../lib/url'

  let {
    programme,
    known,
    channel,
    mode,
    placement,
    version,
    changing,
    load,
    loadOptions,
    onChange,
    onCustomRule,
    onClose,
    onShowInGuide,
    onChannelDay,
  }: {
    programme: ProgrammeRef
    /** The programme as known from the guide, if loaded. */
    known: Programme | undefined
    channel: Channel | undefined
    mode: Mode | null
    placement: Placement
    /** Changes when the details should be fetched again. */
    version: number
    /** The change being made to the schedule, if any. */
    changing: Change | null
    load: (channelId: number, start: string) => Promise<Details>
    loadOptions: (channelId: number, start: string) => Promise<OptionsReply>
    onChange: (c: Change) => void
    /** Opens the form for a custom rule for a title. */
    onCustomRule: (title: string) => void
    onClose: () => void
    /** Set outside the guide view. */
    onShowInGuide?: (p: ProgrammeRef) => void
    onChannelDay: (p: ProgrammeRef) => void
  } = $props()

  const ruleNames: Record<RuleType, string> = {
    '': '',
    single: 'Single Record',
    daily: 'Record Daily',
    all: 'Record All',
    weekly: 'Record Weekly',
    one: 'Record One',
    override: 'Override',
    dontRecord: "Don't Record",
    template: 'Template',
    other: 'Other rule',
  }

  let details = $state<Details | null>(null)
  let error = $state<ApiError | null>(null)
  let closeButton: HTMLButtonElement | undefined = $state()

  const shown = $derived<Programme | Details | undefined>(details ?? known)

  async function fetchDetails(ref: ProgrammeRef) {
    error = null
    try {
      const d = await load(ref.channelId, ref.start)
      if (ref === programme) details = d
    } catch (e) {
      if (ref === programme) error = e instanceof ApiError ? e : new ApiError(0, String(e))
    }
  }

  // (Re)load when the programme changes, and in place on a new version.
  let shownRef: ProgrammeRef | null = null
  $effect(() => {
    version
    if (shownRef !== programme) {
      shownRef = programme
      details = null
      confirming = false
    }
    fetchDetails(programme)
  })

  /** Asking for confirmation before removing a series rule. */
  let confirming = $state(false)

  const removeLabels: Partial<Record<RuleType, string>> = {
    single: 'Cancel recording',
    all: 'Stop recording series',
    one: 'Stop recording series',
    dontRecord: 'Record this showing again',
  }

  const actions = $derived<Action[]>(mode?.writesEnabled ? (details?.actions ?? []) : [])
  /** The title as MythTV matches it, with the rating. */
  const fullTitle = $derived(shown ? shown.title + (shown.rating ? ` (${shown.rating})` : '') : '')

  // The native guide opens its rule editor for a programme.
  const nativeRuleUrl = $derived.by((): string => {
    if (!mode?.nativeUrl || !details?.ruleType || details.actions.includes('removeRule')) return ''
    const q = new URLSearchParams({
      Chanid: String(programme.channelId),
      StartTime: programme.start,
      Schedule: '1',
    })
    return `${mode.nativeUrl.replace(/\/$/, '')}/dashboard/program-guide?${q}`
  })

  /** The recording options that the user has changed. */
  let options = $state<OptionValues>({})

  function record(kind: 'recordShowing' | 'recordSeries') {
    onChange({ kind, channelId: programme.channelId, start: programme.start, options })
  }

  function skip() {
    onChange({ kind: 'skip', channelId: programme.channelId, start: programme.start })
  }

  function removeRule() {
    if (!details?.ruleId) return
    if ((details.ruleType === 'all' || details.ruleType === 'one') && !confirming) {
      confirming = true
      return
    }
    confirming = false
    onChange({ kind: 'removeRule', ruleId: details.ruleId })
  }

  function upcomingText(n: number): string {
    if (n === 0) return 'It has no upcoming recordings.'
    if (n === 1) return '1 upcoming recording will be cancelled.'
    return `${n} upcoming recordings will be cancelled.`
  }

  onMount(() => closeButton?.focus())

  // Swipe the sheet down to dismiss it.
  let dragY = $state(0)
  let dragStart: number | null = null

  function dragDown(e: PointerEvent) {
    if (placement !== 'sheet') return
    dragStart = e.clientY
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  }

  function dragMove(e: PointerEvent) {
    if (dragStart !== null) dragY = Math.max(0, e.clientY - dragStart)
  }

  function dragEnd() {
    if (dragStart === null) return
    dragStart = null
    if (dragY > 80) onClose()
    dragY = 0
  }

  const start = $derived(new Date(programme.start))
  const end = $derived(shown ? new Date(shown.end) : null)
  const channelName = $derived(channel?.name ?? `Channel ${programme.channelId}`)
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onClose()} />

{#snippet label(kind: Action, text: string)}
  {#if changing?.kind === kind}<span class="spinner" aria-hidden="true"></span>{/if}
  {text}
{/snippet}

{#if placement !== 'side'}
  <div class="backdrop" onclick={onClose} aria-hidden="true"></div>
{/if}

<div
  class="details {placement}"
  role="dialog"
  aria-modal={placement !== 'side'}
  aria-labelledby="details-title"
  style:transform={dragY ? `translateY(${dragY}px)` : undefined}
  data-testid="details"
  data-placement={placement}
>
  <div
    class="head"
    role="presentation"
    onpointerdown={dragDown}
    onpointermove={dragMove}
    onpointerup={dragEnd}
    onpointercancel={dragEnd}
    data-testid="details-head"
  >
    {#if placement === 'sheet'}<span class="handle" aria-hidden="true"></span>{/if}
    <h2 id="details-title">
      {shown?.title ?? ''}
      {#if shown?.rating}<span class="rating">({shown.rating})</span>{/if}
    </h2>
    <button class="close" bind:this={closeButton} onclick={onClose} aria-label="Close">
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M6 6l12 12M18 6 6 18" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
    </button>
  </div>

  <div class="body">
    {#if details?.subtitle}<p class="subtitle">{details.subtitle}</p>{/if}
    <p class="when">
      {channelName} · {formatDay(start)}
      {formatTime(start)}{#if end}–{formatTime(end)}{/if}
    </p>
    <p class="facts">
      {#if end}<span>{formatDuration(minutesBetween(start, end))}</span>{/if}
      {#if shown?.genre}
        <span class="genre" data-genre={shown.genre}>{genreLabels[shown.genre]}</span>
      {:else if details?.category}
        <span>{details.category}</span>
      {/if}
      {#if details?.season || details?.episode}
        <span>
          {#if details.season}S{details.season}{/if}
          {#if details.episode}E{details.episode}{#if details.totalEpisodes}/{details.totalEpisodes}{/if}{/if}
        </span>
      {/if}
      {#if details?.repeat}<span>Repeat</span>{/if}
    </p>

    {#if shown && shown.status !== 'none'}
      <p class="status">
        <StatusIcon status={shown.status} showLabel />
        {#if details?.ruleType}<span class="rule">({ruleNames[details.ruleType]})</span>{/if}
      </p>
    {:else if details?.statusName}
      <p class="status muted">{details.statusName}</p>
    {/if}

    {#if error}
      <p class="error" role="alert">
        Could not load the details: {error.message}
        <button onclick={() => fetchDetails(programme)}>Retry</button>
      </p>
    {:else if !details}
      <p class="muted">Loading…</p>
    {:else if details.description}
      <p class="description">{details.description}</p>
    {/if}

    <div class="actions">
      {#if !mode?.writesEnabled}
        <p class="disabled" data-testid="scheduling-disabled">Scheduling disabled</p>
      {/if}
      {#if confirming && details}
        <div class="confirm" role="alertdialog" aria-labelledby="confirm-text" data-testid="confirm">
          <p id="confirm-text">
            Stop recording every showing of “{details.ruleTitle}”? {upcomingText(details.ruleUpcoming ?? 0)}
          </p>
          {#if details.ruleExpression}<p class="expression">It matches <code>{details.ruleExpression}</code></p>{/if}
          <button class="primary" onclick={removeRule}>Stop recording series</button>
          <button onclick={() => (confirming = false)}>Keep</button>
        </div>
      {:else}
        {#if mode && details && actions.includes('recordShowing')}
          {#key `${programme.channelId}@${programme.start}`}
            <RecordingOptions
              layout={mode.options}
              programme={{
                channel: channelName,
                weekday: formatWeekday(start),
                time: formatTime(start),
                hasDescription: !!details.description,
              }}
              bind:choice={options}
              load={() => loadOptions(programme.channelId, programme.start)}
              onCustomRule={() => onCustomRule(shown?.title ?? '')}
            >
              {#snippet buttons(values)}
                <button class="primary" disabled={changing !== null} onclick={() => record('recordShowing')}>
                  {@render label('recordShowing', 'Record this showing')}
                </button>
                <button disabled={changing !== null} onclick={() => record('recordSeries')}>
                  {@render label('recordSeries', 'Record series')}
                </button>
                <p class="note">
                  {describeSeries(fullTitle, values, channelName, formatWeekday(start), formatTime(start))}
                </p>
              {/snippet}
            </RecordingOptions>
          {/key}
        {/if}
        {#if actions.includes('skip')}
          <button disabled={changing !== null} onclick={skip}>
            {@render label('skip', "Don't record this showing")}
          </button>
        {/if}
        {#if actions.includes('removeRule') && details?.ruleType}
          <button disabled={changing !== null} onclick={removeRule}>
            {@render label('removeRule', removeLabels[details.ruleType] ?? 'Remove rule')}
          </button>
        {/if}
      {/if}
      {#if nativeRuleUrl}
        <a class="button" href={nativeRuleUrl} target="_blank" rel="noopener">Open the rule in MythTV</a>
      {/if}
      {#if onShowInGuide}
        <button onclick={() => onShowInGuide(programme)}>Show in guide</button>
      {/if}
      <button onclick={() => onChannelDay(programme)}>Show channel's day</button>
    </div>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgb(0 0 0 / 0.35);
    z-index: 40;
  }
  .details {
    background: var(--surface);
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
  .details.sheet {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    max-height: 85dvh;
    border-radius: 16px 16px 0 0;
    box-shadow: var(--shadow);
    z-index: 41;
  }
  .details.modal {
    position: fixed;
    left: 50%;
    top: 50%;
    translate: -50% -50%;
    width: min(560px, calc(100vw - 32px));
    max-height: calc(100dvh - 64px);
    border-radius: 12px;
    box-shadow: var(--shadow);
    z-index: 41;
  }
  .details.side {
    flex: none;
    width: 360px;
    border-left: 1px solid var(--line);
  }
  .head {
    flex: none;
    position: relative;
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 12px 8px 4px 16px;
    touch-action: none;
  }
  .sheet .head {
    padding-top: 20px;
    cursor: grab;
  }
  .handle {
    position: absolute;
    top: 8px;
    left: 50%;
    translate: -50% 0;
    width: 40px;
    height: 4px;
    border-radius: 2px;
    background: var(--line);
  }
  h2 {
    flex: 1;
    margin: 6px 0 0;
    font-size: 1.15rem;
    line-height: 1.25;
  }
  .rating {
    color: var(--muted);
    font-weight: 400;
  }
  .close {
    flex: none;
    border: none;
    background: none;
    padding: 0;
  }
  .body {
    overflow-y: auto;
    padding: 0 16px 16px;
  }
  p {
    margin: 6px 0;
  }
  .subtitle {
    font-style: italic;
  }
  .when {
    font-weight: 600;
  }
  .facts {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    color: var(--muted);
  }
  .genre::before {
    content: '';
    display: inline-block;
    width: 10px;
    height: 10px;
    margin-right: 6px;
    border-radius: 3px;
    background: var(--genre);
  }
  .status {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .rule,
  .muted {
    color: var(--muted);
  }
  .description {
    white-space: pre-line;
  }
  .error {
    color: var(--error);
  }
  .actions {
    margin-top: 16px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .note {
    margin: -2px 0 4px;
    color: var(--muted);
    font-size: 0.85rem;
  }
  .expression {
    overflow-wrap: anywhere;
  }
  .confirm {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 12px;
    border: 1px solid var(--error);
    border-radius: 8px;
  }
  .confirm p {
    margin: 0;
  }
  .button {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: var(--tap);
    border: 1px solid var(--line);
    border-radius: 8px;
    text-decoration: none;
    color: inherit;
  }
  .disabled {
    color: var(--muted);
    border: 1px dashed var(--line);
    border-radius: 8px;
    padding: 10px 12px;
    margin: 0;
  }
</style>
