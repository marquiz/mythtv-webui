<!-- The options for recording a programme: the main ones above the record
     buttons, and the rest under "More options" below them. The server tells
     which options go where; the others are not shown at all. -->
<script lang="ts">
  import { onMount, type Snippet } from 'svelte'
  import type { Option, OptionLayout, OptionsReply, Repeats } from '../lib/api.gen'
  import {
    choose,
    commonOptions,
    countChanged,
    programmeOptions,
    seriesOptions,
    withCurrent,
    type OptionValues,
  } from '../lib/options'

  let {
    layout,
    programme,
    choice = $bindable(),
    load,
    onCustomRule,
    buttons,
  }: {
    layout: OptionLayout
    /** The programme to record, for the labels; not set for a custom rule. */
    programme?: { channel: string; weekday: string; time: string; hasDescription: boolean }
    /** The options that differ from the defaults. */
    choice: OptionValues
    load: () => Promise<OptionsReply>
    /** Opens the form for a custom rule, where that is possible. */
    onCustomRule?: () => void
    /** The record buttons, given the values of all options. */
    buttons: Snippet<[OptionValues]>
  } = $props()

  const repeatsLabels: [Repeats, string][] = [
    ['none', "Don't skip"],
    ['subtitle', 'Subtitle'],
    ['description', 'Description'],
    ['subtitleAndDescription', 'Subtitle and description'],
    ['subtitleThenDescription', 'Subtitle, or else description'],
  ]

  let reply = $state<OptionsReply | null>(null)
  let failed = $state(false)

  const defaults = $derived(reply?.defaults ?? {})
  const values = $derived<OptionValues>({ ...defaults, ...choice })

  function isOffered(option: Option): boolean {
    if (option === 'customRule') return onCustomRule !== undefined
    if (!programme) return !programmeOptions.includes(option)
    // MythTV recognises an episode by its description.
    return option !== 'thisEpisode' || programme.hasDescription
  }

  const ordered: Option[] = ['group', ...seriesOptions, ...commonOptions]
  const main = $derived(ordered.filter((o) => layout.main.includes(o) && isOffered(o)))
  const more = $derived(ordered.filter((o) => layout.more.includes(o) && isOffered(o)))
  const moreSeries = $derived(more.filter((o) => seriesOptions.includes(o)))
  const moreCommon = $derived(more.filter((o) => !seriesOptions.includes(o)))
  const changed = $derived(countChanged(choice, more))

  async function fetchOptions() {
    failed = false
    try {
      reply = await load()
    } catch {
      failed = true
    }
  }

  onMount(() => {
    choice = {}
    if (main.length > 0 || more.length > 0) fetchOptions()
  })

  function set(change: OptionValues) {
    choice = choose(choice, change, defaults)
  }
</script>

