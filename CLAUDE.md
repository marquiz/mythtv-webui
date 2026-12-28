# CLAUDE.md

A phone-first web UI for the MythTV v36 program guide: a Go server that embeds
a Svelte 5 SPA. See [README.md](README.md) for the `make` targets and the
configuration, and [fixtures/README.md](fixtures/README.md) for the test data.

A small, readable codebase is an explicit goal. Prefer the standard library
and plain code over new dependencies and abstractions.

## This repo is public

Never commit real guide listings, recording schedules, or host names and other
details of a private network, not even in tests, examples or commit messages.
`mythtv-guide capture` saves real data: keep its output out of git.

## Layout

- `cmd/mythtv-guide`: configuration from the environment, startup, `capture`
- `internal/mythtv`: MythTV Services API client, replay and capture. MythTV's
  JSON types stay here.
- `internal/guide`: the app's own types, conversions, the in-memory snapshot,
  and the scheduler that changes recording rules
- `internal/auth`: the optional OpenID Connect login and its sessions
- `internal/server`: HTTP routes, error mapping, serving the SPA
- `web/src/lib`: data loading, time, URL state; `web/src/components`: the views
- `web/src/lib/i18n`: every text of the UI, in English and Finnish
- `web/e2e`: Playwright tests
- `charts/mythtv-guide`: Helm chart

## Rules

- Requests are never forwarded to MythTV. The server makes only the calls
  written in its code.
- Writes are off unless `WRITES_ENABLED` is set, and never on in replay mode.
  The tests assert which MythTV endpoints are called.
- With a login configured, everything under `/api/` needs a session. Never log
  login codes, tokens or the client secret.
- Never make a write against a live MythTV backend without asking the user.
- A recording rule is passed through as raw JSON, so that no template setting
  is lost. Don't turn it into a struct.
- Custom rules are SQL that MythTV runs. Expressions are built and checked only
  in `internal/guide/custom.go`, never in the browser, and the user's own are
  refused unless `CUSTOM_EXPRESSIONS` is set.
- MythTV details and logic belong in Go; the web code is mostly layout.
- The API uses UTC. The UI shows local time, and local days can be 23 or 25
  hours long: use the helpers in `web/src/lib/time.ts`.
- No text for the user in the components or in `web/src/lib`: add it to both
  `i18n/en.ts` and `i18n/fi.ts`, as a whole sentence. The server's errors have a
  code (`ErrorCode` in `internal/guide/types.go`), which the UI translates.
- The view state lives in the URL hash and changes only through `Router`
  (`web/src/lib/url.ts`).
- Touch targets are at least 44x44 px, and nothing depends on hover.

## Generated files

Don't edit these by hand; `make check` fails if the first two are out of date.

| File | Source | Command |
|---|---|---|
| `web/src/lib/api.gen.ts` | `internal/guide/types.go` | `make generate` |
| `charts/mythtv-guide/README.md` | `values.yaml`, `README.md.gotmpl` | `make chart-docs` |
| `fixtures/synthetic`, `fixtures/dst-end`, `internal/mythtv/testdata` | `fixtures/gen/main.go` | `go run ./fixtures/gen` |

## Before finishing a change

- Run `make check`, and `make e2e-docker` for changes that affect the UI or
  the API. E2E tests run the built binary, which both e2e targets rebuild.
- Update the README and the chart when the configuration changes.
- Pin GitHub actions by commit hash and container images by digest, with the
  version noted. The Playwright npm package and its image (in the `Makefile`
  and `check.yaml`) must have the same version.

## Commits and releases

- Subjects are short and imperative, with a `web:` prefix for changes only to
  the SPA. The body says why, briefly.
- A push to `main` publishes the `v0.0.0-main` image and chart, and a `vX.Y.Z`
  tag publishes a release. Ask before pushing either.
- Before a release tag, add the version to `CHANGELOG.md`.
