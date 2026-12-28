<!-- A list of programmes on any channels, as in Upcoming and the search. -->
<script lang="ts">
  import StatusIcon from './StatusIcon.svelte'
  import type { Channel, Programme } from '../lib/api.gen'
  import { i18n } from '../lib/i18n/index.svelte'
  import { formatDay, formatTime } from '../lib/time'
  import type { ProgrammeRef } from '../lib/url'

  let {
    programmes,
    channels,
    now,
    showDay = false,
    showRating = false,
    onOpen,
  }: {
    programmes: Programme[]
    channels: Channel[]
    now: number
    showDay?: boolean
    showRating?: boolean
    onOpen: (p: ProgrammeRef) => void
  } = $props()

  function channelName(id: number): string {
    return channels.find((c) => c.id === id)?.name ?? i18n.t.common.channel(id)
  }

  function isAiring(p: Programme): boolean {
    return p.status === 'recording' || Date.parse(p.start) <= now
  }
</script>

<ul>
  {#each programmes as p (`${p.channelId}@${p.start}`)}
    <li>
      <button
        class={['item', 'programme', { airing: isAiring(p) }]}
        data-genre={p.genre}
        onclick={() => onOpen({ channelId: p.channelId, start: p.start })}
      >
        <span class="text">
          <span class="time">
            {#if showDay}{formatDay(new Date(p.start))}{/if}
            {formatTime(new Date(p.start))}–{formatTime(new Date(p.end))} · {channelName(p.channelId)}
          </span>
          <span class="title">{p.title}{#if showRating && p.rating}{` (${p.rating})`}{/if}</span>
        </span>
        <StatusIcon status={p.status} />
      </button>
    </li>
  {/each}
</ul>

<style>
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .item {
    width: 100%;
    min-height: 60px;
    padding: 4px 12px 4px 14px;
    display: flex;
    align-items: center;
    gap: 10px;
    text-align: left;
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
  .title {
    font-weight: 500;
  }
</style>
