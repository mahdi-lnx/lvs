// debounce provides debouncing functionallity
package debounce

import (
	"sync"
	"time"
)

// Debouncer defines a type capable of debouncing
type debouncer struct {
	duration time.Duration
	mutex    sync.Mutex
	timer    *time.Timer
}

// Debounce debounces a function
//
// Debounce is safe for concurrent use
func (d *debouncer) Debounce(fn func()) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}

	d.timer = time.AfterFunc(d.duration, fn)
}

// NewDebouncer creates a new [debouncer]
func NewDebouncer(duration time.Duration) *debouncer {
	return &debouncer{
		duration: duration,
	}
}
