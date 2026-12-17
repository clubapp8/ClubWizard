# Developer Documentation

This directory is the maintained English reference for developers. Start with the [development workflow](DEVELOPMENT.md), then read the documents relevant to the task. Run all command examples from the project root containing `go.mod`.

The current source and nearby tests are authoritative. These guides explain existing behavior and change boundaries; they do not replace inspecting the implementation.

## Reading paths

| Task | Read first | Then inspect |
| --- | --- | --- |
| First development task | [Development workflow](DEVELOPMENT.md), [architecture](ARCHITECTURE.md) | `go.mod` and the affected source file |
| Login, OAuth, Guardian, quota | [Authentication](AUTHENTICATION.md) | `internal/fxa`, `internal/guardian`, `internal/proxy/proxypass.go` |
| Multi-account mode, config.json, data folder | [Multi-account mode](MULTI-ACCOUNT.md) | `internal/accounts`, `internal/config`, `internal/proxy/accounts.go`, `internal/service/daemon.go` |
| Web dashboard, API, sign-in steps | [Dashboard](DASHBOARD.md), [API additions](API-ADDITIONS.md) | `internal/service`: `dashboard.go`, `dashboard_api.go`, `health.go`, `signin_flow.go`, `web/` |
| SOCKS, H2/H3, renewal, pool, concurrency | [Sessions and transports](SESSIONS.md) | `internal/proxy`: `socks.go`, `upstream_h2.go`, `pool.go`, `controller.go`, `renewal.go` |
| Settings, server selection, data-folder files | [Configuration and state](CONFIGURATION.md) | `internal/config`, `proxy.ResolveWithStateAndCountry`, state helpers |
| Implement a behavior change | [Change guide](CHANGE-GUIDE.md) | The matching source/test row |
| Operate or troubleshoot the proxy | [Operator guide](OPERATOR.md) | Dashboard, `cmd/fxcore -help` |
| The update check | [Development workflow](DEVELOPMENT.md#signing-key), [change guide](CHANGE-GUIDE.md) | `internal/update`, `internal/service/update.go`, `internal/signing`, `tools/sign` |

## Documentation map

| File | Owns |
| --- | --- |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Package/file map, service lifecycle, data/control boundaries, key interfaces |
| [MULTI-ACCOUNT.md](MULTI-ACCOUNT.md) | Accounts, failover rules, config field reference, data folder |
| [DASHBOARD.md](DASHBOARD.md) | Dashboard pages, API, login, and request security |
| [AUTHENTICATION.md](AUTHENTICATION.md) | Credential lifetimes, sign-in flow, renewal, quota and challenge handling |
| [SESSIONS.md](SESSIONS.md) | Session admission/draining, locks, pooling, failure handling, stream forwarding |
| [CONFIGURATION.md](CONFIGURATION.md) | Data-folder files, selection rules, status and persisted-state contracts |
| [DEVELOPMENT.md](DEVELOPMENT.md) | Local setup, edit loop, Android build, releases, completion expectations |
| [CHANGE-GUIDE.md](CHANGE-GUIDE.md) | Concrete change recipes, review checks, documentation maintenance |
| [API-ADDITIONS.md](API-ADDITIONS.md) | `GET /api/health`, the `failover` status object, `-log-format` |
| [OPERATOR.md](OPERATOR.md) | Running the core, flags, WARP, routing, troubleshooting |

The root [README.md](../README.md) is the user entry point.

## Fast orientation

- Module: `github.com/clubapp8/ClubWizard`; executable: `./cmd/fxcore` (the headless runner: service, dashboard, proxy); internal packages: `service`, `proxy`, `fxa`, `guardian`, `serverlist`, `accounts`, `config`, `controlplane`, `securefile`, `resolver`.
- Data: SOCKS5 CONNECT -> controller/pool -> H2 over TLS/TCP or H3 over QUIC/UDP -> Fastly -> target TCP. SOCKS5 UDP ASSOCIATE -> CONNECT-UDP on an HTTP/2 connection of its own -> Fastly -> target UDP.
- Control: per-account FxA OAuth -> Guardian ProxyPass -> bearer token for CONNECT; the account manager picks the account.
- Settings and accounts: the data folder given with `-data-dir`, edited through the dashboard (`127.0.0.1:10820`) or the app.
- Default SOCKS5 listener: `127.0.0.1:10810`, `127.0.0.1:1819` as started by the app; dashboard: `127.0.0.1:10820` (on Android a free loopback port, announced by `FXCORE_READY`).
- Run mode: one, `cmd/fxcore`, started by the 8 VPN app as `libfxcore.so` (or by hand with `go run ./cmd/fxcore -data-dir DIR`).
- The proxy has no direct-target fallback; connections go directly only by the opt-in routing rules.
- Ordinary development uses isolated local tests. Real-account tests have explicit side effects and opt-in requirements.

Use symbol names rather than historical line numbers when navigating. Keep each behavior documented in its owning guide and link to it from other documents.
