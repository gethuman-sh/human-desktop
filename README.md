# Workflow Board (desktop)

A native cross-platform desktop app ([Wails v2](https://wails.io)) presenting the
delivery pipeline as an interactive 5-stage board. Each card is a PM ticket;
dragging a card forward one column triggers that stage's `human` action through
the running daemon. Placement, checkmarks and running/error state all derive from
the `[human:…]` comment markers the daemon ships on the wire — the frontend never
re-derives a stage.

## What it does

- Renders five forward-order columns: Backlog → Product planning → Implementation → Verification → Done, with per-column counts.
- Card badges: a checkmark when a stage is done, a spinner while an agent runs it, an error badge on failure.
- Drag a card to its single next column to advance it — earlier or non-adjacent targets reject and snap back; no backward target is offered. The drag is the consent; there is no secondary confirmation.
- The Done column uses a guarded inner drop zone (not the whole column) so a stray drop cannot push a pull request.
- Optimistic move on drop, then reconcile from the daemon (which is authoritative: it re-derives the card from live comments and enforces forward-only/gated rules server-side).
- When Docker is unavailable the planning/implementation/verification drop targets are disabled (Done stays enabled, since it only pushes a branch and opens a PR).
- Live updates: subscribes to the daemon and refetches on every change event — no independent polling loop, mirroring the TUI.

## Architecture

- `app.go` — the Go backend bound into the webview. It talks ONLY to the public [`human-daemon-client`](https://github.com/gethuman-sh/human-daemon-client) contract module (`client.GetTrackerIssues` / `client.BoardTransition` / `client.Subscribe` / `client.DockerAvailable`) and imports **no** `internal/*` package; credential handling, PM-role resolution, the destructive-confirm bypass and Docker-availability all live in the daemon.
- `main.go` — Wails bootstrap and the daemon subscription bridge.
- `frontend/` — the HTML/TS board. `src/board.ts` is the typed source; `dist/` is the checked-in built output that `//go:embed all:frontend/dist` ships, so the app runs without a separate npm build. `npm run build` regenerates `dist/`.

The Go backend is a cgo webview build, so it is produced only via `wails build`
(`make build`) on a native runner per OS — never a plain `go build` (see
[docs/desktop-app.md](docs/desktop-app.md)).

## Build

See [docs/desktop-app.md](docs/desktop-app.md). In short:

```bash
make deps    # pinned Wails CLI
make build   # build for the current OS (cannot cross-compile)
make dev     # live-reload dev loop
```
