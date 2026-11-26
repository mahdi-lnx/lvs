// package watcher implements lvs's file system watching
package watcher

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// Watcher defines a file system watcher
type Watcher struct {
	// logger is the [slog.Logger] used to log events
	logger *slog.Logger

	// root defines the root dir where the [Watcher] watches
	// recursively downwards
	root string
}

func (w *Watcher) Watch(ctx context.Context) error {
	//TODO: implement this function
	w, err := fsnotify.NewWatcher()

	return nil
}

// New creates a new [Watcher]
func New(logger *slog.Logger, path string) (*Watcher, error) {

	absPath, err := filepath.Abs(path)

	if err != nil {
		return nil, fmt.Errorf("failed to resolve watch path: %w", err)
	}

	stat, err := os.Stat(absPath)

	if err != nil {
		return nil, fmt.Errorf("failed to resolve watch path: %w", err)
	}

	root := absPath

	if !stat.IsDir() {
		root = filepath.Dir(root)
	}

	newWatcher := &Watcher{
		logger: logger,
		root:   root,
	}

	return newWatcher, nil
}
