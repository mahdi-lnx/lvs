// package watcher implements recursive file system watching
// with configurable ignore patterns and debounced event batching
package watcher

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mahdi-lnx/lvs/internal/filepathutil"
)

// WatcherInitError defines an error that occurs when initilizing a watcher
type WatcherInitError struct {
	cause error
}

func (err *WatcherInitError) Error() string {
	return fmt.Sprintf("failed to init the dir: %v", err.cause)
}

func (err *WatcherInitError) Unwrap() error {
	return err.cause
}

// EventBatch stores the latest filesystem event for each unique file path
// within a debounce window
type EventBatch map[string]fsnotify.Event

// Watcher defines a file system watcher
type Watcher struct {
	// logger is the [slog.Logger] used to log events
	logger *slog.Logger

	// root defines the root dir where the [Watcher] watches
	//
	// It remains unchanged throughout the lifetime of the [Watcher]
	root string

	// recursive specifies whether subdirectories are watched
	recursive bool

	// ignorePatterns contains filePath patterns to ignore
	ignorePatterns []string

	// debounceDuration defines how long the [Watcher] waits after
	// the last matching event before dispatching an event batch
	debounceDuration time.Duration
}

// Watch watches the root directory and, if recursive watching
// is enabled, its non-ignored subdirectories
//
// Events matching any of the requested operations are accumulated into batches,
// retaining only the latest event for each file path. Each batch is delivered
// to listener after the debounce duration has elapsed without further matching events
//
// Watch blocks until the context is canceled or both underlying
// watcher channels are closed
func (w *Watcher) Watch(ctx context.Context, ops fsnotify.Op, listener func(EventBatch)) error {

	fsw, err := fsnotify.NewWatcher()

	if err != nil {
		return err
	}

	defer fsw.Close()

	err = w.registerDir(w.root, fsw)

	if err != nil {
		return &WatcherInitError{cause: err}
	}

	wg := sync.WaitGroup{}

	// Handle events and errors independently so that directory
	// registration does not block error processing.

	wg.Go(func() {
		w.handleErrors(ctx, fsw)
	})

	wg.Go(func() {
		w.handleEvents(ctx, fsw, ops, listener)
	})

	wg.Wait()

	return nil
}

// batchBufferSize defines the max number of pending event batches
// that can be queued before event collection blocks
const batchBufferSize = 17

// handleEvents processes file system events from fsw and registers
// newly created non-ignored directories when recursive watching is enabled
//
// Matching events are accumulated into debounced batches and dispatched
// to listener sequentially through a dedicated goroutine
//
// It blocks until the context is canceled or the events channel is closed
func (w *Watcher) handleEvents(
	ctx context.Context, fsw *fsnotify.Watcher,
	ops fsnotify.Op, listener func(EventBatch),
) {

	timer := time.NewTimer(w.debounceDuration)
	timer.Stop() // prevent the timer from firing when no events have arrived yet
	defer timer.Stop()

	batchedEvents := make(EventBatch)
	batchedEventsCh := make(chan EventBatch, batchBufferSize)

	var wg sync.WaitGroup

	// dispatch batches using a seperate goroutine to prevent slow
	// listeners from blocking the watcher while buffer space is available
	wg.Go(func() {
		for batchedEvents := range batchedEventsCh {
			if ctx.Err() != nil {
				return
			}
			listener(batchedEvents)
		}
	})

	defer func() {
		close(batchedEventsCh)

		wg.Wait()
	}()

	for {
		select {
		case event, ok := <-fsw.Events:
			if !ok || ctx.Err() != nil {
				return
			}

			ignore, err := w.isIgnored(event.Name)

			if err != nil {
				w.logger.Warn(
					"failed to match ignore patterns",
					"path", event.Name,
					"error", err,
				)
				continue
			}

			if ignore {
				continue
			}

			if event.Has(fsnotify.Create) && w.recursive {
				stat, err := os.Stat(event.Name)

				if err != nil {
					if !errors.Is(err, fs.ErrNotExist) {
						w.logger.Warn(
							"failed to inspect created path",
							"path", event.Name,
							"error", err,
						)
					}

					continue

				} else if stat.IsDir() {
					if err := w.registerDir(event.Name, fsw); err != nil {
						w.logger.Warn(
							"failed to watch newly created directory",
							"path", event.Name,
							"error", err,
						)
						continue
					}
				}
			}

			if !event.Has(ops) {
				continue
			}

			batchedEvents[event.Name] = event

			// because a matching event was encountered, we will reset the timer
			// Note that this approach has a potential starvation problem
			// of the prev events

			timer.Reset(w.debounceDuration)

		case <-timer.C:
			select {
			case batchedEventsCh <- batchedEvents:
			case <-ctx.Done():
				return
			}

			batchedEvents = make(EventBatch) // reset state

		case <-ctx.Done():
			return
		}
	}
}

// handleErrors receives and logs errors from fsw until the context
// is canceled or the errors channel is close
func (w *Watcher) handleErrors(ctx context.Context, fsw *fsnotify.Watcher) {
	for {
		select {
		case err, ok := <-fsw.Errors:
			if !ok {
				return
			}
			w.logger.Warn(
				"file system watcher error",
				"root", w.root,
				"error", err,
			)
			if ctx.Err() != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// registerDir registers the given directory with fsw.
//
// # If recursive watching is enabled, it also registers its non-ignored subdirectories
//
// The watcher's original root (i.e, [Watcher.root]) is always registered
func (w *Watcher) registerDir(rootPath string, fsw *fsnotify.Watcher) error {
	if !w.recursive {
		return fsw.Add(rootPath)
	}

	return filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			// we will only watch dirs
			return nil
		}

		if path == w.root {
			// always register [Watcher.root]
			return fsw.Add(path)
		}

		ignoreCurrentDir, err := w.isIgnored(path)

		if err != nil {
			return err
		}

		if ignoreCurrentDir {
			return fs.SkipDir
		}

		return fsw.Add(path)
	})
}

// Root returns the root dir configured for the watcher
func (w *Watcher) Root() string {
	return w.root
}

// isIgnored reports whether absPath matches any of the watcher's
// ignore patterns relative to the watcher's root
func (w *Watcher) isIgnored(absPath string) (bool, error) {
	relPath, err := filepath.Rel(w.root, absPath)

	if err != nil {
		return false, err
	}
	return filepathutil.MatchAnyPath(w.ignorePatterns, relPath)
}

// New creates a new [Watcher]
//
// # The root must be an abs dir path
//
// Ignore patterns must be relative. Patterns without path separators
// match base names at any directory depth, while patterns containing
// path separators are evaluated relative to the watcher's root
func New(
	logger *slog.Logger, root string, recursive bool,
	ignorePatterns []string, debounceDuration time.Duration,
) (*Watcher, error) {

	// we will reject any abs ignore path
	for _, ignorePattern := range ignorePatterns {
		if filepath.IsAbs(ignorePattern) {
			return nil, &WatcherInitError{
				cause: fmt.Errorf("ignore pattern '%s' must be relative", ignorePattern),
			}
		}
	}

	newWatcher := &Watcher{
		logger:           logger,
		recursive:        recursive,
		root:             root,
		ignorePatterns:   slices.Clone(ignorePatterns),
		debounceDuration: debounceDuration,
	}

	return newWatcher, nil
}
