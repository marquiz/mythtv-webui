# mythtv-webui

A small web UI for browsing the MythTV v36 program guide and its recording
status, made for phones first. It is a Go server (`cmd/mythtv-guide`) that
embeds a Svelte SPA (`web/`) and talks to the MythTV Services API itself; the
browser never contacts MythTV. It is read-only unless `WRITES_ENABLED` is set,
and can require a [login](#login).

The UI is in English and Finnish. It follows the browser's language, unless
another is chosen in the settings. The settings are kept in the browser.

## Development

Needs Go 1.26+ and Node 26+. Helm, for the chart, is built from `tools/go.mod`.

| Command | What it does |
|---|---|
| `make dev` | Runs the server against `BACKEND_URL` (default `http://localhost:6544`, read-only) on `localhost:8080`, and the Vite dev server on port 5173 (also on the LAN, for phones) with `/api` and `/auth` proxied to the server. Open http://localhost:5173. |
| `make test` | Go tests (`go test -race ./...`) and Vitest unit tests. |
| `make build` | Builds the SPA and `bin/mythtv-guide` with the SPA embedded. |
| `make image` | Builds the container image `ghcr.io/marquiz/mythtv-guide:dev`. |
| `make check` | gofmt, vet, Go tests, Svelte type check, Vitest, SPA build, generated types up to date, Helm chart. |
| `make e2e` | Playwright tests (Chromium and WebKit) against the server in replay mode with `fixtures/synthetic` and a fixed clock. Needs the browsers' system libraries (`npx playwright install --with-deps`). |
| `make e2e-docker` | The same in the Playwright container image, with no browser setup on the host. Pass Playwright arguments in `E2E_ARGS`, e.g. `E2E_ARGS="grid --project=chromium"`. |
| `make generate` | Regenerates `web/src/lib/api.gen.ts` from the Go app types in `internal/guide/types.go`. |

## Configuration

The server reads its configuration from the environment:

| Variable | Default | Meaning |
|---|---|---|
| `BACKEND_URL` | `http://localhost:6544` | MythTV backend |
| `BACKEND_USERNAME`, `BACKEND_PASSWORD` | | MythTV account that the server logs in with. See [MythTV's login](#mythtvs-login) |
| `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_REDIRECT_URL` | | Require a login. Set all of them or none. See [Login](#login) |
| `REQUIRE_LOGIN` | `false` | Refuse to start if no login is configured |
| `ALLOWED_HOSTS` | | Hostnames that the guide is used with, separated by commas, e.g. `guide.example`. Requests for other names are refused, so that a website cannot reach the guide through a visitor's browser (DNS rebinding). IP addresses, names without a dot, and the hostname in `OIDC_REDIRECT_URL` are always allowed |
| `MODE` | `live` | `live`, or `replay` to serve saved fixtures |
| `FIXTURES_DIR` | `fixtures` | Fixtures for replay mode |
| `REPLAY_SHIFT` | `true` | Shift replayed days so the first saved day is today |
| `REPLAY_NOW` | | Replay only: the server's clock at startup, e.g. `2026-10-25T12:00:00+02:00` |
| `WRITES_ENABLED` | `false` | Allow recording a showing or a series, skipping a showing, recording by a part of the title, and removing such rules. Everyone who can use the guide can then do so; without a [login](#login) that is anyone who can reach the server. Ignored in replay mode |
| `CUSTOM_EXPRESSIONS` | `false` | With `WRITES_ENABLED`, also allow recording rules with one's own SQL expression (MythTV's power search). MythTV runs it in its database, where it can be slow or read other tables, so allow it only if you trust everyone who can use the guide |
| `RECORDING_OPTIONS_MAIN` | `group` | Recording options that are always visible, separated by commas |
| `RECORDING_OPTIONS_MORE` | the others, except `startEarly`, `endLate` and `priority` | Recording options under "More options". Those in neither list are hidden. `none` is an empty list |
| `REFRESH_INTERVAL` | `5m` | How often the guide data is reloaded |
| `BACKEND_TIMEOUT` | `8s` | Timeout of each MythTV call |
| `NATIVE_UI_URL` | | Public URL of MythTV's own web app |
| `LISTEN_ADDR` | `:8080` | Listen address |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. `debug` adds the calls to MythTV and the health checks |
| `TZ` | system | Time zone for local days |

### Login

Without a login, anyone who can reach the guide can use it. It can require one
from an OpenID Connect provider, such as [Authentik](https://goauthentik.io/).
Everyone whom the provider lets in has the same rights.

1. In the provider, add a confidential client that uses the authorization code
   flow, with the redirect URI `https://guide.example/auth/callback`. In
   Authentik that is an application with an OAuth2/OpenID provider, which needs
   a signing key. Everyone with an account can sign in, unless you bind users
   or groups to the application.
2. Set `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` from the
   provider, and `OIDC_REDIRECT_URL` to the redirect URI. Authentik's issuer is
   `https://authentik.example/application/o/<slug>/`, with the slash at the end.
3. Serve the guide only over HTTPS, and redirect HTTP to it. The browser does
   not keep the login over plain HTTP if the redirect URI has HTTPS.
4. Set `REQUIRE_LOGIN=true`, so that the guide does not start without a login
   if the settings above are lost by mistake.

A login lasts 30 days. Logins are kept in memory, so a restart ends them all,
also those of users who have since been removed from the provider.

If the guide can be reached from the internet:

- Limit who can sign in at the provider, and use a second factor there. A user
  can change all recordings.
- Leave `CUSTOM_EXPRESSIONS` off.
- Limit what the guide can connect to, for example with a network policy
  (`networkPolicy` in the [chart](charts/mythtv-guide/README.md#network-policy)).
  It needs only DNS, MythTV and the provider.
- From outside, check that `/api/mode` answers 401.
- The guide limits how often a login can be started, for all users together: 20
  at once, then one per second. A flood can thus block new logins, but not those
  who are signed in. To prevent that, limit `/auth/` by address in the proxy.

The log tells who made or removed a recording rule: `user` is the name, and
`sub` the provider's own ID of the user.

If the redirect URI has HTTPS, the guide sends `Strict-Transport-Security`.
Browsers then refuse plain HTTP for its hostname, on every port, until a day
after the last visit to the guide. If something else there has only plain HTTP,
such as MythTV's own web app (`NATIVE_UI_URL`), give the guide a hostname of its
own.

To try it with `make dev`, use the redirect URI
`http://localhost:5173/auth/callback`.

### MythTV's login

MythTV v36 can require a login for its web app and API. The guide then needs an
account too. To turn it on without downtime:

1. In MythTV's web app, open the users in the dashboard settings. Change the
   default password of `admin`, and add a user for the guide. Give it a random
   password that is not used elsewhere, as MythTV does not store passwords
   safely.
2. Give the guide the credentials, and check that it still works. It logs in
   whether or not MythTV requires it, so a wrong password shows up now.
3. Log in to MythTV's web app as `admin`, and require authentication from all
   clients.

Other clients of MythTV's HTTP API then have to log in too. This is not a login
to the guide itself, which has [its own](#login).

## Images

The `image` workflow runs the checks, then pushes
`ghcr.io/marquiz/mythtv-guide`:

- `v0.0.0-main` from every push to `main`. It is overwritten each time, so
  use it for trying things out, with `imagePullPolicy: Always`.
- `vX.Y.Z` from a `vX.Y.Z` tag, for deployments.

Images after `v0.0.1` are signed with [cosign](https://docs.sigstore.dev/)
(keyless). To verify one:

```sh
cosign verify ghcr.io/marquiz/mythtv-guide:v0.0.0-main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp '^https://github.com/marquiz/mythtv-webui/\.github/workflows/image\.yaml@refs/(heads/main|tags/v.+)$'
```

## Helm chart

The same workflow pushes and signs the chart
`oci://ghcr.io/marquiz/charts/mythtv-guide`, versioned like the image but
without the `v`. See [its README](charts/mythtv-guide/README.md), which
`make chart-docs` generates from `values.yaml`.

## License

Apache License 2.0, see [LICENSE](LICENSE).
