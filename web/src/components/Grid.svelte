<!-- Channels x time grid from 600 px up. The canvas is sized to the whole
     data range at 4 px per minute; only the cells near the viewport (one hour
     to each side, one row above and below) are rendered. A cell's
     text is sticky, so it stays in view for programmes that started before
     the visible part. The time header and the channel column are sticky. Short
     programmes get a 44 px hit area, and a chooser when neighbours overlap. -->
<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import StatusIcon from './StatusIcon.svelte'
  import type { Channel } from '../lib/api.gen'
  import type { GuideData, Prog } from '../lib/guide-data'
  import {
    CHANNEL_WIDTH,
    HEADER_HEIGHT,
    MIN_HIT,
    PX_PER_MIN,
    ROW_HEIGHT,
    scrollLeftFor,
    tapCandidates,
    timeForScroll,
    xOf,
  } from '../lib/grid'
  import { i18n } from '../lib/i18n/index.svelte'
  import { formatDay, formatTime } from '../lib/time'
  import type { ProgrammeRef } from '../lib/url'

  let {
    channels,
    data,
    version,
    time,
    now,
    origin,
    end,
    dataEnd,
    focus,
    onTime,
    onFocus,
    onOpen,
    onChannel,
  }: {
    channels: Channel[]
    data: GuideData
    version: number
    time: number
    now: number
    origin: number
    end: number
    /** End of the guide data; the rest is shaded. */
    dataEnd: number
    focus: number | null
    onTime: (t: number) => void
    onFocus: (ch: number) => void
    onOpen: (p: ProgrammeRef) => void
    onChannel: (ch: number) => void
  } = $props()

  const HOUR = 3_600_000
  /** Cells at least this wide show the end time too. */
  const RANGE_WIDTH = 110
  const OVERSCAN = HOUR

  let scroller: HTMLElement | undefined = $state()
  let scrollLeft = $state(0)
  let scrollTop = $state(0)
  let viewWidth = $state(1024)
  let viewHeight = $state(600)

  const width = $derived(Math.max(0, xOf(end, origin)))
  const height = $derived(channels.length * ROW_HEIGHT)

  // The visible time range with overscan, snapped to half hours so the
  // cells change only every 120 px of scrolling, not on every frame.
  const STEP = HOUR / 2
  const tFrom = $derived(
    Math.floor((origin + (scrollLeft / PX_PER_MIN) * 60_000 - OVERSCAN) / STEP) * STEP,
  )
  const tTo = $derived(
    Math.ceil((origin + ((scrollLeft + viewWidth - CHANNEL_WIDTH) / PX_PER_MIN) * 60_000 + OVERSCAN) / STEP) * STEP,
  )
  const firstRow = $derived(Math.max(0, Math.floor(scrollTop / ROW_HEIGHT) - 1))
  const lastRow = $derived(Math.min(channels.length, Math.ceil((scrollTop + viewHeight) / ROW_HEIGHT) + 1))

  interface Cell {
    p: Prog
    row: number
    x: number
    w: number
  }

  // Cells are reused while the data, origin and row stay the same, so the
  // keyed each skips the ones that did not change.
  let cellCache = new Map<string, Cell>()
  let cacheKey = ''

  const cells = $derived.by((): Cell[] => {
    const key = `${version}/${origin}`
    if (key !== cacheKey) {
      cellCache = new Map()
      cacheKey = key
    }
    const next = new Map<string, Cell>()
    const out: Cell[] = []
    for (let row = firstRow; row < lastRow; row++) {
      for (const p of data.inRange(channels[row].id, tFrom, tTo)) {
        const id = `${p.channelId}@${p.start}`
        let c = cellCache.get(id)
        if (!c || c.p !== p || c.row !== row) {
          const x = xOf(p.startMs, origin)
          c = { p, row, x, w: xOf(p.endMs, origin) - x }
        }
        next.set(id, c)
        out.push(c)
      }
    }
    cellCache = next
    return out
  })

  interface Mark {
    x: number
    label: string
    day: string
  }

  const marks = $derived.by((): Mark[] => {
    const out: Mark[] = []
    for (let t = Math.ceil(tFrom / HOUR) * HOUR; t < tTo; t += HOUR) {
      const d = new Date(t)
      out.push({ x: xOf(t, origin), label: formatTime(d), day: d.getHours() === 0 ? formatDay(d) : '' })
    }
    return out
  })

  const nowX = $derived(xOf(now, origin))
  const dataEndX = $derived(dataEnd > 0 ? Math.min(xOf(dataEnd, origin), width) : width)

  /** The time last reported from scrolling, so it is not scrolled to again. */
  let reported = 0
  let frame = 0
  let settle: ReturnType<typeof setTimeout> | undefined

  onMount(() => {
    if (!scroller) return
    scroller.scrollLeft = scrollLeftFor(time, origin)
    const row = focus === null ? -1 : channels.findIndex((c) => c.id === focus)
    if (row > 0) scroller.scrollTop = row * ROW_HEIGHT
    scrollLeft = scroller.scrollLeft
    scrollTop = scroller.scrollTop
  })

  // Scroll to a time selected elsewhere (day chips, Now, time picker).
  $effect(() => {
    const t = time
    untrack(() => {
      if (!scroller || Math.abs(t - reported) < 60_000) return
      if (Math.abs(timeForScroll(scroller.scrollLeft, origin) - t) < 60_000) return
      scroller.scrollLeft = scrollLeftFor(t, origin)
    })
  })

  function onScroll() {
    if (!frame) {
      frame = requestAnimationFrame(() => {
        frame = 0
        if (!scroller) return
        scrollLeft = scroller.scrollLeft
        scrollTop = scroller.scrollTop
      })
    }
    // Report the time and channel in view once scrolling settles.
    clearTimeout(settle)
    settle = setTimeout(() => {
      if (!scroller) return
      const t = Math.round(timeForScroll(scroller.scrollLeft, origin) / 60_000) * 60_000
      if (Math.abs(t - time) >= 60_000) {
        reported = t
        onTime(t)
      }
      const ch = channels[Math.round(scroller.scrollTop / ROW_HEIGHT)]
      if (ch && ch.id !== focus) onFocus(ch.id)
    }, 250)
  }

  let chooser = $state<{ x: number; y: number; progs: Prog[] } | null>(null)

  function open(p: Prog) {
    chooser = null
    onOpen({ channelId: p.channelId, start: p.start })
  }

  function clickCell(e: MouseEvent, cell: Cell) {
    if (cell.w >= MIN_HIT || e.detail === 0) {
      // A normal cell, or a keyboard press.
      open(cell.p)
      return
    }
    const cellsEl = (e.currentTarget as HTMLElement).parentElement!
    const x = e.clientX - cellsEl.getBoundingClientRect().left
    const row = cells.filter((c) => c.row === cell.row).map((c) => c.p)
    const spans = row.map((p) => ({ p, start: p.startMs, end: p.endMs }))
    const candidates = tapCandidates(spans, x, origin).map((s) => s.p)
    if (candidates.length <= 1) {
      open(candidates[0] ?? cell.p)
      return
    }
    const box = scroller!.getBoundingClientRect()
    chooser = { x: e.clientX - box.left, y: e.clientY - box.top, progs: candidates }
  }
