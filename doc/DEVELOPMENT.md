# Development Workflow

Choose a reading path from the [documentation index](README.md). The deeper references are [architecture](ARCHITECTURE.md), [authentication](AUTHENTICATION.md), [sessions](SESSIONS.md), and [configuration/state](CONFIGURATION.md).

## Establish the workspace

Run commands from the directory containing [go.mod](../go.mod). The module is `github.com/clubapp8/ClubWizard`. The only executable is `./cmd/fxcore`, the headless runner the 8 VPN Android app starts as `libfxcore.so`; the control-plane clients live in `internal/` (`fxa`, `guardian`, `serverlist`, `controlplane`). See [ARCHITECTURE.md](ARCHITECTURE.md) for the layout.

Runtime code lives in `internal/service` (the daemon, the dashboard and the private API) and `internal/proxy` (the data plane), one file per responsibility, with each file's tests next to it. Use symbol searches and nearby tests before considering structural changes:

```bash
rg -n 'RunRenewalLoop|adoptPass|updateCurrentSessionToken' internal/proxy
rg -n '^func TestController' internal/proxy
```

There is no generated-code step and no frontend build: the dashboard's plain HTML, CSS, and JavaScript in `internal/service/web/` are embedded with `go:embed`, so any dashboard change requires rebuilding the runner. See [DASHBOARD.md](DASHBOARD.md).

## Toolchain and dependencies

`go.mod` declares Go `1.27.2` (with `GOTOOLCHAIN=auto` an older Go downloads it). The direct dependencies are `quic-go` (HTTP/3), `refraction-networking/utls` (the TLS client hello, [internal/firefoxtls](../internal/firefoxtls)), `golang.org/x/crypto`, `x/net` (HTTP/2) and `x/sys`, plus `golang.org/x/mobile` at a fixed commit (kept by a `tool` directive) for [mobile/](../mobile). The runner builds with `CGO_ENABLED=0`. Read current [go.mod](../go.mod) and [go.sum](../go.sum) before changing dependencies.

Control-plane requests and the proxy's CONNECT carry desktop Firefox's User-Agent for this system ([controlplane/headers.go](../internal/controlplane/headers.go)), with the Firefox release from Mozilla's product details; it is not this program's version. Do not change the TLS fingerprint, the headers, the User-Agent or the protocol while renaming or restructuring.

```bash
go version
go mod download
go mod verify
```

Run `go mod tidy` when a change adds or removes an import, and review the diff. Do not upgrade dependencies for an unrelated edit: a change needs a compatibility review of H2/H3 behavior and the supported Go version.

For an automatic Guardian relay test, `CLUBWIZARD_UPDATE_SERVER` also selects the core's `/updates.json` relay manifest. This lets an isolated Windows test use an unpublished candidate list after a real Guardian HTTP 451. Worker health remains local to the worker; only the subsequent authenticated retry contacts Guardian.

Mock control-plane transports remain authoritative even when installed after daemon configuration. Automatic relay recovery checks the active transport on each request, so a fixture's HTTP 451 cannot trigger real metadata discovery or worker traffic. Guardian's own direct retry runs before that recovery and uses the same transport, so a fixture that refuses every request sees two requests (the original and the retry) before a relay is tried. Cover both fixture/configuration orders when changing this boundary.

## Edit and verification loop

1. Define the requested behavior and inspect its source, callers, and tests.
2. Use [CHANGE-GUIDE.md](CHANGE-GUIDE.md) to identify configuration, lifecycle, and documentation surfaces.
3. Make the smallest coherent change; preserve unrelated working configuration.
4. Format touched Go files with `gofmt -w`.
5. Run focused behavior tests. For Go changes, finish with the normal suite and vet when appropriate.
6. Build the runner when the change affects compilation or distribution.
7. Update the owning document and report passed, failed, skipped, and missing verification.

Normal checks (CI runs the same):

```bash
test -z "$(gofmt -l .)"
go vet ./...
go test -count=1 -timeout=120s ./...
```

Documentation-only changes need link/language/source checks; they do not require a live account or proxy process.

## Building the Android runner

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -trimpath -ldflags "-s -w -buildid= -X github.com/clubapp8/ClubWizard/internal/version.Current=1.0.22" \
  -o libfxcore.so ./cmd/fxcore
```

Use `GOARCH=arm GOARM=7` or `GOARCH=amd64` for the other Android ABIs. For local work, `go run ./cmd/fxcore -data-dir ./dev-data` runs it on the host; use a temporary data folder so tests never touch real accounts. The flags are listed in [OPERATOR.md](OPERATOR.md#command-line).

## Signing key

[tools/sign](../tools/sign/main.go) makes an Ed25519 key (`go run ./tools/sign -keygen FILE`, which prints the public key) and signatures (`go run ./tools/sign FILE...`) for the update check ([internal/update](../internal/update), [internal/signing](../internal/signing)). The public half goes into a build with `-ldflags -X github.com/clubapp8/ClubWizard/internal/signing.Key=<base64>`. The 8 VPN Android build does not use update signatures. Keep private keys out of the repository (`*.signing-key` is ignored), chat, and logs.

## Releases

A release is a tag `v1.x.y`. The workflow `.github/workflows/release.yml` builds `libfxcore.so` for the three Android ABIs with the version from the tag and publishes them with a checksum list. The 8 VPN app does not download them: its own workflow builds the core from this repository's source. Pushing a tag is therefore optional, for people who want the binaries.

## Operational testing

Use [OPERATOR.md](OPERATOR.md) for startup flags. Local fixtures do not require Mozilla credentials. Real-account testing can send traffic, activate account access, or persist refreshed credentials.

Observe the actual listener, upstream socket, and response together when attributing live traffic. A changed IP or another proxy's success alone is insufficient.

## Completing a task

Describe the behavior changed, affected files, checks and skips, state/configuration impact, and remaining limits. Do not turn an untested possibility into a confirmed feature.
