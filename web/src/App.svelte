<!-- The app shell: top bar, stale banner, and the view for the URL state. -->
<script lang="ts">
  import { onMount } from 'svelte'
  import TopBar from './components/TopBar.svelte'
  import PhoneList from './components/PhoneList.svelte'
  import Scrubber from './components/Scrubber.svelte'
  import Grid from './components/Grid.svelte'
  import CustomRule from './components/CustomRule.svelte'
  import Details from './components/Details.svelte'
  import ChannelDay from './components/ChannelDay.svelte'
  import Search from './components/Search.svelte'
  import Settings from './components/Settings.svelte'
  import Upcoming from './components/Upcoming.svelte'
  import { getCustomRuleOptions, getRuleOptions } from './lib/api'
  import { i18n } from './lib/i18n/index.svelte'
  import { isIdList, load, save } from './lib/saved'
  import type { SearchFilter } from './lib/search'
  import { store } from './lib/store.svelte'
  import { hidden } from './lib/hidden.svelte'
  import { browserHistory, Router, type ProgrammeRef, type ViewState } from './lib/url'
  import { describeFreshness, Refresher } from './lib/refresh'
  import { addDays, dayKey, dayStart, formatDay, formatTime } from './lib/time'
  import { notEnded } from './lib/upcoming'
  import type { Channel, MatchKind, Programme } from './lib/api.gen'

  const router = new Router(browserHistory(), (s) => (route = s))
  let route = $state<ViewState>(router.state)
  let now = $state(new Date())
  let width = $state(window.innerWidth)
  /** The time while the scrubber is dragged, before it goes to the URL. */
  let scrubbing = $state<Date | null>(null)

  const selected = $derived(scrubbing ?? route.t ?? now)
  const loaded = $derived(store.version >= 0 && store.data.loadedDays.size > 0)
  const layout = $derived(width < 600 ? 'list' : 'grid')
  const placement = $derived(width < 600 ? 'sheet' : width < 1024 ? 'modal' : 'side')

  const channels = $derived.by((): Channel[] => {
    store.version
    return store.data.channels.filter((c) => !hidden.has(c.id))
  })

  // Day chips: from yesterday to the last day of the guide data.
  const days = $derived.by((): Date[] => {
    store.version
    const first = addDays(now, -1)
    const end = store.data.dataEndMs
    const last = end > 0 ? dayStart(new Date(end - 1)) : dayStart(now)
    const out: Date[] = []
    for (let d = first; d.getTime() <= last.getTime(); d = addDays(d, 1)) out.push(d)
    return out
  })

  /** Some days of the guide are still to be loaded. */
  const daysMissing = $derived.by((): boolean => {
    store.version
    return days.some((d) => !store.data.loadedDays.has(dayKey(d)))
  })

  // The grid's time axis: from the first to the end of the last day chip.
  const origin = $derived(days[0].getTime())
  const end = $derived(addDays(days[days.length - 1], 1).getTime())

  // Outside the guide data, say so instead of showing an empty guide.
  const edgeNotice = $derived.by((): string => {
    store.version
    const end = store.data.dataEndMs
    const t = selected.getTime()
    const at = (ms: number) => `${formatDay(new Date(ms))} ${formatTime(new Date(ms))}`
    if (end > 0 && t >= end) return i18n.t.app.noDataAfter(at(end))
    if (t < origin) return i18n.t.app.noDataBefore(at(origin))
    return ''
  })

  const freshness = $derived.by(() => {
    store.version
    return describeFreshness(store.data.updatedAt, store.data.stale, store.refreshError !== null, now.getTime())
  })

  const refresher = new Refresher(
    () => store.refresh(selected),
    (e) => (store.refreshError = e),
    document,
  )

  onMount(() => {
    store.start(selected)
    refresher.start()
    // Moves the now marker, and the guide while it follows now.
    const tick = setInterval(() => (now = new Date()), 30_000)
    return () => {
      clearInterval(tick)
      refresher.stop()
    }
  })

  $effect(() => {
    document.documentElement.lang = i18n.language
    document.title = i18n.t.app.title
  })

  // Load the day in view when it changes, and any missing days for a search.
  $effect(() => {
    route.view
    if (loaded) store.ensureDay(selected)
  })

  const conflictCount = $derived(notEnded(store.upcoming?.conflicts ?? [], now.getTime()).length)

  const canMakeRules = $derived(store.mode?.actions.includes('customRule') ?? false)
  /** Whether to link to the form for custom rules. */
  const offerCustomRule = $derived.by((): boolean => {
    const shown = store.mode?.options
    return canMakeRules && !!shown && [...shown.main, ...shown.more].includes('customRule')
  })

  /** The open programme as known from the guide or the upcoming list. */
  const known = $derived.by((): Programme | undefined => {
    store.version
    const ref = route.p
    if (!ref) return undefined
    const listed = [...(store.upcoming?.recordings ?? []), ...(store.upcoming?.conflicts ?? [])]
    return (
      store.data.find(ref.channelId, ref.start) ??
      listed.find((p) => p.channelId === ref.channelId && p.start === ref.start)
    )
  })

  /** Moves to a time; from the views without a time axis, to the guide. */
  function goToTime(t: Date | null) {
    if (route.view !== 'guide' && route.view !== 'channel') router.go({ view: 'guide', t })
    else router.update({ t })
  }

  function showInGuide(p: ProgrammeRef) {
    // The URL has whole minutes: round up, so the programme is on at t.
    const t = new Date(Math.ceil(Date.parse(p.start) / 60_000) * 60_000)
    router.go({ view: 'guide', ch: p.channelId, t })
  }

  function selectDay(day: Date) {
    const base = route.t ?? now
    const t = new Date(day.getFullYear(), day.getMonth(), day.getDate(), base.getHours(), base.getMinutes())
    goToTime(t)
  }

  function selectTime(hhmm: string) {
    const m = /^(\d{2}):(\d{2})$/.exec(hhmm)
    if (!m) return
    const t = new Date(selected)
    t.setHours(Number(m[1]), Number(m[2]), 0, 0)
    goToTime(t)
  }

  function scrubTo(t: Date, done: boolean) {
    if (done) {
      scrubbing = null
      router.update({ t })
    } else {
      scrubbing = t
    }
  }

  function retryChange() {
    if (store.notice?.retry) store.change(store.notice.retry, selected)
  }

  function openProgramme(p: ProgrammeRef) {
    router.openDetails(p)
  }

  function undoChange() {
    if (store.notice?.undo) store.change(store.notice.undo, selected)
  }

  function openCustomRule(match: MatchKind, q: string, on: number[] = []) {
    router.go({ view: 'rule', match, q, on })
  }

  /** The channels last searched, kept on this device for the next search. */
  const SEARCH_CHANNELS = 'searchChannels'
  let searchChannels = load(SEARCH_CHANNELS, isIdList, [])

  function openSearch() {
    if (route.view !== 'search') router.go({ view: 'search', q: '', genres: [], on: searchChannels })
  }

  function changeSearch(change: Partial<SearchFilter>) {
    if (change.on) {
      searchChannels = change.on
      save(SEARCH_CHANNELS, searchChannels)
    }
    router.update(change)
  }

  function openChannel(ch: number) {
    router.go({ view: 'channel', ch, t: selected })
  }
