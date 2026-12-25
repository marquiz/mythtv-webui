<!-- Phone guide: one row per channel with the programme airing at the
     selected time and the next one. Rows have a fixed height, and only the
     rows within one screen of the viewport are rendered. -->
<script lang="ts">
  import { onMount } from 'svelte'
  import StatusIcon from './StatusIcon.svelte'
  import type { Channel } from '../lib/api.gen'
  import type { GuideData, Prog } from '../lib/guide-data'
  import { formatTime } from '../lib/time'
  import type { ProgrammeRef } from '../lib/url'

  const ROW = 88

  let {
    channels,
    data,
    version,
    time,
    focus,
    onFocus,
    onOpen,
    onChannel,
  }: {
    channels: Channel[]
    data: GuideData
    version: number
    time: number
    focus: number | null
    onFocus: (ch: number) => void
    onOpen: (p: ProgrammeRef) => void
    onChannel: (ch: number) => void
  } = $props()

  let scroller: HTMLElement | undefined = $state()
  let scrollTop = $state(0)
  let viewHeight = $state(800)

  // Rows within one screen above and below the viewport.
  const range = $derived.by(() => {
    const first = Math.max(0, Math.floor((scrollTop - viewHeight) / ROW))
    const last = Math.min(channels.length, Math.ceil((scrollTop + 2 * viewHeight) / ROW))
    return [first, last]
  })

  interface Row {
    index: number
    channel: Channel
    current?: Prog
    next?: Prog
  }

  const rows = $derived.by((): Row[] => {
    version
    const out: Row[] = []
    for (let i = range[0]; i < range[1]; i++) {
      const ch = channels[i]
      out.push({ index: i, channel: ch, current: data.at(ch.id, time), next: data.nextAfter(ch.id, time) })
    }
    return out
  })

  onMount(() => {
    // Restore the channel in focus, e.g. after rotating from the grid.
    const i = focus === null ? -1 : channels.findIndex((c) => c.id === focus)
    if (scroller && i > 0) {
      scroller.scrollTop = i * ROW
      scrollTop = scroller.scrollTop
    }
  })

  let focusTimer: ReturnType<typeof setTimeout> | undefined
  function onScroll() {
    if (!scroller) return
    scrollTop = scroller.scrollTop
    clearTimeout(focusTimer)
    focusTimer = setTimeout(() => {
      const ch = channels[Math.round(scrollTop / ROW)]
      if (ch && ch.id !== focus) onFocus(ch.id)
    }, 250)
  }

  function open(p: Prog) {
    onOpen({ channelId: p.channelId, start: p.start })
  }
</script>

<div class="list" bind:this={scroller} bind:clientHeight={viewHeight} onscroll={onScroll} data-testid="phone-list">
  <div class="spacer" style:height="{channels.length * ROW}px">
    {#each rows as row (row.channel.id)}
      <div class="row" style:transform="translateY({row.index * ROW}px)" data-channel={row.channel.id}>
        <button class="channel" onclick={() => onChannel(row.channel.id)}>
          <span class="num">{row.channel.number}</span>
          <span class="name">{row.channel.name}</span>
        </button>
        <div class="progs">
          {#if row.current}
            <button class="prog current" onclick={() => open(row.current!)} data-testid="current">
              <span class="time">▶ {formatTime(new Date(row.current.startMs))}–{formatTime(new Date(row.current.endMs))}</span>
              <span class="title">{row.current.title}</span>
              <StatusIcon status={row.current.status} />
            </button>
          {:else}
            <div class="prog empty">No programme</div>
          {/if}
          {#if row.next}
            <button class="prog next" onclick={() => open(row.next!)} data-testid="next">
              <span class="time">{formatTime(new Date(row.next.startMs))}</span>
              <span class="title">{row.next.title}</span>
              <StatusIcon status={row.next.status} />
            </button>
          {:else}
            <div class="prog empty"></div>
          {/if}
        </div>
      </div>
    {/each}
  </div>
</div>

<style>
  .list {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    overflow-x: hidden;
    -webkit-overflow-scrolling: touch;
  }
  .spacer {
    position: relative;
    contain: strict;
    width: 100%;
  }
  .row {
    position: absolute;
    left: 0;
    right: 0;
    top: 0;
    height: 88px;
    display: flex;
    border-bottom: 1px solid var(--line);
  }
  .channel {
    flex: none;
    width: 76px;
    height: 100%;
    border: none;
    border-right: 1px solid var(--line);
    border-radius: 0;
    background: var(--surface);
    padding: 4px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
    text-align: center;
  }
  .num {
    font-weight: 700;
    font-size: 1.05rem;
  }
  .name {
    font-size: 0.75rem;
    color: var(--muted);
    line-height: 1.1;
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    word-break: break-word;
  }
  .progs {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }
  .prog {
    height: 44px;
    flex: none;
    border: none;
    border-radius: 0;
    background: none;
    padding: 0 10px;
    display: flex;
    align-items: center;
    gap: 8px;
    text-align: left;
    min-width: 0;
    width: 100%;
  }
  .prog.current {
    font-weight: 600;
  }
  .prog.next {
    color: var(--muted);
  }
  .prog.empty {
    color: var(--muted);
    font-style: italic;
    font-size: 0.9rem;
  }
  .time {
    flex: none;
    font-variant-numeric: tabular-nums;
  }
  .title {
    flex: 1;
    min-width: 0;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
