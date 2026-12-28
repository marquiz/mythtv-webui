<!-- Time scrubber for the phone list: a 24-hour ruler under a fixed thumb
     in the middle. Dragging the ruler moves the selected time continuously,
     across days; tapping it jumps to the tapped time. While dragging, the
     time is reported with done=false; on release it is snapped to 5 minutes
     and reported with done=true. -->
<script lang="ts">
  import { i18n } from '../lib/i18n/index.svelte'
  import { formatDay, formatTime, formatWeekday } from '../lib/time'

  let {
    value,
    now,
    onChange,
  }: {
    value: Date
    now: Date
    onChange: (t: Date, done: boolean) => void
  } = $props()

  const MINUTE = 60_000
  const HOUR = 60 * MINUTE
  const SNAP = 5 * MINUTE
  /** Movement (px) below which a pointer press is a tap. */
  const TAP_SLOP = 6

  let width = $state(360)
  const pxPerMs = $derived(width / (24 * HOUR))

  interface Tick {
    x: number
    label: string
    day: string
  }

  // Full hours within ±12 h of the value; labels every 3 hours.
  const ticks = $derived.by((): Tick[] => {
    const out: Tick[] = []
    const v = value.getTime()
    const first = Math.ceil((v - 12 * HOUR) / HOUR) * HOUR
    for (let t = first; t <= v + 12 * HOUR; t += HOUR) {
      const d = new Date(t)
      const h = d.getHours()
      out.push({
        x: width / 2 + (t - v) * pxPerMs,
        label: h % 3 === 0 ? String(h).padStart(2, '0') : '',
        day: h === 0 ? formatWeekday(d) : '',
      })
    }
    return out
  })
  const nowX = $derived(width / 2 + (now.getTime() - value.getTime()) * pxPerMs)

  let drag: { x: number; value: number; moved: boolean } | null = null
  let pending: Date | null = null
  let frame = 0

  function snap(t: number, step: number): Date {
    return new Date(Math.round(t / step) * step)
  }

  // Report at most once per frame while dragging.
  function report(t: Date) {
    pending = t
    if (frame) return
    frame = requestAnimationFrame(() => {
      frame = 0
      if (pending) onChange(pending, false)
    })
  }

  function down(e: PointerEvent) {
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    drag = { x: e.clientX, value: value.getTime(), moved: false }
  }

  function move(e: PointerEvent) {
    if (!drag) return
    const dx = e.clientX - drag.x
    if (Math.abs(dx) > TAP_SLOP) drag.moved = true
    if (drag.moved) report(snap(drag.value - dx / pxPerMs, MINUTE))
  }

  function up(e: PointerEvent) {
    if (!drag) return
    const el = e.currentTarget as HTMLElement
    let t: number
    if (drag.moved) {
      t = drag.value - (e.clientX - drag.x) / pxPerMs
    } else {
      // A tap: jump to the tapped time.
      const x = e.clientX - el.getBoundingClientRect().left
      t = drag.value + (x - width / 2) / pxPerMs
    }
    drag = null
    cancelAnimationFrame(frame)
    frame = 0
    pending = null
    onChange(snap(t, SNAP), true)
  }

  function key(e: KeyboardEvent) {
    const steps: Record<string, number> = {
      ArrowLeft: -15 * MINUTE,
      ArrowRight: 15 * MINUTE,
      PageDown: -HOUR,
      PageUp: HOUR,
    }
    const step = steps[e.key]
    if (step === undefined) return
    e.preventDefault()
    onChange(snap(value.getTime() + step, SNAP), true)
  }
</script>

<div
  class="scrubber"
  bind:clientWidth={width}
  role="slider"
  tabindex="0"
  aria-label={i18n.t.guide.time}
  aria-valuemin={0}
  aria-valuemax={0}
  aria-valuenow={value.getTime()}
  aria-valuetext="{formatDay(value)} {formatTime(value)}"
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  onkeydown={key}
  data-testid="scrubber"
>
  {#each ticks as tick (tick.x)}
    <span class={['tick', { major: tick.label !== '' }]} style:left="{tick.x}px"></span>
    {#if tick.label}
      <span class="label" style:left="{tick.x}px">{tick.label}{#if tick.day}<small>{tick.day}</small>{/if}</span>
    {/if}
  {/each}
  {#if nowX >= 0 && nowX <= width}
    <span class="now" style:left="{nowX}px" title={i18n.t.common.now}></span>
  {/if}
  <span class="thumb">{formatTime(value)}</span>
</div>

<style>
  .scrubber {
    flex: none;
    position: relative;
    height: 56px;
    overflow: hidden;
    background: var(--surface);
    border-top: 1px solid var(--line);
    touch-action: none;
    user-select: none;
    cursor: grab;
  }
  .tick {
    position: absolute;
    bottom: 0;
    width: 1px;
    height: 8px;
    background: var(--muted);
  }
  .tick.major {
    height: 14px;
  }
  .label {
    position: absolute;
    top: 8px;
    transform: translateX(-50%);
    font-size: 0.85rem;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
    display: flex;
    flex-direction: column;
    align-items: center;
    line-height: 1.1;
  }
  .label small {
    font-size: 0.7rem;
  }
  .now {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 2px;
    background: var(--now);
  }
  .thumb {
    position: absolute;
    left: 50%;
    top: 6px;
    transform: translateX(-50%);
    background: var(--accent);
    color: var(--accent-fg);
    border-radius: 6px;
    padding: 6px 10px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    box-shadow: var(--shadow);
    pointer-events: none;
  }
</style>
