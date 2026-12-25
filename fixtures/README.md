# Fixtures

Saved MythTV replies used by replay mode and tests.

## Your own data

The `capture` command saves a set from a live backend, for replaying your
own guide locally. It only sends `GET` requests and logs each one:

```sh
BACKEND_URL=http://mythtv.example:6544 go run ./cmd/mythtv-guide capture -out /tmp/my-guide
```

Keep such captures out of the repository: they contain your schedule and the
listings provider's data.
