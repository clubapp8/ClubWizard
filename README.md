# ClubWizard

**English** · [فارسی](README.fa.md)

ClubWizard is the Firefox VPN core used by the 8 VPN Android app. The headless runner also builds for Linux, Windows and macOS. It signs in with Firefox Accounts,
keeps a pool of accounts with automatic failover, and serves a local SOCKS5 / HTTP proxy. The app runs
it as a child process (`libfxcore.so`).

> **Unofficial.** This project is not made, endorsed or supported by Mozilla and is not affiliated with
> it. Firefox and Mozilla are trademarks of the Mozilla Foundation. Use only accounts you are
> authorized to use, and respect Mozilla's service terms.

## Features

- SOCKS5 (CONNECT and UDP ASSOCIATE) and an HTTP proxy on one local port.
- Several Firefox Accounts; the next one takes over at a quota threshold (default 95%).
- Upstream over HTTP/2 (default), HTTP/3 or HTTP/1, with an optional upstream SOCKS5 proxy (WARP engine).
- Location choice: recommended, `fastest` by measured delay, or a country code.
- Optional routing of a region's sites directly, DNS settings, sleeping when unused.
- A private local API and web dashboard for accounts, settings, logs and tests.

## Repository layout

```
cmd/fxcore/    Headless runner (libfxcore.so for Android; fxcore for Linux, Windows, macOS)
internal/      The core: accounts, sign-in, proxy, routing, service and its local API
mobile/        Entry points for embedding in an Android process
tools/sign/    Signing tool for the update check
doc/           Developer and operator guides (start with doc/README.md)
```

## Build

Go 1.27.2 or newer (see `go.mod`).

```
go vet ./... && go test ./...

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -trimpath -ldflags "-s -w -buildid= -X github.com/clubapp8/ClubWizard/internal/version.Current=1.0.22" \
  -o libfxcore.so ./cmd/fxcore
```

Use `GOARCH=arm GOARM=7` or `GOARCH=amd64` for the other Android ABIs.
For desktop, set `GOOS=linux|windows|darwin` and `GOARCH=amd64|arm64`, and name the output `fxcore` (`fxcore.exe` on Windows). To try it on a computer:
`go run ./cmd/fxcore -data-dir ./dev-data`.

The 8 VPN workflow builds the core from this repository's source (branch `main`), without a release.
Pushing a tag `v1.x.y` also runs `.github/workflows/release.yml`, which publishes the three Android
binaries and six desktop binaries (Linux, Windows, macOS; amd64 and arm64) with `SHA256SUMS.txt`; that is optional and only for standalone use.

## Command line

```
libfxcore.so -data-dir DIR [-listen 127.0.0.1:1819] [-country ""|fastest|CC] [-transport h2|h3|h1]
             [-ip-version auto|dual|ipv6_first|ipv4|ipv6] [-upstream HOST:PORT] [-off]
             [-verbose] [-log-format text|json]
```

`-data-dir` is required. `-off` starts with the proxy off (accounts and locations only). The core prints
`FXCORE_READY <host:port>` on standard output when its API is up, logs to standard error, and stops on
SIGTERM or when standard input closes.

## Local API

The API listens on a loopback address announced by `FXCORE_READY`. Every request needs the token from
`<data-dir>/local-api.token` in the `X-Local-Token` header. Main paths (full list: [doc/DASHBOARD.md](doc/DASHBOARD.md)):

| Path | Purpose |
| --- | --- |
| `GET /api/status` | Engine state, active account, exit, usage, and `failover` |
| `GET /api/health` | `{ok, phase, code, proxy_listening, active_account, accounts_usable, version}`; with `?ready=1` the HTTP status is 503 while the proxy is not serving |
| `POST /api/power` | Turn the proxy on or off |
| `GET /api/accounts`, `POST /api/signin` | Accounts and sign-in |
| `GET/PUT /api/settings`, `POST /api/location` | Settings and location |
| `GET /api/logs`, `GET /api/connections` | Logs and connections |

`failover` in `/api/status` shows the switch threshold, the usable account count, the active account's
use, the percent left before the switch, and the next account. Details: [doc/API-ADDITIONS.md](doc/API-ADDITIONS.md).

## Documentation

[doc/README.md](doc/README.md) is the index. Taking changes from the base project: [doc/SYNC-UPSTREAM.md](doc/SYNC-UPSTREAM.md).

## License

GPL-3.0, see [LICENSE](LICENSE). Parts of this program derive from an earlier GPL-3.0 project; see
[NOTICE](NOTICE) and [UPSTREAM.md](UPSTREAM.md).
