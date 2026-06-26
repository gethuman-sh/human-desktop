.PHONY: deps build dev package dev-workspace

# deps installs the pinned Wails CLI used by build/dev/package.
deps:
	go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0

# build produces a runnable app for the CURRENT OS only — the cgo webview
# backend cannot be cross-compiled (see docs/desktop-app.md). wails build runs
# the frontend build (tsc + bundle), compiles the backend, and injects the
# desktop/production tags Wails needs so main() does not panic at startup.
build:
	wails build

# dev runs the live-reload development loop.
dev:
	wails dev

# package produces a clean distributable bundle (.app / .exe / AppImage).
package:
	wails build -clean

# dev-workspace creates a git-ignored go.work that overrides the pinned
# human-daemon-client contract with a sibling working tree at
# ../human-daemon-client, so the app builds against un-pushed contract edits.
# Idempotent; CI never runs this (go.work is git-ignored) and resolves the
# pinned pseudo-version from the module proxy like any other dependency.
dev-workspace:
	test -f go.work || go work init . ../human-daemon-client
