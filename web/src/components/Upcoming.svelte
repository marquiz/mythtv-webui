<!-- Upcoming recordings: conflicts on top, then what is recording now, then
     the rest by local day. Shows hidden channels too. -->
<script lang="ts">
  import ProgrammeList from './ProgrammeList.svelte'
  import type { Channel, UpcomingReply } from '../lib/api.gen'
  import { i18n } from '../lib/i18n/index.svelte'
  import { formatDay } from '../lib/time'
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
</script>

<div class="upcoming" data-testid="upcoming">
  {#if !upcoming}
    <p>{failed ? i18n.t.upcoming.failed : i18n.t.common.loading}</p>
  {:else if empty}
    <p>{i18n.t.upcoming.empty}</p>
  {:else}
    {#if conflicts.length > 0}
      <section class="conflicts" data-testid="conflicts">
        <h2>{i18n.t.upcoming.conflicts}</h2>
        <ProgrammeList programmes={conflicts} {channels} {now} showDay {onOpen} />
      </section>
    {/if}
    {#if groups.recording.length > 0}
      <section>
        <h2>{i18n.t.upcoming.recording}</h2>
        <ProgrammeList programmes={groups.recording} {channels} {now} {onOpen} />
      </section>
    {/if}
    {#each groups.days as d (d.day.getTime())}
      <section>
        <h2>{formatDay(d.day)}</h2>
        <ProgrammeList programmes={d.programmes} {channels} {now} {onOpen} />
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
</style>
