<!-- Search by title: a field, and the matching programmes by local day. -->
<script lang="ts">
  import { onMount } from 'svelte'
  import ProgrammeList from './ProgrammeList.svelte'
  import type { Channel } from '../lib/api.gen'
  import type { GuideData } from '../lib/guide-data'
  import { MIN_QUERY, MIN_RULE_TEXT, searchTitles } from '../lib/search'
  import { formatDay } from '../lib/time'
  import { groupByDay } from '../lib/upcoming'
  import type { ProgrammeRef } from '../lib/url'

  let {
    query,
    channels,
    data,
    version,
    loading,
    now,
    onQuery,
    onOpen,
    onCustomRule,
    onBack,
  }: {
    query: string
    channels: Channel[]
    data: GuideData
    /** Changes with the guide data. */
    version: number
    /** Some days of the guide are not loaded yet. */
    loading: boolean
    now: number
    onQuery: (q: string) => void
    onOpen: (p: ProgrammeRef) => void
    /** Opens the form for recording what matches, where that is allowed. */
    onCustomRule?: () => void
    onBack: () => void
  } = $props()

  /** The most programmes shown. */
  const LIMIT = 200

  let field: HTMLInputElement | undefined = $state()

  const tooShort = $derived(query.trim().length < MIN_QUERY)
  const matches = $derived.by(() => {
    version
    return searchTitles(data, channels, query, now)
  })
  const days = $derived(groupByDay(matches.slice(0, LIMIT)))

  const summary = $derived.by((): string => {
    if (tooShort) return `Type at least ${MIN_QUERY} letters of a title.`
    if (matches.length > LIMIT) return `${matches.length} matches, showing the first ${LIMIT}.`
    if (matches.length === 1) return '1 match.'
    if (matches.length > 1) return `${matches.length} matches.`
    return loading ? 'No matches yet.' : 'No upcoming programme matches.'
  })

  onMount(() => {
    // Coming back to results, leave the on-screen keyboard closed.
    if (!query) field?.focus()
  })

  /** Enter closes the on-screen keyboard; the results are already there. */
  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') field?.blur()
  }
</script>

<div class="search" data-testid="search">
  <div class="field">
    <div class="head">
      <button onclick={onBack} aria-label="Back to the guide">
        <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
          <path d="M15 5l-7 7 7 7" stroke="currentColor" stroke-width="2" fill="none" stroke-linecap="round" />
        </svg>
      </button>
      <input
        type="search"
        aria-label="Search by title"
        placeholder="Search by title"
        autocomplete="off"
        enterkeyhint="search"
        value={query}
        bind:this={field}
        oninput={(e) => onQuery(e.currentTarget.value)}
        onkeydown={onKeydown}
      />
    </div>
    <p role="status">
      {summary}
      {#if loading && !tooShort}Some days are still loading.{/if}
    </p>
    {#if onCustomRule && query.trim().length >= MIN_RULE_TEXT}
      <button class="record" onclick={onCustomRule}>Record everything matching…</button>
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
  .record {
    width: 100%;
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
