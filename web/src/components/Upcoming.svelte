<!-- Upcoming recordings: conflicts on top, then what is recording now, then
     the rest by local day. Shows hidden channels too. -->
<script lang="ts">
  import StatusIcon from './StatusIcon.svelte'
  import type { Channel, Programme, UpcomingReply } from '../lib/api.gen'
  import { formatDay, formatTime } from '../lib/time'
  import { groupUpcoming, notEnded } from '../lib/upcoming'
  import type { ProgrammeRef } from '../lib/url'

  let {
    upcoming,
    failed,
    channels,
    now,
    onOpen,
  }: {
    upcoming: UpcomingReply | null
    /** The last request failed; the banner above offers a retry. */
    failed: boolean
    channels: Channel[]
    now: number
    onOpen: (p: ProgrammeRef) => void
  } = $props()

  const conflicts = $derived(notEnded(upcoming?.conflicts ?? [], now))
  const groups = $derived(groupUpcoming(upcoming?.recordings ?? [], now))
  const empty = $derived(conflicts.length === 0 && groups.recording.length === 0 && groups.days.length === 0)

  function channelName(id: number): string {
    return channels.find((c) => c.id === id)?.name ?? `Channel ${id}`
  }
</script>

{#snippet list(programmes: Programme[], showDay: boolean)}
  <ul>
    {#each programmes as p (`${p.channelId}@${p.start}`)}
      <li>
        <button
          class={['item', 'programme', { airing: p.status === 'recording' }]}
          data-genre={p.genre}
          onclick={() => onOpen({ channelId: p.channelId, start: p.start })}
        >
          <span class="text">
            <span class="time">
              {#if showDay}{formatDay(new Date(p.start))}{/if}
              {formatTime(new Date(p.start))}–{formatTime(new Date(p.end))} · {channelName(p.channelId)}
            </span>
            <span class="title">{p.title}</span>
          </span>
          <StatusIcon status={p.status} />
        </button>
      </li>
    {/each}
  </ul>
{/snippet}

<div class="upcoming" data-testid="upcoming">
  {#if !upcoming}
    <p>{failed ? 'Could not load the upcoming recordings.' : 'Loading…'}</p>
  {:else if empty}
    <p>Nothing is scheduled to record.</p>
  {:else}
    {#if conflicts.length > 0}
      <section class="conflicts" data-testid="conflicts">
        <h2>Conflicts</h2>
        {@render list(conflicts, true)}
      </section>
    {/if}
    {#if groups.recording.length > 0}
      <section>
        <h2>Recording now</h2>
        {@render list(groups.recording, false)}
      </section>
    {/if}
    {#each groups.days as d (d.day.getTime())}
      <section>
        <h2>{formatDay(d.day)}</h2>
        {@render list(d.programmes, false)}
      </section>
    {/each}
  {/if}
</div>

<style>
  .upcoming {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    width: 100%;
    max-width: 720px;
    margin: 0 auto;
    padding: 0 8px 24px;
  }
  h2 {
    margin: 16px 4px 4px;
    font-size: 1rem;
  }
  .conflicts h2 {
    color: var(--conflict);
  }
  p {
    padding: 24px 8px;
    margin: 0;
  }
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
