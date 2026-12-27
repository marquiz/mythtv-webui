// A fake MythTV backend for the write tests: it serves the synthetic
// fixtures moved to today, applies rule changes to its schedule, and records
// every POST it receives.
import { readFileSync } from 'node:fs'
import { createServer, type IncomingMessage, type Server, type ServerResponse } from 'node:http'
import type { AddressInfo } from 'node:net'

const FIXTURES = '../fixtures/synthetic'
const DAY = 86_400_000

interface Recording {
  Status: number
  StatusName: string
  RecordId: number
  RecType: number
}

interface Program {
  StartTime: string
  EndTime: string
  Title: string
  Channel?: { ChanId: number; CallSign: string }
  Recording?: Recording
}

interface Channel {
  ChanId: number
  CallSign: string
  Programs: Program[]
}

interface Rule {
  Id: number
  Title: string
  Type: string
  SearchType: string
  /** The rule's ID that a don't-record override replaces. */
  parent?: Recording
}

export interface Post {
  path: string
  params: Record<string, unknown>
}

const ruleTypes: Record<number, string> = { 1: 'Single Record', 4: 'Record All', 5: 'Record Weekly', 6: 'Record One', 8: 'Do not Record' }

function readFixture(name: string) {
  return JSON.parse(readFileSync(`${FIXTURES}/${name}`, 'utf8'))
}

export class MockMythTV {
  posts: Post[] = []
  /** Answer writes with an error. */
  fail = false
  /** Fail to list the recording groups. */
  failGroups = false
  /** Delay of each write, in ms. */
  delay = 0
  private channels = new Map<number, Channel>()
  private upcoming: Program[] = []
  private rules = new Map<number, Rule>()
  private nextId = 100
  private server: Server
  private shift: number

  constructor() {
    // Whole days, so that 25.12.2026 becomes today.
    const today = new Date()
    this.shift = Math.round((today.setHours(12, 0, 0, 0) - Date.parse('2026-12-25T10:00:00Z')) / DAY) * DAY
    for (const file of ['guide-2026-12-25.json', 'guide-2026-12-26.json']) {
      for (const ch of readFixture(file).ProgramGuide.Channels as Channel[]) {
        const known = this.channels.get(ch.ChanId) ?? { ...ch, Programs: [] }
        this.channels.set(ch.ChanId, known)
        for (const p of ch.Programs) {
          const moved = this.move(p)
          if (known.Programs.some((k) => k.StartTime === moved.StartTime)) continue
          delete moved.Recording
          known.Programs.push(moved)
        }
      }
    }
    for (const p of readFixture('upcoming.json').ProgramList.Programs as Program[]) {
      const rec = p.Recording!
      this.upcoming.push(this.move(p))
      this.rules.set(rec.RecordId, {
        Id: rec.RecordId,
        Title: p.Title,
        Type: ruleTypes[rec.RecType],
        SearchType: 'None',
      })
    }
    this.server = createServer((req, res) => void this.serve(req, res))
  }

  async start(): Promise<string> {
    await new Promise<void>((resolve) => this.server.listen(0, '127.0.0.1', resolve))
    return `http://127.0.0.1:${(this.server.address() as AddressInfo).port}`
  }

  stop() {
    this.server.closeAllConnections()
    this.server.close()
  }

  /** The start time of a fixture programme, moved like the data. */
  time(fixtureTime: string): string {
    return new Date(Date.parse(fixtureTime) + this.shift).toISOString().replace('.000Z', 'Z')
  }

  /** The inverse of time. */
  fixtureTime(time: string): string {
    return new Date(Date.parse(time) - this.shift).toISOString().replace('.000Z', 'Z')
  }

  /** Makes a rule a power search, as in rules made in MythTV itself. */
  makePowerSearch(ruleId: number) {
    this.rules.get(ruleId)!.SearchType = 'Power Search'
  }

  private move(p: Program): Program {
    return { ...p, StartTime: this.time(p.StartTime), EndTime: this.time(p.EndTime) }
  }

  private entry(chanId: number, start: string): Program | undefined {
    return this.upcoming.find((p) => p.Channel?.ChanId === chanId && p.StartTime === start)
  }

