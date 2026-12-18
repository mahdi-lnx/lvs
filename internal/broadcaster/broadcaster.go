// package broadcaster implements a broadcaster
package broadcaster

import (
	"errors"
	"slices"
	"sync"
)

// Broadcaster defines a broadcaster that broadcasts
// data to a bunch of clients
type Broadcaster[T any] struct {
	clients []chan<- T
	mx      *sync.Mutex
}

// Subscribe subscribes to the [Broadcaster]
//
// It is safe to call Subscribe from multiple goroutines
func (b *Broadcaster[T]) Subscribe() (<-chan T, int) {
	ch := make(chan T)
	b.mx.Lock()
	defer b.mx.Unlock()

	// critcal section
	b.clients = append(b.clients, ch)

	return ch, len(b.clients) - 1
}

// Unsubscribe un-subscribes from the [Broadcaster]
//
// It is safe to call Unsubscribe from multiple goroutines
func (b *Broadcaster[T]) Unsubscribe(i int) error {

	b.mx.Lock()
	defer b.mx.Unlock()

	// critical section

	if i < 0 || i >= len(b.clients) {
		return errors.New("invalid index")
	}

	// get the channel an close it
	ch := b.clients[i]
	close(ch)

	// remove that channel from the targets
	b.clients = slices.Delete(b.clients, i, i+1)

	return nil
}

// Broadcast broadcasts the data to [Broadcaster.clients]
//
// It is safe to call Broadcast from multiple goroutines
func (b *Broadcaster[T]) Broadcast(data T) {

	wg := sync.WaitGroup{} // create a separte wg each time this method is called

	b.mx.Lock()
	defer b.mx.Unlock()

	// critical section

	for _, ch := range b.clients {
		wg.Go(func() {
			ch <- data
		})
	}

	wg.Wait()
}

// NewBroadcaster creates a new [Broadcaster]
func NewBroadcaster[T any]() *Broadcaster[T] {
	return &Broadcaster[T]{
		mx: &sync.Mutex{},
	}
}