{#snippet check(text: string, checked: boolean | undefined, onChange: (on: boolean) => void)}
  <label class="check">
    <input type="checkbox" checked={checked ?? false} disabled={!reply} onchange={(e) => onChange(e.currentTarget.checked)} />
    <span>{text}</span>
  </label>
{/snippet}

{#snippet number(
  text: string,
  value: number | undefined,
  choices: number[],
  format: (n: number) => string,
  onChange: (n: number) => void,
)}
  <label class="field">
    <span>{text}</span>
    <select {value} disabled={!reply} onchange={(e) => onChange(Number(e.currentTarget.value))}>
      {#each withCurrent(choices, value) as n (n)}
        <option value={n}>{format(n)}</option>
      {/each}
    </select>
  </label>
{/snippet}

{#snippet control(option: Option)}
  {#if option === 'group'}
    <label class="field">
      <span>Group</span>
      <select value={values.group} disabled={!reply} onchange={(e) => set({ group: e.currentTarget.value })}>
        {#each reply?.groups ?? [] as group (group)}
          <option value={group}>{group}</option>
        {/each}
      </select>
    </label>
  {:else if option === 'thisChannel'}
    {@render check(`Only on ${programme?.channel}`, values.thisChannel, (on) => set({ thisChannel: on }))}
  {:else if option === 'thisTime'}
    <!-- The weekday includes the time, so only one of them is on. -->
    {@render check(`Only at ${programme?.time}, any day`, values.thisTime, (on) =>
      set(on ? { thisTime: true, thisWeekday: false } : { thisTime: false }),
    )}
  {:else if option === 'thisWeekday'}
    {@render check(`Only on ${programme?.weekday}s at ${programme?.time}`, values.thisWeekday, (on) =>
      set(on ? { thisWeekday: true, thisTime: false } : { thisWeekday: false }),
    )}
  {:else if option === 'thisEpisode'}
    {@render check('Only this episode', values.thisEpisode, (on) => set({ thisEpisode: on }))}
  {:else if option === 'oneShowing'}
    {@render check('Record just one showing', values.oneShowing, (on) => set({ oneShowing: on }))}
  {:else if option === 'repeats'}
    <label class="field">
      <span>Skip repeats by</span>
      <select
        value={values.repeats}
        disabled={!reply}
        onchange={(e) => set({ repeats: e.currentTarget.value as Repeats })}
      >
        {#each repeatsLabels as [value, text] (value)}
          <option {value}>{text}</option>
        {/each}
      </select>
    </label>
  {:else if option === 'keepAtMost'}
    {@render number('Keep at most', values.keepAtMost, [0, 1, 2, 3, 5, 10, 20, 50], (n) => (n === 0 ? 'All' : String(n)), (n) =>
      set({ keepAtMost: n }),
    )}
    <p class="note">With a limit, the oldest recording is deleted to make room for a new one.</p>
  {:else if option === 'customRule'}
    <button type="button" class="custom" onclick={onCustomRule}>Custom rule…</button>
  {:else if option === 'startEarly'}
    {@render number('Start early', values.startEarly, [0, 1, 2, 5, 10, 15, 30, 60], (n) => `${n} min`, (n) =>
      set({ startEarly: n }),
    )}
  {:else if option === 'endLate'}
    {@render number('End late', values.endLate, [0, 1, 2, 5, 10, 15, 30, 60], (n) => `${n} min`, (n) =>
      set({ endLate: n }),
    )}
  {:else if option === 'priority'}
    {@render number('Priority', values.priority, [-10, -5, -2, -1, 0, 1, 2, 5, 10], (n) => (n > 0 ? `+${n}` : String(n)), (n) =>
      set({ priority: n }),
    )}
  {:else if option === 'autoExpire'}
    {@render check('Delete when the disk is full', values.autoExpire, (on) => set({ autoExpire: on }))}
  {/if}
{/snippet}

{#if failed}
  <p class="failed" role="alert">
    <span>The options could not be loaded. Recording uses the defaults.</span>
    <button type="button" onclick={fetchOptions}>Retry</button>
  </p>
{:else}
  {#each main as option (option)}
    {@render control(option)}
  {/each}
{/if}

{@render buttons(values)}

{#if !failed && more.length > 0}
  <details class="more" data-testid="more-options">
    <summary>
      More options
      {#if changed > 0}<span class="changed">· {changed} changed</span>{/if}
    </summary>
    {#if moreSeries.length > 0}
      <h3>Series</h3>
      {#each moreSeries as option (option)}
        {@render control(option)}
      {/each}
    {/if}
    {#if moreCommon.length > 0}
      <h3>Any recording</h3>
      {#each moreCommon as option (option)}
        {@render control(option)}
      {/each}
    {/if}
  </details>
{/if}

<style>
  .field,
  .check {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: var(--tap);
  }
  .more .field {
    margin-top: 6px;
  }
  .field span {
    flex: 1;
  }
  select {
    flex: 0 1 60%;
    min-width: 0;
    min-height: var(--tap);
    padding: 0 8px;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--surface);
    color: inherit;
    font: inherit;
  }
  .check input {
    flex: none;
    width: 20px;
    height: 20px;
    margin: 0 2px;
  }
  .more {
    border: 1px solid var(--line);
    border-radius: 8px;
    padding: 0 12px;
  }
  .more[open] {
    padding-bottom: 8px;
  }
  summary {
    min-height: var(--tap);
    line-height: var(--tap);
    cursor: pointer;
  }
  .changed {
    color: var(--accent);
    font-weight: 600;
  }
  .more .custom {
    width: 100%;
    margin-top: 6px;
  }
  h3 {
    margin: 8px 0 0;
    color: var(--muted);
    font-size: 0.85rem;
    font-weight: 600;
  }
  .note {
    margin: 0 0 4px;
    color: var(--muted);
    font-size: 0.85rem;
  }
  .failed {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    color: var(--error);
  }
  .failed span {
    flex: 1;
  }
</style>
