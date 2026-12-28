// Channels hidden on this device.

import { isIdList, load, save } from './saved'

const KEY = 'hiddenChannels'

class HiddenChannels {
  ids = $state<number[]>(load(KEY, isIdList, []))

  has(id: number): boolean {
    return this.ids.includes(id)
  }

  set(id: number, hidden: boolean) {
    const others = this.ids.filter((x) => x !== id)
    this.ids = hidden ? [...others, id] : others
    save(KEY, this.ids)
  }
}

export const hidden = new HiddenChannels()
