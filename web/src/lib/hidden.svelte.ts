// Channels hidden on this device, kept in localStorage. Never sent anywhere.

const KEY = 'hiddenChannels'

function load(): number[] {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(v) ? v.filter((x) => typeof x === 'number') : []
  } catch {
    return []
  }
}

class HiddenChannels {
  ids = $state<number[]>(load())

  has(id: number): boolean {
    return this.ids.includes(id)
  }

  set(id: number, hidden: boolean) {
    const others = this.ids.filter((x) => x !== id)
    this.ids = hidden ? [...others, id] : others
    localStorage.setItem(KEY, JSON.stringify(this.ids))
  }
}

export const hidden = new HiddenChannels()