  private async serve(req: IncomingMessage, res: ServerResponse) {
    const url = new URL(req.url!, 'http://mock')
    const send = (body: unknown) => res.setHeader('Content-Type', 'application/json').end(JSON.stringify(body))
    const fail = (msg: string) => res.writeHead(400).end(`<HTML><HEAD><TITLE>${msg}</TITLE></HEAD></HTML>`)

    if (req.method === 'POST') {
      let body = ''
      for await (const chunk of req) body += chunk
      const params = JSON.parse(body)
      this.posts.push({ path: url.pathname, params })
      if (this.delay) await new Promise((resolve) => setTimeout(resolve, this.delay))
      if (this.fail) return fail('DATABASE ERROR')
      return send(this.write(url.pathname, params))
    }

    const q = url.searchParams
    const chanId = Number(q.get('ChanId'))
    const start = q.get('StartTime') ?? ''
    const program = this.channels.get(chanId)?.Programs.find((p) => p.StartTime === start)
    switch (url.pathname) {
      case '/Guide/GetProgramGuide': {
        const channels = [...this.channels.values()].map((ch) => ({
          ...ch,
          Programs: ch.Programs.filter((p) => p.StartTime < q.get('EndTime')! && p.EndTime > start),
        }))
        return send({ ProgramGuide: { Channels: channels } })
      }
      case '/Guide/GetProgramDetails': {
        if (!program) return send({ Program: { StartTime: null } })
        const Channel = this.channels.get(chanId)
        return send({ Program: { ...program, Channel, Recording: this.entry(chanId, start)?.Recording } })
      }
      case '/Dvr/GetUpcomingList':
        return send({ ProgramList: { Programs: this.upcoming } })
      case '/Dvr/GetRecGroupList':
        if (this.failGroups) return fail('DATABASE ERROR')
        return send({ RecGroupList: ['Default', 'Films', 'LiveTV', 'Series'] })
      case '/Dvr/GetRecordSchedule': {
        const id = Number(q.get('RecordId')) || this.entry(chanId, start)?.Recording?.RecordId
        if (id) {
          const rule = this.rules.get(id)
          return rule ? send({ RecRule: rule }) : fail('Record ID does not exist.')
        }
        if (!program) return fail('Program does not exist.')
        return send({
          RecRule: {
            Id: 0,
            Title: program.Title,
            SubTitle: '',
            ChanId: chanId,
            CallSign: this.channels.get(chanId)!.CallSign,
            StartTime: program.StartTime,
            EndTime: program.EndTime,
            Type: 'Not Recording',
            SearchType: 'None',
            RecGroup: 'Films',
            DupMethod: 'Subtitle and Description',
          },
        })
      }
    }
    res.writeHead(404).end()
  }

  private write(path: string, params: Record<string, unknown>): unknown {
    const chanId = Number(params.ChanId)
    const start = String(params.StartTime)
    const id = this.nextId++
    switch (path) {
      case '/Dvr/AddRecordSchedule': {
        const all = params.Type === 'Record All'
        const recType = Number(Object.keys(ruleTypes).find((n) => ruleTypes[Number(n)] === params.Type))
        this.rules.set(id, { Id: id, Title: String(params.Title), Type: String(params.Type), SearchType: 'None' })
        for (const ch of this.channels.values()) {
          for (const p of ch.Programs) {
            const matches = all ? p.Title === params.Title : ch.ChanId === chanId && p.StartTime === start
            if (!matches || Date.parse(p.EndTime) < Date.now()) continue
            this.upcoming.push({
              ...p,
              Channel: { ChanId: ch.ChanId, CallSign: ch.CallSign },
              Recording: { Status: -1, StatusName: 'Will Record', RecordId: id, RecType: recType },
            })
          }
        }
        return { uint: id }
      }
      case '/Dvr/AddDontRecordSchedule': {
        const entry = this.entry(chanId, start)!
        this.rules.set(id, {
          Id: id,
          Title: entry.Title,
          Type: 'Do not Record',
          SearchType: 'None',
          parent: entry.Recording,
        })
        entry.Recording = { Status: 1, StatusName: "Don't Record", RecordId: id, RecType: 8 }
        return { bool: true }
      }
      case '/Dvr/RemoveRecordSchedule': {
        const removed = Number(params.RecordId)
        const parent = this.rules.get(removed)?.parent
        this.rules.delete(removed)
        for (const p of this.upcoming) {
          if (p.Recording!.RecordId === removed && parent) p.Recording = parent
        }
        this.upcoming = this.upcoming.filter((p) => p.Recording!.RecordId !== removed)
        return { bool: true }
      }
    }
    return { bool: false }
  }
}
