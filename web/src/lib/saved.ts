// Settings of this device, kept in localStorage. Never sent anywhere.

/** Returns a saved setting, or the default if it is missing or not valid. */
export function load<T>(key: string, isValid: (v: unknown) => v is T, fallback: T): T {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(key) ?? 'null')
    return isValid(v) ? v : fallback
  } catch {
    // Not JSON, or the browser blocks storage.
    return fallback
  }
}

/** Saves a setting. If the browser refuses, it lasts until the page closes. */
export function save(key: string, value: unknown) {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // Storage is blocked or full.
  }
}

/** Tells whether v is a list of channel IDs. */
export function isIdList(v: unknown): v is number[] {
  return Array.isArray(v) && v.every((id) => Number.isInteger(id))
}
