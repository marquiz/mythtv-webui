<!-- Programme details: a bottom sheet below 600 px (swipe down or close), a
     modal sheet from 600 to 1023 px, and a side panel from 1024 px that
     leaves the grid usable. Fields known from the guide show at once; the
     rest are filled in from the details endpoint. -->
<script lang="ts" module>
  export type Placement = 'sheet' | 'modal' | 'side'
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import StatusIcon from './StatusIcon.svelte'
  import type { Channel, Details, Mode, Programme, RuleType } from '../lib/api.gen'
  import { ApiError } from '../lib/api'
  import { genreLabels } from '../lib/genre'
  import { formatDay, formatDuration, formatTime, minutesBetween } from '../lib/time'
  import type { ProgrammeRef } from '../lib/url'

  let {
    programme,
    known,
    channel,
    mode,
    placement,
    load,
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
    load: (channelId: number, start: string) => Promise<Details>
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

  // (Re)load when the programme changes.
  $effect(() => {
    details = null
    fetchDetails(programme)
  })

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
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onClose()} />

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
      {channel?.name ?? `Channel ${programme.channelId}`} · {formatDay(start)}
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
  .disabled {
    color: var(--muted);
    border: 1px dashed var(--line);
    border-radius: 8px;
    padding: 10px 12px;
    margin: 0;
  }
</style>
