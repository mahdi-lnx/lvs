// package debounce provides debouncing functionallity
//
// # This package is currently unused by lvs and is retained for potential future use. It may be removed in a future release
package debounce

import (
	"sync"
	"time"
)

// Debouncer defines a type capable of debouncing
type Debouncer struct {
	duration time.Duration
	mutex    sync.Mutex
	timer    *time.Timer
}

// Debounce debounces a function
//
// Debounce is safe for concurrent use
func (d *Debouncer) Debounce(fn func()) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}

	d.timer = time.AfterFunc(d.duration, fn)
}

// NewDebouncer creates a new [debouncer]
func NewDebouncer(duration time.Duration) *Debouncer {
	return &Debouncer{
		duration: duration,
	}
}
