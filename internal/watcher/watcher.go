// package watcher implements recursive file system watching
// with configurable ignore patterns and event debouncing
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
	"github.com/mahdi-lnx/lvs/internal/debounce"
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

// Watcher defines a file system watcher
type Watcher struct {
	// logger is the [slog.Logger] used to log events
	logger *slog.Logger

	// root defines the root dir where the [Watcher] watches
	root string

	// recursive specifies whether subdirectories are watched
	recursive bool

	// ignorePatterns contains filePath patterns to ignore
	ignorePatterns []string

	// debounceDuration is the duration passed to [debounce.Debouncer] internally by [Watcher.Watch]
	debounceDuration time.Duration
}

// Watch watches the root directory and, if recursive watching
// is enabled, its non-ignored subdirectories
//
// Events matching any of the requested operations are debounced
// before being passed to listener
//
// Watch blocks until the context is canceled or both underlying
// watcher channels are closed
func (w *Watcher) Watch(ctx context.Context, ops fsnotify.Op, listener func(fsnotify.Event)) error {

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

// handleEvents processes file system events from fsw and registers
// newly created non-ignored directories when recursive watching is enabled
//
// # Matching events are debounced before being passed to listener
//
// It blocks until the context is canceled or the events channel is closed
func (w *Watcher) handleEvents(
	ctx context.Context, fsw *fsnotify.Watcher,
	ops fsnotify.Op, listener func(fsnotify.Event),
) {
	debouncer := debounce.NewDebouncer(w.debounceDuration)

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

			debouncer.Debounce(func() {
				if ctx.Err() == nil {
					listener(event)
				}
			})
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
// The path may be absolute or relative. If it refers to a file,
// its parent directory is used as the watcher's root
//
// Ignore patterns must be relative. Patterns without path separators
// match base names at any directory depth, while patterns containing
// path separators are evaluated relative to the watcher's root
func New(
	logger *slog.Logger, path string, recursive bool,
	ignorePatterns []string, debounceDuration time.Duration,
) (*Watcher, error) {

	absRootPath, err := filepath.Abs(path)

	if err != nil {
		return nil, &WatcherInitError{
			cause: fmt.Errorf("failed to resolve watch path: %w", err),
		}
	}

	stat, err := os.Stat(absRootPath)

	if err != nil {
		return nil, &WatcherInitError{
			cause: fmt.Errorf("failed to resolve watch path: %w", err),
		}
	}

	if !stat.IsDir() {
		absRootPath = filepath.Dir(absRootPath)
	}

	// we will reject any abs path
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
		root:             absRootPath,
		ignorePatterns:   slices.Clone(ignorePatterns),
		debounceDuration: debounceDuration,
	}

	return newWatcher, nil
}
