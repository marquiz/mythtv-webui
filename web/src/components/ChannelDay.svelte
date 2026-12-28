<!-- One channel's programmes for the selected local day, scrolled to the one
     airing at the selected time. The day chips in the top bar switch days. -->
<script lang="ts">
  import { tick } from 'svelte'
  import StatusIcon from './StatusIcon.svelte'
  import type { Channel } from '../lib/api.gen'
  import type { GuideData, Prog } from '../lib/guide-data'
  import { i18n } from '../lib/i18n/index.svelte'
  import { addDays, dayStart, formatDay, formatTime } from '../lib/time'
  import type { ProgrammeRef } from '../lib/url'

  let {
    channel,
    data,
    version,
    time,
    now,
    onOpen,
    onBack,
  }: {
    channel: Channel | undefined
    data: GuideData
    version: number
    time: number
    now: number
    onOpen: (p: ProgrammeRef) => void
    onBack: () => void
  } = $props()

  let scroller: HTMLElement | undefined = $state()

  const day = $derived(dayStart(new Date(time)))
  const progs = $derived.by((): Prog[] => {
    version
    if (!channel) return []
    return data.inRange(channel.id, day.getTime(), addDays(day, 1).getTime())
  })
  const airing = $derived(progs.find((p) => p.startMs <= time && p.endMs > time) ?? progs.find((p) => p.startMs > time))

  // Scroll the programme airing at the selected time to the top.
  $effect(() => {
    const target = airing?.start
    tick().then(() => {
      const el = target ? scroller?.querySelector<HTMLElement>(`[data-start="${target}"]`) : null
      if (scroller && el) scroller.scrollTop = el.offsetTop
    })
  })
</script>

<div class="channel-day" data-testid="channel-day">
  <div class="head">
    <button onclick={onBack} aria-label={i18n.t.common.back}>
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M15 5l-7 7 7 7" stroke="currentColor" stroke-width="2" fill="none" stroke-linecap="round" />
      </svg>
    </button>
    <h2>
      {#if channel}<span class="num">{channel.number}</span> {channel.name}{:else}{i18n.t.guide.unknownChannel}{/if}
      <span class="day">{formatDay(day)}</span>
    </h2>
  </div>
  <ol class="list" bind:this={scroller}>
    {#each progs as p (p.start)}
      <li>
        <button
          class={[
            'prog',
            'programme',
            { selected: p === airing, airing: p.startMs <= now && p.endMs > now, past: p.endMs <= now },
          ]}
          data-genre={p.genre}
          data-start={p.start}
          onclick={() => onOpen({ channelId: p.channelId, start: p.start })}
        >
          <span class="text">
            <span class="time">{formatTime(new Date(p.startMs))}–{formatTime(new Date(p.endMs))}</span>
            <span class="title">{p.title}</span>
          </span>
          <StatusIcon status={p.status} />
        </button>
      </li>
    {:else}
      <li class="empty">{i18n.t.guide.noProgrammes}</li>
    {/each}
  </ol>
</div>

<style>
  .channel-day {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: 720px;
    margin: 0 auto;
  }
  .head {
    flex: none;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 8px;
    border-bottom: 1px solid var(--line);
  }
  .head button {
    border: none;
    background: none;
    padding: 0;
  }
  h2 {
    margin: 0;
    font-size: 1.1rem;
  }
  .num {
    font-weight: 700;
  }
  .day {
    color: var(--muted);
    font-weight: 400;
    margin-left: 6px;
  }
  .list {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    list-style: none;
    margin: 0;
    padding: 0;
    position: relative;
  }
  .prog {
    width: 100%;
    min-height: 60px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 12px 4px 14px;
    text-align: left;
  }
  .prog.selected .title {
    font-weight: 700;
  }
  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }
  .time {
    font-size: 0.8rem;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }
  .empty {
    padding: 24px 16px;
    color: var(--muted);
  }
</style>
