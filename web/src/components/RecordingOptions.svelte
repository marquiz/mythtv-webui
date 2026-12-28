<!-- The options for recording a programme: the main ones above the record
     buttons, and the rest under "More options" below them. The server tells
     which options go where; the others are not shown at all. -->
<script lang="ts">
  import { onMount, type Snippet } from 'svelte'
  import type { Option, OptionLayout, OptionsReply, Repeats } from '../lib/api.gen'
  import { i18n } from '../lib/i18n/index.svelte'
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
    programme?: { channel: string; weekday: number; time: string; hasDescription: boolean }
    /** The options that differ from the defaults. */
    choice: OptionValues
    load: () => Promise<OptionsReply>
    /** Opens the form for a custom rule, where that is possible. */
    onCustomRule?: () => void
    /** The record buttons, given the values of all options. */
    buttons: Snippet<[OptionValues]>
  } = $props()

  const repeats: Repeats[] = [
    'none',
    'subtitle',
    'description',
    'subtitleAndDescription',
    'subtitleThenDescription',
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
      <span>{i18n.t.options.group}</span>
      <select value={values.group} disabled={!reply} onchange={(e) => set({ group: e.currentTarget.value })}>
        {#each reply?.groups ?? [] as group (group)}
          <option value={group}>{group}</option>
        {/each}
      </select>
    </label>
  {:else if option === 'thisChannel' && programme}
    {@render check(i18n.t.options.thisChannel(programme.channel), values.thisChannel, (on) => set({ thisChannel: on }))}
  {:else if option === 'thisTime' && programme}
    <!-- The weekday includes the time, so only one of them is on. -->
    {@render check(i18n.t.options.thisTime(programme.time), values.thisTime, (on) =>
      set(on ? { thisTime: true, thisWeekday: false } : { thisTime: false }),
    )}
  {:else if option === 'thisWeekday' && programme}
    {@render check(i18n.t.options.thisWeekday(programme.weekday, programme.time), values.thisWeekday, (on) =>
      set(on ? { thisWeekday: true, thisTime: false } : { thisWeekday: false }),
    )}
  {:else if option === 'thisEpisode'}
    {@render check(i18n.t.options.thisEpisode, values.thisEpisode, (on) => set({ thisEpisode: on }))}
  {:else if option === 'oneShowing'}
    {@render check(i18n.t.options.oneShowing, values.oneShowing, (on) => set({ oneShowing: on }))}
  {:else if option === 'repeats'}
    <label class="field">
      <span>{i18n.t.options.repeats}</span>
      <select
        value={values.repeats}
        disabled={!reply}
        onchange={(e) => set({ repeats: e.currentTarget.value as Repeats })}
      >
        {#each repeats as value (value)}
          <option {value}>{i18n.t.repeats[value]}</option>
        {/each}
      </select>
    </label>
  {:else if option === 'keepAtMost'}
    {@render number(i18n.t.options.keepAtMost, values.keepAtMost, [0, 1, 2, 3, 5, 10, 20, 50], (n) => (n === 0 ? i18n.t.options.keepAll : String(n)), (n) =>
      set({ keepAtMost: n }),
    )}
    <p class="note">{i18n.t.options.keepNote}</p>
  {:else if option === 'customRule'}
    <button type="button" class="custom" onclick={onCustomRule}>{i18n.t.options.customRule}</button>
  {:else if option === 'startEarly'}
    {@render number(i18n.t.options.startEarly, values.startEarly, [0, 1, 2, 5, 10, 15, 30, 60], (n) => `${n} min`, (n) =>
      set({ startEarly: n }),
    )}
  {:else if option === 'endLate'}
    {@render number(i18n.t.options.endLate, values.endLate, [0, 1, 2, 5, 10, 15, 30, 60], (n) => `${n} min`, (n) =>
      set({ endLate: n }),
    )}
  {:else if option === 'priority'}
    {@render number(i18n.t.options.priority, values.priority, [-10, -5, -2, -1, 0, 1, 2, 5, 10], (n) => (n > 0 ? `+${n}` : String(n)), (n) =>
      set({ priority: n }),
    )}
  {:else if option === 'autoExpire'}
    {@render check(i18n.t.options.autoExpire, values.autoExpire, (on) => set({ autoExpire: on }))}
  {/if}
{/snippet}

{#if failed}
  <p class="failed" role="alert">
    <span>{i18n.t.options.failed}</span>
    <button type="button" onclick={fetchOptions}>{i18n.t.common.retry}</button>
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
      {i18n.t.options.more}
      {#if changed > 0}<span class="changed">· {i18n.t.options.changed(changed)}</span>{/if}
    </summary>
    {#if moreSeries.length > 0}
      <h3>{i18n.t.options.series}</h3>
      {#each moreSeries as option (option)}
        {@render control(option)}
      {/each}
    {/if}
    {#if moreCommon.length > 0}
      <h3>{i18n.t.options.any}</h3>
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
