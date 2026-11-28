package debounce

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestDebounce(t *testing.T) {
	t.Run("debounce callback after the specified delay", func(t *testing.T) {

		synctest.Test(t, func(t *testing.T) {

			duration := time.Second

			debouncer := NewDebouncer(duration)

			var (
				startTime  = time.Now()
				finishTime time.Time
			)

			debouncer.Debounce(func() {
				finishTime = time.Now()
			})

			// let go advance the fake time by duration amount
			// when time.Sleep returns, time stops
			time.Sleep(duration)

			// block until the goroutine that the debounced function will run in returns
			synctest.Wait()

			if finishTime.IsZero() {
				t.Fatal("expected the debounced function to be called")
			}

			// we dont need a time tollerance epsilon here for the this check because time is diterminstic
			if elapsedTime := finishTime.Sub(startTime); elapsedTime != duration {
				t.Fatalf("expected the debounced function to be called after %v", duration)
			}
		})
	})

	t.Run("cancel prev callbacks", func(t *testing.T) {
		//TODO: finish this function
	})

	t.Run("safe concurrent use", func(t *testing.T) {
		//TODO: finish this function
	})
}
