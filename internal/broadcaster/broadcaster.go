// package broadcaster implements a generic, concurrency-safe
// mechanism for broadcasting data to multiple subscribers
package broadcaster

import (
	"fmt"
	"sync"
	"time"
)

// Broadcaster distributes data to multiple subscribers
//
// It is safe for concurrent use
type Broadcaster[T any] struct {
	// subscribers maps subscriber ids to their channels
	subscribers map[int]chan<- T

	// nextId defines the id assigned to the next subscriber
	nextId int

	// timeout is the max duration a delivery attempt
	// waits for a subscriber's channel to become available
	timeout time.Duration

	// mx defines a mutex used for implementing safe concurrent operations
	mx *sync.Mutex

	// buffSize is the capacity of each subscriber's channel
	buffSize int
}

// Subscribe registers a new subscriber and returns a
// receive-only channel along with its unique subscriber id
//
// It is safe to call Subscribe from multiple goroutines
func (b *Broadcaster[T]) Subscribe() (<-chan T, int) {
	ch := make(chan T, b.buffSize)
	b.mx.Lock()
	defer b.mx.Unlock()

	// critcal section

	curId := b.nextId

	b.subscribers[curId] = ch

	b.nextId++

	return ch, curId
}

// Unsubscribe removes the subscriber with the given id
// and closes its channel
//
// # It returns an error if the subscriber does not exist
//
// It is safe to call Unsubscribe from multiple goroutines
func (b *Broadcaster[T]) Unsubscribe(id int) error {

	b.mx.Lock()
	defer b.mx.Unlock()

	// critical section

	ch, ok := b.subscribers[id]

	if !ok {
		return fmt.Errorf("Subscriber with id '%d' does not exist", id)
	}

	close(ch)

	delete(b.subscribers, id)

	return nil
}

// Broadcast attempts to deliver data to all registered subscribers
//
// If a subscriber's channel remains unavailable until the
// configured timeout expires, the data is dropped for that subscriber
//
// # It returns the ids of subscribers whose deliveries timed out
//
// It is safe to call Broadcast from multiple goroutines
func (b *Broadcaster[T]) Broadcast(data T) []int {

	var wg sync.WaitGroup

	b.mx.Lock()
	defer b.mx.Unlock()

	var failedIds []int
	failedIdsCh := make(chan int, 7)

	// critical section

	for id, ch := range b.subscribers {
		wg.Go(func() {
			// we will try to send the data
			// if the subscriber is busy, we will
			// wait for [Broadcaster.timeout] duration
			// and drop the data after that timeout has passed

			// note that we will deliver data to subscribers
			// concurrently so that a slow subscriber does
			// not delay delivery to other subscribers in
			// the current broadcast

			select {
			case ch <- data:
			case <-time.After(b.timeout):
				failedIdsCh <- id
			}
		})
	}

	go func() {
		wg.Wait()
		close(failedIdsCh)
	}()

	for id := range failedIdsCh {
		failedIds = append(failedIds, id)
	}

	return failedIds
}

// NewBroadcaster creates a new [Broadcaster] with the
// specified delivery timeout and subscriber buffer capacity
//
// The buffer size must not be negative
func NewBroadcaster[T any](timeout time.Duration, buffSize int) *Broadcaster[T] {
	return &Broadcaster[T]{
		subscribers: map[int]chan<- T{},
		mx:          &sync.Mutex{},
		buffSize:    buffSize,
		timeout:     timeout,
	}
}
