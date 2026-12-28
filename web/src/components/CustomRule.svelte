<!-- A form for recording everything that matches a part of the title, or an
     expression if the server allows those. -->
<script lang="ts">
  import ProgrammeList from './ProgrammeList.svelte'
  import RecordingOptions from './RecordingOptions.svelte'
  import type { ApiError } from '../lib/api'
  import type { Channel, MatchKind, Mode, OptionsReply, RuleMatch } from '../lib/api.gen'
  import type { GuideData } from '../lib/guide-data'
  import type { OptionValues } from '../lib/options'
  import { matchTitles, MIN_RULE_TEXT } from '../lib/search'
  import type { Change } from '../lib/store.svelte'
  import { formatDay } from '../lib/time'
  import { groupByDay } from '../lib/upcoming'
  import type { ProgrammeRef } from '../lib/url'

  let {
    kind,
    text,
    on,
    mode,
    channels,
    data,
    version,
    loading,
    now,
    changing,
    loadOptions,
    onEdit,
    onChange,
    onSaved,
    onOpen,
    onBack,
  }: {
    kind: MatchKind
    /** A part of the title. */
    text: string
    /** The channel, if limited to one. */
    on: number | undefined
    mode: Mode
    /** Every channel, as the rule also records from the hidden ones. */
    channels: Channel[]
    data: GuideData
    /** Changes with the guide data. */
    version: number
    /** Some days of the guide are not loaded yet. */
    loading: boolean
    now: number
    /** The change being made to the schedule, if any. */
    changing: Change | null
    loadOptions: () => Promise<OptionsReply>
    onEdit: (change: { match?: MatchKind; q?: string; on?: number[] }) => void
    /** Makes a change, and returns its error, if any. */
    onChange: (c: Change) => Promise<ApiError | null>
    onSaved: () => void
    onOpen: (p: ProgrammeRef) => void
    onBack: () => void
  } = $props()

  /** The most programmes shown. */
  const LIMIT = 50

  let name = $state('')
  let expression = $state('')
  let options = $state<OptionValues>({})
  let error = $state<ApiError | null>(null)

  /** The channel, or 0 for any: a link may have one that is gone. */
  const channelId = $derived(channels.some((c) => c.id === on) ? on : 0)
  const allowExpression = $derived(mode.actions.includes('expression'))
  const own = $derived(kind === 'expression' && allowExpression)
  /** The kind in use: a link may have one that is not allowed. */
  const usedKind = $derived<MatchKind>(own || kind !== 'expression' ? kind : 'startsWith')

  const complete = $derived(
    own ? name.trim() !== '' && expression.trim() !== '' : text.trim().length >= MIN_RULE_TEXT,
  )

  const matches = $derived.by(() => {
    version
    if (own) return []
    const wanted = channelId ? channels.filter((c) => c.id === channelId) : channels
    return matchTitles(data, wanted, usedKind, text, now)
  })
  const days = $derived(groupByDay(matches.slice(0, LIMIT)))

  const summary = $derived.by((): string => {
    if (own) return 'There is no preview for an expression. The number of matches is shown after saving.'
    if (!complete) return `Type at least ${MIN_RULE_TEXT} letters of the title.`
    let found = `Matches about ${matches.length} upcoming programmes`
    if (matches.length === 0) found = 'Matches no upcoming programme yet'
    if (matches.length === 1) found = 'Matches about 1 upcoming programme'
    if (matches.length > LIMIT) found += `, showing the first ${LIMIT}`
    return loading ? `${found}. Some days are still loading.` : `${found}.`
  })

  async function save(e: SubmitEvent) {
    e.preventDefault()
    if (!complete || changing) return
    const match: RuleMatch = own
      ? { kind: 'expression', name, text: expression }
      : { kind: usedKind, text, channelId: channelId || undefined }
    error = null
    error = await onChange({ kind: 'customRule', match, options })
    if (!error) onSaved()
  }
</script>

<div class="rule" data-testid="custom-rule">
  <div class="head">
    <button onclick={onBack} aria-label="Back to the guide">
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M15 5l-7 7 7 7" stroke="currentColor" stroke-width="2" fill="none" stroke-linecap="round" />
      </svg>
    </button>
    <h2>Custom rule</h2>
  </div>
  <div class="body">
    <form onsubmit={save}>
      <label>
        <span>Record what</span>
        <select value={usedKind} onchange={(e) => onEdit({ match: e.currentTarget.value as MatchKind })}>
          <option value="startsWith">Title starts with</option>
          <option value="contains">Title contains</option>
          {#if allowExpression}<option value="expression">An expression</option>{/if}
        </select>
      </label>
      {#if own}
        <label>
          <span>Name</span>
          <input type="text" autocomplete="off" maxlength="100" bind:value={name} />
        </label>
        <label class="wide">
          <span>Expression</span>
          <textarea rows="4" maxlength="1000" autocapitalize="off" spellcheck="false" bind:value={expression}></textarea>
        </label>
        <p class="note">An SQL condition for MythTV, such as <code>program.title LIKE 'News%'</code></p>
      {:else}
        <label>
          <span>Text</span>
          <input
            type="text"
            autocomplete="off"
            maxlength="100"
            value={text}
            oninput={(e) => onEdit({ q: e.currentTarget.value })}
          />
        </label>
        <label>
          <span>Channel</span>
          <select
            value={channelId}
            onchange={(e) => {
              const id = Number(e.currentTarget.value)
              onEdit({ on: id ? [id] : [] })
            }}
          >
            <option value={0}>Any channel</option>
            {#each channels as ch (ch.id)}
              <option value={ch.id}>{ch.number} {ch.name}</option>
            {/each}
          </select>
        </label>
      {/if}

      <RecordingOptions layout={mode.options} bind:choice={options} load={loadOptions}>
        {#snippet buttons(values)}
          {#if error}
            <p class="error" role="alert">Not saved: {error.detail || error.message}</p>
          {/if}
          <button class="primary" type="submit" disabled={!complete || changing !== null}>
            {#if changing?.kind === 'customRule'}<span class="spinner" aria-hidden="true"></span>{/if}
            {values.oneShowing ? 'Record one match' : 'Record all matches'}
          </button>
        {/snippet}
      </RecordingOptions>
    </form>

    <p class="note" role="status">{summary}</p>
    {#each days as d (d.day.getTime())}
      <section>
        <h3>{formatDay(d.day)}</h3>
        <ProgrammeList programmes={d.programmes} {channels} {now} showRating {onOpen} />
      </section>
    {/each}
  </div>
</div>

<style>
  .rule {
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
  h3 {
    margin: 12px 4px 4px;
    font-size: 1rem;
  }
  .body {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 12px 16px 24px;
  }
  form {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  label {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: var(--tap);
  }
  label span {
    flex: 1;
  }
  label.wide {
    flex-direction: column;
    align-items: stretch;
    gap: 4px;
  }
  input,
  select,
  textarea {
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
  textarea {
    padding: 8px;
    font-family: ui-monospace, monospace;
    resize: vertical;
  }
  .note {
    margin: 0;
    color: var(--muted);
    font-size: 0.9rem;
  }
  form + .note {
    margin-top: 12px;
  }
  .error {
    margin: 0;
    color: var(--error);
    overflow-wrap: anywhere;
  }
</style>
