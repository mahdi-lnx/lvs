package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mahdi-lnx/lvs/internal/broadcaster"
	"github.com/mahdi-lnx/lvs/internal/cli"
	"github.com/mahdi-lnx/lvs/internal/handlers"
	"github.com/mahdi-lnx/lvs/internal/watcher"
)

func newServer(
	ctx context.Context, config cli.Config,
	b *broadcaster.Broadcaster[fsnotify.Event],
	logger *slog.Logger,
) (*http.Server, error) {
	//TODO: finish this function

	mux := http.NewServeMux()

	mux.Handle("GET /", handlers.NewStaticHandler(nil)) //TODO: pass the correct root
	mux.Handle("GET /_lvs/sse", handlers.NewSSEHandler(b, logger))

	server := http.Server{
		Addr: net.JoinHostPort(
			config.Addr,
			strconv.Itoa(config.Port),
		),
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
	}

	return &server, nil
}

func run(ctx context.Context, config cli.Config, logger *slog.Logger) error {
	//TODO: completet this function

	w, err := watcher.New(logger, config.Watch, config.Recursive, config.Ignore, config.ReloadDelay)

	if err != nil {
		return err
	}

	b := broadcaster.New[fsnotify.Event](time.Millisecond*100, 7)

	ops := fsnotify.Write | fsnotify.Create | fsnotify.Remove | fsnotify.Rename // operations to watch for

	var wg sync.WaitGroup

	wg.Go(func() {
		w.Watch(ctx, ops, func(event fsnotify.Event) {
			failedIds := b.Broadcast(event)

			if failedIds != nil {
				//TODO: log the failed ids
			}
		})
	})

	server, err := newServer(ctx, config, b, logger)

	if err != nil {
		return err
	}

	server.ListenAndServe()

	wg.Wait()

	return nil
}
