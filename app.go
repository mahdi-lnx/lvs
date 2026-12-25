package main

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/mahdi-lnx/lvs/internal/middlewares"
	"github.com/mahdi-lnx/lvs/internal/watcher"
)

const (
	// shutdownTimeout defines the max time allowed for graceful server shutdown
	shutdownTimeout = time.Second * 7 // TODO: we may want to enable the user to config this

	// broadcastTimeout defines the config for [broadcaster.Broadcaster.timeout]
	broadcastTimeout = time.Millisecond * 100

	// broadcastTimeout defines the config for [broadcaster.Broadcaster.buffSize]
	subscriberBuffSize = 7
)

// newServer creates an HTTP server configured with the
// static file and SSE handlers
func newServer(
	ctx context.Context, config cli.Config,
	b *broadcaster.Broadcaster[handlers.ChangedFiles],
	root *os.Root, logger *slog.Logger,
) *http.Server {

	mux := http.NewServeMux()

	mux.Handle(
		"GET /",
		middlewares.NewRequestLogger(logger)(
			handlers.NewStaticHandler(root),
		),
	)
	mux.Handle("GET /_lvs/sse", handlers.NewSSEHandler(b, logger))

	return &http.Server{
		Addr: net.JoinHostPort(
			config.Addr,
			strconv.Itoa(config.Port),
		),
		Handler: mux,

		// propagate application cancellation to all HTTP request
		// contexts, allowing long-lived sse connections to terminate
		// via shutdown
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
	}
}

// shutdownServer attempts to gracefully shut down the server,
// forcibly closing remaining connections if necessary
func shutdownServer(server *http.Server, logger *slog.Logger) {

	logger.Info(
		"shutting down server",
	)

	// use an independent context because the application context
	// has already been cancelled when shutdown begins
	ctx, cancelCtx := context.WithTimeout(
		context.Background(),
		shutdownTimeout,
	)

	defer cancelCtx()

	if err := server.Shutdown(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn(
				"graceful shutdown timed out, closing remaining connections",
			)
		} else {
			logger.Warn(
				"graceful shutdown failed",
				"error", err,
			)
		}

		// force all connections to close
		if err := server.Close(); err != nil {
			logger.Error(
				"failed to forcefully close the server",
				"error", err,
			)
		}
	}
}

// extractChangedFiles extracts the changed file paths from an event batch
// and converts them to URL paths relative to root.
//
// Paths that cannot be converted are logged and skipped
func extractChangedFiles(
	batchedEvents watcher.EventBatch,
	root string,
	logger *slog.Logger,
) handlers.ChangedFiles {
	changedFiles := make(handlers.ChangedFiles, 0, len(batchedEvents))

	for filepath := range batchedEvents {
		// change a file system path to a url path

		urlPath, err := filepathutil.FsPathToUrlPath(root, filepath)

		if err != nil {
			logger.Warn(
				"failed to convert filesystem path to url path",
				"file", filepath,
				"error", err,
			)
			continue
		}
		changedFiles = append(changedFiles, urlPath)
	}

	return changedFiles
}

// watchAndBroadcast watches for filesystem changes,
// converts each debounced event batch into URL paths,
// and broadcasts the resulting collection to subscribers
//
// It returns an error if the filesystem watcher fails
func watchAndBroadcast(
	ctx context.Context, w *watcher.Watcher,
	b *broadcaster.Broadcaster[handlers.ChangedFiles],
	logger *slog.Logger,
) error {

	ops := fsnotify.Write | fsnotify.Create | fsnotify.Remove | fsnotify.Rename // operations to watch for

	err := w.Watch(ctx, ops, func(batchedEvents watcher.EventBatch) {

		changedFiles := extractChangedFiles(batchedEvents, w.Root(), logger)

		if len(changedFiles) == 0 {
			return
		}

		failedIds := b.Broadcast(changedFiles)

		if len(failedIds) > 0 {
			logger.Warn(
				"broadcast delivery timed out",
				"files", changedFiles,
				"subscriber_ids", failedIds,
			)
		}
	})

	if err != nil {
		return fmt.Errorf("failed to watch filesystem: %w", err)
	}

	return nil
}

// run initializes application dependencies and manages
// the lifecycle of the HTTP server and filesystem watcher
func run(ctx context.Context, config cli.Config, logger *slog.Logger) error {

	childCtx, cancelChildCtx := context.WithCancel(ctx)

	defer cancelChildCtx()

	absRootPath, err := filepathutil.ResolveRootDir(config.Watch)

	if err != nil {
		return fmt.Errorf("failed to resolve root dir: %w", err)
	}

	config.Watch = absRootPath

	// restrict static file access to the resolved root directory
	root, err := os.OpenRoot(config.Watch)

	if err != nil {
		return fmt.Errorf("failed to open root dir '%s': %w", config.Watch, err)
	}

	defer root.Close()

	w, err := watcher.New(logger, config.Watch, config.Recursive, config.Ignore, config.ReloadDelay)

	if err != nil {
		return fmt.Errorf("failed to create a new watcher: %w", err)
	}

	b := broadcaster.New[handlers.ChangedFiles](broadcastTimeout, subscriberBuffSize)

	server := newServer(childCtx, config, b, root, logger)

	// we init the listener ourselves because
	// we need to know which port the os assigns if the user specified port 0
	ln, err := net.Listen("tcp", server.Addr)

	if err != nil {
		return fmt.Errorf("failed to listen on %q: %w", server.Addr, err)
	}

	var wg sync.WaitGroup

	var watchErr error

	wg.Go(func() {
		// start app shutdown when the watcher terminates.
		// This is to gaurd againts cases such as when the watcher
		// encounters an err but the childContext has not been cancelled

		defer cancelChildCtx()

		watchErr = watchAndBroadcast(childCtx, w, b, logger)
	})

	wg.Go(func() {
		<-childCtx.Done()

		shutdownServer(server, logger)
	})

	logger.Info(
		"starting server",
		"addr", ln.Addr().String(),
		"watching", absRootPath,
		"recursive", config.Recursive,
		"reload_delay_seconds", config.ReloadDelay.Seconds(),
	)

	err = server.Serve(ln)

	// stop background operations even if the server
	// terminates unexpectedly
	cancelChildCtx()

	wg.Wait()

	logger.Info(
		"server shutdown",
	)

	if !errors.Is(err, http.ErrServerClosed) {
		err = fmt.Errorf("failed to start the server: %w", err)
	} else {
		err = nil
	}

	return errors.Join(watchErr, err)
}
