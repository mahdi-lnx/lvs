package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mahdi-lnx/lvs/internal/broadcaster"
	"github.com/mahdi-lnx/lvs/internal/cli"
	"github.com/mahdi-lnx/lvs/internal/filepathutil"
	"github.com/mahdi-lnx/lvs/internal/handlers"
	"github.com/mahdi-lnx/lvs/internal/watcher"
)

func newServer(
	ctx context.Context, config cli.Config,
	b *broadcaster.Broadcaster[fsnotify.Event],
	root *os.Root, logger *slog.Logger,
) (*http.Server, error) {
	//TODO: finish this function

	mux := http.NewServeMux()

	mux.Handle("GET /", handlers.NewStaticHandler(root))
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

	absRootPath, err := filepathutil.ResolveRootDir(config.Watch)

	if err != nil {
		return err
	}

	config.Watch = absRootPath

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

	root, err := os.OpenRoot(config.Watch)

	if err != nil {
		return err
	}

	defer root.Close()

	server, err := newServer(ctx, config, b, root, logger)

	if err != nil {
		return err
	}

	server.ListenAndServe()

	wg.Wait()

	return nil
}