</script>

<svelte:window
  onkeydown={(e) => e.key === 'Escape' && (chooser = null)}
  onpointerdown={(e) => {
    if (chooser && !(e.target as Element).closest('.chooser')) chooser = null
  }}
/>

<div class="wrap">
  <div
    class="grid"
    bind:this={scroller}
    bind:clientWidth={viewWidth}
    bind:clientHeight={viewHeight}
    onscroll={onScroll}
    data-testid="grid"
  >
    <div class="canvas" style:width="{CHANNEL_WIDTH + width}px" style:--row="{ROW_HEIGHT}px">
      <div class="head-row" style:height="{HEADER_HEIGHT}px">
        <div class="corner" style:width="{CHANNEL_WIDTH}px"></div>
        <div class="header" style:width="{width}px">
          {#each marks as m (m.x)}
            <span class="mark" style:transform="translateX({m.x}px)">
              {#if m.day}<strong>{m.day}</strong>{/if}
              {m.label}
            </span>
          {/each}
          {#if nowX >= 0 && nowX <= width}
            <span class="now-head" style:transform="translateX({nowX}px)"></span>
          {/if}
        </div>
      </div>
      <div class="body" style:height="{height}px">
      <div class="channels" style:width="{CHANNEL_WIDTH}px">
        {#each channels.slice(firstRow, lastRow) as ch, i (ch.id)}
          <button
            class="channel"
            style:transform="translateY({(firstRow + i) * ROW_HEIGHT}px)"
            onclick={() => onChannel(ch.id)}
            data-channel-label={ch.id}
          >
            <span class="num">{ch.number}</span>
            <span class="name">{ch.name}</span>
          </button>
        {/each}
      </div>
      <div class="cells" data-testid="cells" style:width="{width}px">
        {#each cells as c (c.p.channelId + '@' + c.p.start)}
          <button
            class={[
              'cell',
              'programme',
              { short: c.w < MIN_HIT, past: c.p.endMs <= now, airing: c.p.startMs <= now && c.p.endMs > now },
            ]}
            data-genre={c.p.genre}
            style:left="{c.x}px"
            style:top="{c.row * ROW_HEIGHT}px"
            style:width="{Math.max(c.w, 2)}px"
            style:--hit-shift="{(c.w - MIN_HIT) / 2}px"
            onclick={(e) => clickCell(e, c)}
            data-programme="{c.p.channelId}@{c.p.start}"
            title="{formatTime(new Date(c.p.startMs))} {c.p.title}"
          >
            {#if c.w >= MIN_HIT}
              <span class="text" style:left="{CHANNEL_WIDTH + 10}px">
                <span class="time">
                  {formatTime(new Date(c.p.startMs))}{#if c.w >= RANGE_WIDTH}–{formatTime(new Date(c.p.endMs))}{/if}
                </span>
                <span class="title">{c.p.title}</span>
              </span>
            {:else}
              <span class="sr-only">{formatTime(new Date(c.p.startMs))} {c.p.title}</span>
            {/if}
            <StatusIcon status={c.p.status} />
          </button>
        {/each}
        {#if dataEndX < width}
          <div class="no-data" style:left="{dataEndX}px" style:width="{width - dataEndX}px">
            <span>{i18n.t.app.noDataAfter(`${formatDay(new Date(dataEnd))} ${formatTime(new Date(dataEnd))}`)}</span>
          </div>
        {/if}
        {#if nowX >= 0 && nowX <= width}
          <span class="now-line" style:transform="translateX({nowX}px)" data-testid="now-line"></span>
        {/if}
      </div>
      </div>
    </div>
  </div>

  {#if chooser}
    <div class="chooser" style:left="{chooser.x}px" style:top="{chooser.y}px" role="dialog" aria-label={i18n.t.guide.choose}>
      {#each chooser.progs as p (p.start)}
        <button onclick={() => open(p)}>
          <span class="time">{formatTime(new Date(p.startMs))}</span>
          {p.title}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .wrap {
    flex: 1;
    min-height: 0;
    min-width: 0;
    position: relative;
    display: flex;
  }
  .grid {
    flex: 1;
    min-width: 0;
    overflow: auto;
    overscroll-behavior: contain;
  }
  /* Sticky parts are in normal flow: a sticky grid item could not leave
     its grid area. */
  .canvas {
    position: relative;
  }
  .head-row {
    position: sticky;
    top: 0;
    z-index: 3;
    display: flex;
    background: var(--bg);
    border-bottom: 1px solid var(--line);
  }
  .corner {
    flex: none;
    position: sticky;
    left: 0;
    z-index: 1;
    background: var(--bg);
    border-right: 1px solid var(--line);
  }
  .header {
    flex: none;
    position: relative;
    overflow: hidden;
  }
  .body {
    display: flex;
  }
  .mark {
    position: absolute;
    top: 0;
    left: 0;
    height: 100%;
    padding: 6px 0 0 4px;
    border-left: 1px solid var(--line);
    font-size: 0.85rem;
    color: var(--muted);
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .mark strong {
    color: var(--fg);
    margin-right: 4px;
  }
  .now-head {
    position: absolute;
    left: -5px;
    bottom: 0;
    border: 5px solid transparent;
    border-top-color: var(--now);
  }
  .channels {
    flex: none;
    position: sticky;
    left: 0;
    z-index: 2;
    background: var(--channel-bg);
    color: var(--channel-fg);
    border-right: 1px solid var(--line);
  }
  .channel {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: var(--row);
    border: none;
    border-bottom: 1px solid var(--channel-line);
    border-radius: 0;
    background: none;
    padding: 0 6px;
    display: flex;
    align-items: center;
    gap: 6px;
    text-align: left;
  }
  .num {
    font-weight: 700;
    flex: none;
    min-width: 1.6em;
  }
  .name {
    font-size: 0.8rem;
    font-weight: 700;
    line-height: 1.1;
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
  }
  .cells {
    flex: none;
    position: relative;
    contain: strict;
  }
  .cell {
    position: absolute;
    height: var(--row);
    min-width: 0;
    min-height: 0;
    padding: 0 6px 0 10px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 4px;
    text-align: left;
    overflow: clip;
    contain: layout paint;
  }
  /* A short cell's hit area: 44 px wide around its centre, above its neighbours. */
  .cell.short {
    z-index: 1;
    padding: 0;
    justify-content: center;
    overflow: visible;
    contain: layout;
  }
  .cell.short::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: var(--hit-shift);
    width: 44px;
  }
  .text {
    position: sticky;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .title {
    font-weight: 500;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .time {
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    font-size: 0.78rem;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }
  .no-data {
    position: absolute;
    top: 0;
    bottom: 0;
    background: repeating-linear-gradient(135deg, var(--surface), var(--surface) 10px, var(--bg) 10px, var(--bg) 20px);
    border-left: 2px solid var(--muted);
  }
  .no-data span {
    position: sticky;
    left: 104px;
    display: inline-block;
    margin: 12px;
    padding: 6px 10px;
    background: var(--bg);
    border-radius: 6px;
    font-weight: 600;
  }
  .now-line {
    position: absolute;
    top: 0;
    left: -1px;
    width: 2px;
    height: 100%;
    background: var(--now);
    z-index: 2;
    pointer-events: none;
  }
  .chooser {
    position: absolute;
    z-index: 30;
    transform: translate(-50%, 8px);
    background: var(--bg);
    border: 1px solid var(--line);
    border-radius: 8px;
    box-shadow: var(--shadow);
    padding: 4px;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 200px;
  }
  .chooser button {
    border: none;
    background: none;
    text-align: left;
    display: flex;
    gap: 8px;
    align-items: center;
  }
</style>
