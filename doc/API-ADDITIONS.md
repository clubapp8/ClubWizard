# API additions (part 4)

Everything here only adds to the private API. No existing path, flag, field or output line changed,
so the 8 VPN app (`FirefoxCore.kt`, `FxUsage.kt`) works without any change.

## `GET /api/health`

Same access rules as the rest of `/api/` (the app sends `X-Local-Token`). Always answers 200 while the
API itself answers; `ok` says whether the proxy is serving.

```json
{"ok":true,"phase":"running","proxy_listening":true,"active_account":true,"accounts_usable":2,"version":"1.0.22"}
```

- `ok`: `phase` is `running` and the proxy has a listener.
- `phase`, `code`: the engine state (`state` in `/api/status`).
- `accounts_usable`: enabled accounts whose status is `ready`.
- `GET /api/health?ready=1`: the HTTP status follows `ok` (503 while the proxy is not serving), for tools
  that only read the status code. A core started with `-off` is not `ok` by design.

## `failover` in `GET /api/status`

A new object next to `accounts` and `switch_threshold_percent`:

```json
"failover":{"threshold_percent":95,"usable_count":2,"active_used_percent":40,
            "active_remaining_to_threshold_percent":55,
            "next":{"id":"...","name":"b@example.com","position":2}}
```

`next` is the first enabled, ready account that is not active, in priority order. It is absent when there is
none. Clients that do not know the field ignore it.

## `-log-format json` (fxcore)

`libfxcore.so ... -log-format json` writes each log line on standard error as one JSON object:

```json
{"time":"2026-12-17T23:10:00Z","level":"INFO","msg":"..."}
```

The default is `text`, the same line as before, so the app's log reader is unaffected unless it passes the flag.
The dashboard's log view (`/api/logs`) is the same in both formats.

## What can break Kotlin

Nothing in this part. A strict JSON decoder in the app that rejects unknown fields would reject `failover`;
`FirefoxCore.kt` and `FxUsage.kt` should be checked for that if they use one.
