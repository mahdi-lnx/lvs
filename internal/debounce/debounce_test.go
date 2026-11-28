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

			synctest.Sleep(duration)

			if finishTime.IsZero() {
				t.Fatal("expected the debounced function to be called")
			}

			// we dont need a time tollerance epsilon here for the this check because time is diterminstic
			if elapsedTime := finishTime.Sub(startTime); elapsedTime != duration {
				t.Fatalf(
					"expected the debounced function to be called after %v, got %v",
					duration, elapsedTime,
				)
			}
		})
	})

	t.Run("cancel prev callbacks", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {

			duration := time.Second
			diff := time.Millisecond * 5
			var count int

			debouncer := NewDebouncer(duration)

			var (
				startTime  time.Time
				finishTime time.Time
			)

			for i := range 3 {
				debouncer.Debounce(func() {
					finishTime = time.Now()
					count += 1
				})

				if i == 2 {
					startTime = time.Now()
					synctest.Sleep(duration)
					continue
				}
				synctest.Sleep(duration - diff)
			}

			if finishTime.IsZero() {
				t.Fatal("expected the debounced function to be called")
			}

			// we dont need a time tollerance epsilon here for the this check because time is diterminstic
			if elapsedTime := finishTime.Sub(startTime); elapsedTime != duration {
				t.Fatalf(
					"expected the debounced function to be called after %v, got %v",
					duration, elapsedTime,
				)
			}

			if count != 1 {
				t.Fatalf(
					"expected %d functions to be envoked, got %d",
					1, count,
				)
			}
		})
	})

	t.Run("safe concurrent use", func(t *testing.T) {
		//TODO: finish this function
	})
}
