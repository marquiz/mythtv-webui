<!-- Search by title, genre and channel: a field, the filters, and the matching
     programmes by local day. -->
<script lang="ts">
  import { onMount } from 'svelte'
  import ProgrammeList from './ProgrammeList.svelte'
  import type { Channel } from '../lib/api.gen'
  import type { GuideData } from '../lib/guide-data'
  import { genreFilters, type GenreFilter } from '../lib/genre'
  import { i18n } from '../lib/i18n/index.svelte'
  import { MIN_QUERY, MIN_RULE_TEXT, searchGuide, type SearchFilter } from '../lib/search'
  import { formatDay } from '../lib/time'
  import { groupByDay } from '../lib/upcoming'
  import type { ProgrammeRef } from '../lib/url'

  let {
    filter,
    channels,
    data,
    version,
    loading,
    now,
    onFilter,
    onOpen,
    onCustomRule,
    onBack,
  }: {
    filter: SearchFilter
    /** The channels that are not hidden. */
    channels: Channel[]
    data: GuideData
    /** Changes with the guide data. */
    version: number
    /** Some days of the guide are not loaded yet. */
    loading: boolean
    now: number
    onFilter: (change: Partial<SearchFilter>) => void
    onOpen: (p: ProgrammeRef) => void
    /** Opens the form for recording what matches, on the given channel if any,
        where that is allowed. */
    onCustomRule?: (on: number[]) => void
    onBack: () => void
  } = $props()

  /** The most programmes shown. */
  const LIMIT = 200

  let field: HTMLInputElement | undefined = $state()
  let types: HTMLElement | undefined = $state()
  let choosingChannels = $state(false)

  /** The channels chosen, without those that are gone or hidden. */
  const on = $derived(channels.map((c) => c.id).filter((id) => filter.on.includes(id)))
  const filtered = $derived(filter.genres.length > 0 || on.length > 0)
  /** Nothing to search for yet. */
  const idle = $derived(!filtered && filter.q.trim().length < MIN_QUERY)
  /** A rule can have a text and one channel, but no genre. */
  const fitsRule = $derived(
    filter.q.trim().length >= MIN_RULE_TEXT && filter.genres.length === 0 && on.length <= 1,
  )
  const matches = $derived.by(() => {
    version
    return searchGuide(data, channels, { ...filter, on }, now)
  })
  const days = $derived(groupByDay(matches.slice(0, LIMIT)))

  const summary = $derived.by((): string => {
    if (idle) return i18n.t.search.idle(MIN_QUERY)
    if (matches.length > LIMIT) return i18n.t.search.tooMany(matches.length, LIMIT)
    if (matches.length > 0) return i18n.t.search.matches(matches.length)
    if (loading) return i18n.t.search.noneYet
    return filtered ? i18n.t.search.noneFiltered : i18n.t.search.none
  })

  onMount(() => {
    // Coming back to results, leave the on-screen keyboard closed.
    if (!filter.q && filter.genres.length === 0) field?.focus()
    types?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  })

  function toggle<T>(list: T[], item: T): T[] {
    return list.includes(item) ? list.filter((x) => x !== item) : [...list, item]
  }

  /** Enter closes the on-screen keyboard; the results are already there. */
  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') field?.blur()
  }
</script>

<div class="search" data-testid="search">
  <div class="field">
    <div class="head">
      <button onclick={onBack} aria-label={i18n.t.common.back}>
        <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
          <path d="M15 5l-7 7 7 7" stroke="currentColor" stroke-width="2" fill="none" stroke-linecap="round" />
        </svg>
      </button>
      <input
        type="search"
        aria-label={i18n.t.search.label}
        placeholder={i18n.t.search.label}
        autocomplete="off"
        enterkeyhint="search"
        value={filter.q}
        bind:this={field}
        oninput={(e) => onFilter({ q: e.currentTarget.value })}
        onkeydown={onKeydown}
      />
    </div>
    <div class="filters">
      <button
        class={['chip', { chosen: on.length > 0 }]}
        aria-expanded={choosingChannels}
        onclick={() => (choosingChannels = !choosingChannels)}
      >
        {i18n.t.search.channels}{#if on.length > 0}{` · ${on.length}`}{/if}
        <svg class={{ open: choosingChannels }} viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
          <path d="M5 9l7 7 7-7" stroke="currentColor" stroke-width="2.5" fill="none" stroke-linecap="round" />
        </svg>
      </button>
      <div class="types" role="group" aria-label={i18n.t.search.types} bind:this={types}>
        {#each genreFilters as genre (genre)}
          <button
            class="chip type"
            data-genre={genre}
            aria-pressed={filter.genres.includes(genre)}
            onclick={() => onFilter({ genres: toggle<GenreFilter>(filter.genres, genre) })}
          >
            {i18n.t.genres[genre]}
          </button>
        {/each}
      </div>
    </div>
    {#if choosingChannels}
      <div class="channels" role="group" aria-label={i18n.t.search.channels}>
        {#each channels as ch (ch.id)}
          <button class="chip" aria-pressed={on.includes(ch.id)} onclick={() => onFilter({ on: toggle(on, ch.id) })}>
            {ch.number} {ch.name}
          </button>
        {/each}
      </div>
    {/if}
    <div class="summary">
      <p role="status">
        {summary}
        {#if loading && !idle}{i18n.t.common.daysLoading}{/if}
      </p>
      {#if filtered}
        <button onclick={() => onFilter({ genres: [], on: [] })}>{i18n.t.search.clear}</button>
      {/if}
    </div>
    {#if onCustomRule && fitsRule}
      <button class="record" onclick={() => onCustomRule(on)}>{i18n.t.search.record}</button>
    {/if}
  </div>
  <div class="results">
    {#each days as d (d.day.getTime())}
      <section>
        <h2>{formatDay(d.day)}</h2>
        <ProgrammeList programmes={d.programmes} {channels} {now} showRating {onOpen} />
      </section>
    {/each}
  </div>
</div>

<style>
  .search {
    flex: 1;
    min-height: 0;
    width: 100%;
    max-width: 720px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
  }
  .field {
    flex: none;
    padding: 8px 8px 0;
  }
  .head {
    display: flex;
    align-items: center;
    gap: 4px;
  }
  .head button {
    flex: none;
    border: none;
    background: none;
    padding: 0;
  }
  input {
    flex: 1;
    min-width: 0;
    min-height: var(--tap);
    padding: 0 12px;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--surface);
    color: inherit;
    font: inherit;
  }
  p {
    margin: 6px 4px;
    color: var(--muted);
    font-size: 0.9rem;
  }
  .filters {
    display: flex;
    gap: 6px;
    margin-top: 8px;
  }
  .types {
    display: flex;
    gap: 6px;
    min-width: 0;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .channels {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    max-height: 40dvh;
    margin-top: 6px;
    overflow-y: auto;
  }
  .chip {
    flex: none;
    white-space: nowrap;
  }
  .type {
    padding-left: 14px;
    /* app.css sets --genre for each genre. */
    box-shadow: inset 4px 0 0 var(--genre, var(--genre-none));
  }
  .chip.chosen,
  .chip[aria-pressed='true'] {
    border-color: var(--accent);
    background: var(--accent);
    color: var(--accent-fg);
  }
  svg.open {
    rotate: 180deg;
  }
  .summary {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .summary button {
    flex: none;
    margin-top: 6px;
  }
  .record {
    width: 100%;
    margin-top: 6px;
  }
  .results {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 0 8px 24px;
  }
  h2 {
    margin: 12px 4px 4px;
    font-size: 1rem;
  }
</style>
