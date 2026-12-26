// Geometry of the channels x time grid, kept out of the component so it
// can be unit tested. Time runs from origin at a fixed 4 px per minute.

export const PX_PER_MIN = 4
export const ROW_HEIGHT = 64
export const CHANNEL_WIDTH = 96
export const HEADER_HEIGHT = 32
/** Programmes narrower than this get an extended hit area. */
export const MIN_HIT = 44
/** The selected time is this far from the left edge of the cells. */
export const LEAD_MIN = 30

const MINUTE = 60_000

export function xOf(t: number, origin: number): number {
  return ((t - origin) / MINUTE) * PX_PER_MIN
}

export function timeAt(x: number, origin: number): number {
  return origin + (x / PX_PER_MIN) * MINUTE
}

/** The horizontal scroll position that shows time t at the lead position. */
export function scrollLeftFor(t: number, origin: number): number {
  return Math.max(0, xOf(t, origin) - LEAD_MIN * PX_PER_MIN)
}

/** The time shown at the lead position for a horizontal scroll position. */
export function timeForScroll(scrollLeft: number, origin: number): number {
  return timeAt(scrollLeft + LEAD_MIN * PX_PER_MIN, origin)
}

export interface Span {
  start: number
  end: number
}

/**
 * Returns the hit area [left, right) of a cell in px: the cell itself, or
 * MIN_HIT wide around its centre for a short one.
 */
export function hitArea(p: Span, origin: number): [number, number] {
  const left = xOf(p.start, origin)
  const right = xOf(p.end, origin)
  if (right - left >= MIN_HIT) return [left, right]
  const mid = (left + right) / 2
  return [mid - MIN_HIT / 2, mid + MIN_HIT / 2]
}

/**
 * Returns the programmes to choose from for a tap at x on a short cell: the
 * short programmes whose hit areas contain x. One means open it directly.
 */
export function tapCandidates<T extends Span>(row: T[], x: number, origin: number): T[] {
  return row.filter((p) => {
    const w = xOf(p.end, origin) - xOf(p.start, origin)
    if (w >= MIN_HIT) return false
    const [l, r] = hitArea(p, origin)
    return x >= l && x < r
  })
}
