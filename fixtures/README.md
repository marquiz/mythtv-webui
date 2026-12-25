# Fixtures

MythTV replies for replay mode (`MODE=replay FIXTURES_DIR=fixtures/<set>`)
and tests. A set is a directory with one `guide-YYYY-MM-DD.json` per local day
(`Guide/GetProgramGuide` replies with `Details=true`) and `upcoming.json`
(a `Dvr/GetUpcomingList?ShowAll=true` reply). Replay moves all times by whole
local days so that the first saved day becomes today, unless
`REPLAY_SHIFT=false`.

All of the data is made up. `go run ./fixtures/gen` writes the sets below and
`internal/mythtv/testdata` from a fixed random seed, so the output is the
same on every run. The tests rely on the channel IDs, names and fixed
programmes listed here; change them in `gen/main.go` and the tests together.

## synthetic

22 visible channels (1001-1022, numbers 1-20, 100 and 3030) and a hidden one,
on 25.-26.12.2026. Programmes start before the first day and run past the
last. Fixed programmes:

- recording now: "The Snow Queen (7)" on Aurora Two (1002), 25.12. 18.00-19.20
  (Single Record, rule 9007), for tests whose clock is 25.12.2026 18:05
- two adjacent 5-minute programmes on Culture & Arts (1005), 25.12. 17.50.05
  and 17.55
- on 26.12. (always tomorrow when replayed with the shift, so these stay
  upcoming):
  - a conflict: "Home for the Holidays (12)" on Harbour TV (1004, rule 9002),
    overlapping "Winter Tales (S)" on Aurora Two (Will Record, rule 9001)
  - a skipped showing: "Granite Bay (12)" on Aurora One (1001, a don't-record
    override, rule 9005)
  - a Record All rule: "Sing Along" on Channel Three (1003, rule 9003)
  - a Record Weekly rule: "Late News" on Aurora One (rule 9006)

## dst-end

One channel on 25.10.2026, the day daylight saving time ends in Helsinki,
with one programme in each of the two 03:00-04:00 hours. Replay it with the
shift off and a fixed clock:

```sh
MODE=replay FIXTURES_DIR=fixtures/dst-end REPLAY_SHIFT=false \
  REPLAY_NOW=2026-10-25T12:00:00+02:00 TZ=Europe/Helsinki bin/mythtv-guide
```

## Your own data

The `capture` command saves a set from a live backend, for replaying your
own guide locally. It only sends `GET` requests and logs each one:

```sh
BACKEND_URL=http://mythtv.example:6544 go run ./cmd/mythtv-guide capture -out /tmp/my-guide
```

Keep such captures out of the repository: they contain your schedule and the
listings provider's data.
