# Changelog

## v0.6.1

- Improve translations

## v0.6.0

- Filter the search by type and channel, also without a text: "Film & drama"
  alone lists the films and series of the week. Some channels do not send the
  types; their programmes are under "No type". The channels are remembered for
  the next search.
- The guide is available in Finnish. It follows the browser's language, unless
  another is chosen in the settings. In English, the weekdays are now in English
  too.
- These choices, like the hidden channels, are kept in the browser, and
  nothing is stored on the server.
- The channel of a custom rule is kept when the page is reloaded.
- Error replies of the API have a `code`, and the message of a refused change
  (409) has moved from `detail` to `error`.

## v0.5.0

- The guide refuses requests for hostnames that it does not know, so that a
  website cannot use it through a visitor's browser (DNS rebinding). If you use
  the guide with a name that has a dot, such as `guide.example`, and without a
  login, set `ALLOWED_HOSTS` (`allowedHosts` in the chart) before the upgrade.
- Safer on the internet: security headers with a content policy, HSTS when the
  login is over HTTPS, and limits for slow and idle connections.
- Limit how often a login can be started.
- A password in `BACKEND_URL` is no longer logged, and the backend's address is
  no longer sent to the browser when MythTV is unreachable.
- `networkPolicy` in the chart limits the pod's connections. It is off by
  default.
- With a login, the log tells which user made or removed a recording rule.
- The session cookie has a new name over HTTPS, `__Host-mythtv_guide_session`.
  Everyone has to log in again after the upgrade.
- Fix a brief error that could show while the page changes to the login.

## v0.4.0

- Optional login with an OpenID Connect provider: `OIDC_ISSUER_URL`,
  `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` and `OIDC_REDIRECT_URL` (`oidc` in the
  chart). It is off by default. See "Login" in the README.
- `REQUIRE_LOGIN` (`requireLogin` in the chart) makes the server refuse to
  start if no login is configured.
- Logins last 30 days and are kept in memory, so a restart of the server asks
  everyone to log in again.

## v0.3.1

- Successful health checks are no longer logged by default.
- `LOG_LEVEL` (`logLevel` in the chart) sets the log level. `debug` shows the
  calls to MythTV and the health checks.
- The `listening` line in the log tells if a MythTV login is configured.

## v0.3.0

- Custom rules: record everything whose title starts with or contains a text,
  on any channel or on one. The form shows the matches before saving, and a
  new rule can be undone. It opens from the programme details and the search,
  unless `customRule` is left out of the recording options.
- `CUSTOM_EXPRESSIONS` (`customExpressions` in the chart) also allows rules
  with one's own MythTV power search expression. It is off by default, as
  MythTV runs the expression as SQL.
- Power searches of the types Record All and Record One can be removed, also
  those made in MythTV. The confirmation shows the expression.
- The server can log in to MythTV, for when MythTV requires it:
  `BACKEND_USERNAME` and `BACKEND_PASSWORD` (`backendAuth.existingSecret` in
  the chart). See "MythTV's login" in the README.

## v0.2.0

- Search for upcoming programmes by title.
- Choose the recording group when recording.
- More recording options: limit a series to a channel, a time, a weekday or
  an episode, record just one showing of it, and set how repeats are skipped,
  how many recordings are kept, and whether they may be deleted when the disk
  is full.
- `RECORDING_OPTIONS_MAIN` and `RECORDING_OPTIONS_MORE`
  (`recordingOptions` in the chart) set which options are shown. The minutes
  to start early and end late and the priority are hidden by default.
- Record One rules can be removed.
- The API for recording has changed: `POST /api/rules` replaces
  `/api/recordings` and `/api/skips`. Reload pages that were open during the
  upgrade.

## v0.1.1

- Fix the guide jumping back to an earlier time when programme details are
  closed after scrolling.

## v0.1.0

- Record a showing or a series, skip a showing, and undo these, when
  `WRITES_ENABLED` is set.
- Helm chart, `oci://ghcr.io/marquiz/charts/mythtv-guide`.
- Images and the chart are signed with cosign.

## v0.0.1

First version: read-only program guide and upcoming recordings. Scheduling
recordings is not supported yet.