</script>

<svelte:window bind:innerWidth={width} />

<div class="app">
  <TopBar
    {selected}
    {days}
    replay={store.mode?.mode === 'replay'}
    {freshness}
    onDay={selectDay}
    onNow={() => goToTime(null)}
    onTime={selectTime}
    {conflictCount}
    view={route.view}
    onSearch={openSearch}
    onUpcoming={() => router.go({ view: 'upcoming' })}
    onSettings={() => router.go({ view: 'settings' })}
    onHome={() => router.go({ view: 'guide' })}
  />

  {#if freshness.stale && !store.loadError}
    <div class="stale" role="status">
      <span>{freshness.label}</span>
      <button onclick={() => refresher.run()}>{i18n.t.common.retry}</button>
    </div>
  {/if}

  {#if store.notice}
    <div class="notice" role={store.notice.retry ? 'alert' : 'status'} data-testid="notice">
      <span>{store.notice.text()}</span>
      {#if store.notice.retry}
        <button onclick={retryChange}>{i18n.t.common.retry}</button>
      {/if}
      {#if store.notice.undo}
        <button onclick={undoChange}>{i18n.t.common.undo}</button>
      {/if}
      <button onclick={() => (store.notice = null)}>{i18n.t.common.dismiss}</button>
    </div>
  {/if}

  <main class="content">
    <div class="view">
    {#if store.loadError}
      <div class="error" role="alert">
        <h2>{i18n.t.app.cannotLoad}</h2>
        <p>{store.loadError.text}</p>
        {#if store.loadError.detail}<p class="detail">{store.loadError.detail}</p>{/if}
        <button class="primary" onclick={() => store.start(selected)}>{i18n.t.common.retry}</button>
      </div>
    {:else if !loaded}
      <p class="loading">{i18n.t.app.loading}</p>
    {:else if route.view === 'guide' && layout === 'list'}
      {#if edgeNotice}<p class="edge" role="status">{edgeNotice}</p>{/if}
      <PhoneList
        {channels}
        data={store.data}
        version={store.version}
        time={selected.getTime()}
        now={now.getTime()}
        focus={route.ch}
        onFocus={(ch) => router.update({ ch })}
        onOpen={openProgramme}
        onChannel={openChannel}
      />
    {:else if route.view === 'guide'}
      {#if edgeNotice}<p class="edge" role="status">{edgeNotice}</p>{/if}
      <Grid
        {channels}
        dataEnd={store.data.dataEndMs}
        data={store.data}
        version={store.version}
        time={selected.getTime()}
        now={now.getTime()}
        {origin}
        {end}
        focus={route.ch}
        onTime={(t) => router.update({ t: new Date(t) })}
        onFocus={(ch) => router.update({ ch })}
        onOpen={openProgramme}
        onChannel={openChannel}
      />
    {:else if route.view === 'channel'}
      {#if edgeNotice}<p class="edge" role="status">{edgeNotice}</p>{/if}
      <ChannelDay
        channel={store.version >= 0 ? store.data.channels.find((c) => c.id === route.ch) : undefined}
        data={store.data}
        version={store.version}
        time={selected.getTime()}
        now={now.getTime()}
        onOpen={openProgramme}
        onBack={() => router.go({ view: 'guide' })}
      />
    {:else if route.view === 'upcoming'}
      <Upcoming
        upcoming={store.upcoming}
        failed={store.refreshError !== null}
        channels={store.version >= 0 ? store.data.channels : []}
        now={now.getTime()}
        onOpen={openProgramme}
      />
    {:else if route.view === 'search'}
      <Search
        filter={route}
        {channels}
        data={store.data}
        version={store.version}
        loading={daysMissing}
        now={now.getTime()}
        onFilter={changeSearch}
        onOpen={openProgramme}
        onCustomRule={offerCustomRule ? (on) => openCustomRule('contains', route.q.trim(), on) : undefined}
        onBack={() => router.go({ view: 'guide' })}
      />
    {:else if route.view === 'rule' && store.mode && canMakeRules}
      <CustomRule
        kind={route.match}
        text={route.q}
        on={route.on[0]}
        mode={store.mode}
        channels={store.version >= 0 ? store.data.channels : []}
        data={store.data}
        version={store.version}
        loading={daysMissing}
        now={now.getTime()}
        changing={store.changing}
        loadOptions={getCustomRuleOptions}
        onEdit={(change) => router.update(change)}
        onChange={(c) => store.change(c, selected)}
        onSaved={() => router.go({ view: 'upcoming' })}
        onOpen={openProgramme}
        onBack={() => router.go({ view: 'guide' })}
      />
    {:else if route.view === 'rule'}
      <p class="edge" role="status">{i18n.t.common.disabled}</p>
    {:else if route.view === 'settings'}
      <Settings
        channels={store.version >= 0 ? store.data.channels : []}
        onBack={() => router.go({ view: 'guide' })}
      />
    {/if}
    </div>

    {#if route.p && loaded}
      <Details
        programme={route.p}
        {known}
        channel={store.data.channels.find((c) => c.id === route.p?.channelId)}
        mode={store.mode}
        {placement}
        version={store.detailsVersion}
        changing={store.changing}
        onChange={(c) => store.change(c, selected)}
        load={(ch, start) => store.getDetails(ch, start)}
        loadOptions={getRuleOptions}
        onCustomRule={(title) => openCustomRule('startsWith', title)}
        onClose={() => router.closeDetails()}
        onShowInGuide={route.view === 'guide' ? undefined : showInGuide}
        onChannelDay={(p) => router.go({ view: 'channel', ch: p.channelId, t: new Date(p.start) })}
      />
    {/if}
  </main>

  {#if route.view === 'guide' && layout === 'list' && loaded}
    <Scrubber value={selected} {now} onChange={scrubTo} />
  {/if}
</div>

<style>
  .app {
    height: 100dvh;
    display: flex;
    flex-direction: column;
  }
  /* The view, and details as a side panel from 1024 px. */
  .content {
    flex: 1;
    min-height: 0;
    position: relative;
    display: flex;
  }
  .view {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }
  .stale {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 2px 8px;
    background: var(--stale-bg);
    color: var(--stale-fg);
  }
  /* A toast above the details sheet. */
  .notice {
    position: fixed;
    left: 50%;
    top: 8px;
    translate: -50% 0;
    width: max-content;
    max-width: calc(100vw - 16px);
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 8px 8px 14px;
    border: 1px solid var(--line);
    border-radius: 10px;
    background: var(--surface);
    box-shadow: var(--shadow);
    z-index: 50;
  }
  .notice span {
    overflow-wrap: anywhere;
  }
  .notice button {
    flex: none;
  }
  .edge {
    flex: none;
    margin: 0;
    padding: 8px 12px;
    background: var(--surface-strong);
    font-weight: 600;
    text-align: center;
  }
  .error,
  .loading {
    padding: 24px 16px;
    margin: 0;
  }
  .detail {
    color: var(--muted);
    font-size: 0.9rem;
  }
</style>
