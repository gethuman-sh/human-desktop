# Desktop App (Wails)

This repo is the `human` workflow-board desktop GUI — a [Wails v2](https://wails.io)
application presenting the delivery pipeline (Backlog → Product planning →
Implementation → Verification → Done) as an interactive 5-stage board, delivered
for SC-105 / HUM-141. Each card is a PM ticket; dragging a card forward one
column triggers that stage's `human` action through the daemon, and
placement/checkmarks/running-state derive entirely from the `[human:…]` comment
markers the daemon ships on the wire.

## Import boundary: the public contract module

The desktop backend imports **no** `github.com/gethuman-sh/human/internal/*`
package. It talks to the daemon exclusively through the public
[`human-daemon-client`](https://github.com/gethuman-sh/human-daemon-client)
contract module (imported as `client`), which exports the TCP+JSON client surface
(`ReadInfo`, `GetTrackerIssues`, `BoardTransition`, `Subscribe`,
`DockerAvailable`) plus the shared wire types (`TrackerIssuesResult`, `Issue`,
`BoardCard`, `BoardStage`, …). The core `human` repo imports the same contract and
aliases its own daemon identifiers to those types, so the daemon and this GUI
serialize literally the same structs — a single source of truth for the wire
format.

### Docker availability via the daemon

The GUI does not construct a Docker client to decide whether the
planning/implementation/verification drop targets are enabled. Instead it calls
`client.DockerAvailable(addr, token)`, which routes to the daemon's
`docker-available` command; the daemon owns devcontainer access and answers with
an injected probe. A probe error defaults to "unavailable" and does **not** fail
the board (fail-soft).

## Local dev flow (go.work)

`go.mod` pins the contract by pseudo-version, resolved from the module proxy in
CI. To build the GUI against an **un-pushed** local checkout of the contract,
clone it as a sibling of this repo and create a git-ignored `go.work` override:

```bash
# layout: ./human-desktop (this repo) and ./human-daemon-client side by side
make dev-workspace   # idempotently: go work init . ../human-daemon-client
make build
```

`go.work` and `go.work.sum` are git-ignored, so CI never enters workspace mode
and resolves the pinned pseudo-version like any other dependency. After a
contract change, push the contract repo and re-pin here:
`go get github.com/gethuman-sh/human-daemon-client@<sha>`. The daemon, GUI and TUI
ship as a matched set, so the contract is **not** independently versioned.

## Cross-platform: cgo, no cross-compile

All three Wails backends are cgo — Linux uses webkit2gtk + gtk3, Windows uses the
WebView2 runtime, macOS uses the Obj-C/WebKit toolchain. You therefore **cannot
cross-compile** all OSes from one machine; each target builds on its own native
runner. CI uses a 3-runner matrix (`.github/workflows/desktop.yml`):
`ubuntu-24.04`, `macos-14`, `windows-2022`, each installing its native webview
toolchain.

## Why plain `go build` is not a valid smoke test

`go build ./...` (or `go vet ./...`) only proves the Go source type-checks. It
does **not** produce a runnable app: Wails v2 guards `main()` with build tags
that only `wails build` / `wails dev` inject, so a plainly-built binary fails at
startup:

```
panic: Wails applications will not build without the correct build tags.
```

The only valid acceptance signal is launching the built `.app` and confirming the
window opens and the dashboard attaches to the running daemon.

## Toolchain prerequisites

* Wails CLI, pinned: `go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0` (or `make deps`)
* Node 20+ (the frontend builds via `tsc` + a dependency-free bundle step)
* Per-OS webview toolchain:
  * **macOS**: Xcode command line tools — `xcode-select --install`
  * **Linux**: `libgtk-3-dev` and `libwebkit2gtk-4.1-dev` (or `-4.0-dev` on older distros)
  * **Windows**: the WebView2 runtime (preinstalled on current Windows images)

## Building

```bash
make deps      # pinned Wails CLI
make build     # build for the current OS (cannot cross-compile)
make dev       # live-reload dev loop
make package   # clean distributable bundle (.app/.exe/AppImage)
```

`make build` wraps `wails build`, which injects the `desktop`/`production` tags
`main.go` requires, runs the frontend build, and (on macOS) wraps the binary in a
`.app` bundle using `build/darwin/Info.plist`.

## macOS code-signing / notarization (release-gating follow-up)

`wails build` does NOT sign or notarize the macOS `.app` — it delegates to Apple's
`codesign` / `notarytool` with operator-provided signing identities and secrets.
Shipping a notarized macOS build is therefore a release-gating follow-up, not
covered by the CI matrix above.
