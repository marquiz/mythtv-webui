<!-- The fixed top bar: day chips, Now, time picker, Upcoming and settings.
     It is outside the scrolling content, so it never scrolls away. -->
<script lang="ts">
  import { dayKey, formatDay } from '../lib/time'
  import type { Freshness } from '../lib/refresh'
  import type { View } from '../lib/url'

  let {
    selected,
    days,
    replay,
    freshness,
    conflictCount,
    view,
    onDay,
    onNow,
    onTime,
    onUpcoming,
    onSettings,
    onHome,
  }: {
    selected: Date
    days: Date[]
    replay: boolean
    freshness: Freshness
    conflictCount: number
    view: View
    onDay: (day: Date) => void
    onNow: () => void
    onTime: (hhmm: string) => void
    onUpcoming: () => void
    onSettings: () => void
    onHome: () => void
  } = $props()

  let chips: HTMLElement | undefined = $state()

  const selectedKey = $derived(dayKey(selected))

  function hhmm(h: number, m: number): string {
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
  }

  // A select instead of <input type="time">, whose 12/24-hour display
  // follows the browser's locale: every half hour, plus the selected time.
  const timeValue = $derived(hhmm(selected.getHours(), selected.getMinutes()))
  const timeOptions = $derived.by(() => {
    const out: string[] = []
    for (let h = 0; h < 24; h++) {
      out.push(hhmm(h, 0), hhmm(h, 30))
    }
    if (!out.includes(timeValue)) out.push(timeValue)
    return out.sort()
  })

  // Keep the selected day's chip in view.
  $effect(() => {
    const el = chips?.querySelector<HTMLElement>(`[data-day="${selectedKey}"]`)
    el?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  })
</script>

<header class="topbar">
  <div class="title-row">
    <button class="home" onclick={onHome}>TV Guide</button>
    {#if replay}
      <span class="badge" title="Showing saved data, moved to today">Replay</span>
    {/if}
    <span class={['freshness', { stale: freshness.stale }]}>{freshness.label}</span>
    <button class="upcoming" onclick={onUpcoming} aria-current={view === 'upcoming' ? 'page' : undefined}>
      Upcoming
      {#if conflictCount > 0}
        <span class="count" data-testid="conflict-count">{conflictCount}</span>
        <span class="sr-only">{conflictCount === 1 ? 'conflict' : 'conflicts'}</span>
      {/if}
    </button>
    <button class="settings" onclick={onSettings} aria-label="Settings">
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M4 7h16M4 12h16M4 17h16" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
    </button>
  </div>
  <div class="nav-row">
    <button class="now" onclick={onNow}>Now</button>
    <div class="chips" bind:this={chips}>
      {#each days as day (day.getTime())}
        <button
          class={['chip', { selected: dayKey(day) === selectedKey }]}
          data-day={dayKey(day)}
          aria-pressed={dayKey(day) === selectedKey}
          onclick={() => onDay(day)}
        >
          {formatDay(day)}
        </button>
      {/each}
    </div>
    <select class="time" aria-label="Time of day" value={timeValue} onchange={(e) => onTime(e.currentTarget.value)}>
      {#each timeOptions as t (t)}
        <option value={t}>{t.replace(':', '.')}</option>
      {/each}
    </select>
  </div>
</header>

<style>
  /* Phone: the title row above the navigation row. From 1024 px the title
     row's items and the navigation share one row. */
  .topbar {
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 4px 8px;
    background: var(--bg);
    border-bottom: 1px solid var(--line);
    z-index: 20;
  }
  .title-row,
  .nav-row {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }
  @media (min-width: 1024px) {
    .topbar {
      flex-direction: row;
      align-items: center;
      gap: 6px;
    }
    .title-row {
      display: contents;
    }
    .home {
      order: 1;
    }
    .badge {
      order: 2;
    }
    .freshness {
      order: 3;
      flex: 0 1 auto;
    }
    .nav-row {
      order: 4;
      flex: 1;
    }
    .upcoming {
      order: 5;
    }
    .settings {
      order: 6;
    }
  }
  .home {
    border: none;
    background: none;
    font-weight: 700;
    font-size: 1.1rem;
    padding: 0 4px;
    white-space: nowrap;
  }
  .badge {
    background: var(--conflict);
    color: var(--bg);
    border-radius: 4px;
    padding: 1px 6px;
    font-size: 0.8rem;
    font-weight: 700;
  }
  .freshness {
    flex: 1;
    color: var(--muted);
    font-size: 0.8rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    min-width: 0;
  }
  .freshness.stale {
    color: var(--stale-fg);
  }
  .upcoming {
    position: relative;
    flex: none;
  }
  .upcoming[aria-current] {
    border-color: var(--accent);
  }
  .count {
    display: inline-block;
    min-width: 20px;
    margin-left: 2px;
    border-radius: 10px;
    background: var(--conflict);
    color: var(--bg);
    font-size: 0.8rem;
    font-weight: 700;
    line-height: 20px;
  }
  .now {
    font-weight: 600;
  }
  .chips {
    flex: 1;
    display: flex;
    gap: 6px;
    overflow-x: auto;
    scrollbar-width: none;
    min-width: 0;
  }
  .chip {
    white-space: nowrap;
    flex: none;
  }
  .chip.selected {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-fg);
  }
  .time {
    font: inherit;
    color: inherit;
    min-height: var(--tap);
    min-width: var(--tap);
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--surface);
    padding: 0 4px;
    font-variant-numeric: tabular-nums;
  }
</style>
