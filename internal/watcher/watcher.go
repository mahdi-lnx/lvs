// package watcher implements lvs's file system watching
package watcher

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mahdi-lnx/lvs/internal/debounce"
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
	// recursively downwards
	root string

	// ignorePaths contains absolute file paths to skip
	ignorePaths []string

	debouncer *debounce.Debouncer
}

// Watch watches [Watcher.root] recursively, ignoring any pattern that matches
// [Watcher.ignorePaths]
//
// # Watch is a blocking function and will auto close once it returns
//
// if the initilization of Watch is successfull, it will only return when ctx is cancelled
// or its deadline is reached
func (w *Watcher) Watch(ctx context.Context, opts fsnotify.Op, listener func(fsnotify.Event)) error {
	//TODO: implement this function

	newW, err := fsnotify.NewWatcher()

	// we will close newW iff ctx has been cancelled/reached its deadline

	if err != nil {
		return err
	}

	err = filepath.WalkDir(w.root, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if !d.IsDir() {
			// we will only watch dirs
			return nil
		}

		// TODO: add a check here to see if the current dir is a match for one of
		// paths in w.ignorePaths
		//
		// return [fs.SkipDir] if true

		return newW.Add(path)
	})

	if err != nil {
		return &WatcherInitError{cause: err}
	}

	doneCh := make(chan any)

	go func() {
	loop:
		for {
			select {
			case err, ok := <-newW.Errors:
				if !ok {
					break loop
				}
				w.logger.Warn(
					"TODO: log something err with the",
					"some-key", err.Error(),
				)
				if ctx.Err() != nil {
					break loop
				}
			case <-ctx.Done():
				break loop
			}
		}
		doneCh <- 0
	}()

	go func() {
	loop:
		for {
			select {
			case event, ok := <-newW.Events:
				if !ok || ctx.Err() != nil {
					break loop
				}

				w.debouncer.Debounce(func() {
					// we will only call the listener
					// if the operation of the event
					// is supported by the opts argument
					// and ctx has not been cancelled/reached its deadline
					if event.Has(opts) && ctx.Err() == nil {
						listener(event)
					}
				})
			case <-ctx.Done():
				break loop
			}
		}
		doneCh <- 0
	}()

	<-ctx.Done()
	newW.Close()

	// wait for the error handling and event handling goroutines to be done
	<-doneCh
	<-doneCh
	close(doneCh)

	return nil
}

// New creates a new [Watcher]
//
// path and ignorePaths could be absoulute/relative file paths
func New(logger *slog.Logger, path string, ignorePaths []string, debounceDuration time.Duration) (*Watcher, error) {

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

	newWatcher := &Watcher{
		logger:      logger,
		root:        absRootPath,
		ignorePaths: ignorePaths,
		debouncer:   debounce.NewDebouncer(debounceDuration),
	}

	return newWatcher, nil
}
