//go:build wailsapp

package main

import (
	"context"
	"embed"
	"time"

	client "github.com/gethuman-sh/human-daemon-client"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	// REGRESSION GUARD: this app must be built with `wails build` (make desktop)
	// — NOT `go build ./desktop/`. Wails' main() requires the build tags that
	// only `wails build`/`wails dev` inject; a plain `go build` links but the app
	// fails at startup. A green `go build`/`go vet ./desktop/...` is therefore
	// NOT evidence the app runs. See docs/desktop-app.md.
	err := wails.Run(&options.App{
		Title:  "human — workflow board",
		Width:  1280,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		panic(err)
	}
}

// startup stores the lifecycle context and starts the daemon subscription
// bridge. It mirrors the TUI exactly: subscribe once, and on every daemon change
// event emit a "board:changed" event to the frontend, which re-calls Cards().
// There is intentionally no independent polling loop.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.subscribe(ctx)
}

// subscribe opens the daemon subscribe stream and forwards each change as a
// frontend event. daemon.Subscribe returns (channel, cancel, error); on any
// failure (e.g. daemon not yet up) it retries after a short backoff so the
// board recovers without a restart.
func (a *App) subscribe(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		info, err := client.ReadInfo()
		if err != nil {
			a.backoff(ctx)
			continue
		}
		events, cancel, err := client.Subscribe(info.Addr, info.Token)
		if err != nil {
			a.backoff(ctx)
			continue
		}
		a.drain(ctx, events)
		cancel()
		// The stream dropped (daemon restarted or connection lost); loop to
		// re-subscribe after a brief pause.
		a.backoff(ctx)
	}
}

// drain forwards subscribe events to the frontend until the stream closes or the
// app shuts down.
func (a *App) drain(ctx context.Context, events <-chan client.SubscribeEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-events:
			if !ok {
				return
			}
			wailsruntime.EventsEmit(a.ctx, "board:changed")
		}
	}
}

// backoff pauses before a re-subscribe attempt, aborting early if the app is
// shutting down.
func (a *App) backoff(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
	}
}
