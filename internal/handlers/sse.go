package handlers

import (
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/mahdi-lnx/lvs/internal/broadcaster"
)

// ChangedFiles represents a collection of url paths corresponding to
// files changed within a single debounce window
type ChangedFiles []string

// sseData defines the JSON payload sent to SSE clients
// when a filesystem event occurs
type sseData struct {
	File string `json:"file"`
	Op   string `json:"op"`
}

// writeSseEvent marshals a filesystem event into json,
// writes it to the SSE stream, and flushes the response
//
// It returns an error if any operation goes wrong
func writeSseEvent(
	c *http.ResponseController,
	w http.ResponseWriter, event fsnotify.Event,
) error {
	sseData := sseData{
		File: event.Name,
		Op:   strings.ToLower(event.Op.String()),
	}

	out, err := json.Marshal(sseData)

	if err != nil {
		return fmt.Errorf("marshal sse data: %w", err)
	}

	_, err = fmt.Fprintf(w, "data: %s \n\n", out)

	if err != nil {
		return fmt.Errorf("write sse data: %w", err)
	}

	// flush the internal buffer so that the
	// client can get the data as soon as possible
	err = c.Flush()

	if err != nil {
		return fmt.Errorf("flush sse data: %w", err)
	}

	return nil
}

// NewSSEHandler creates an HTTP handler that streams
// filesystem events to connected clients using SSE
func NewSSEHandler(b *broadcaster.Broadcaster[fsnotify.Event], logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		c := http.NewResponseController(w)

		w.Header().Set("content-type", "text/event-stream") // required for sse
		w.Header().Set("cache-control", "no-cache")         // ensure event streams are revalidated on reconnection
		w.WriteHeader(http.StatusOK)

		ctx := r.Context()

		ch, id := b.Subscribe()
		defer b.Unsubscribe(id)

		childLogger := logger.With("subscriber_id", id)

		// flush the resp headers to establish the sse stream
		// before waiting for filesystem events
		if err := c.Flush(); err != nil {
			childLogger.Error(
				"failed to init the sse data stream",
				"error", err,
			)
			return
		}

		// stream events until the request is cancelled,
		// the subscriber channel is closed, or delivery fails

		for {
			select {
			case event, ok := <-ch:
				// note, this is not technically nessasary as this
				// handler is the only one that calls unsubscribe
				// however, its better to be defensive

				if !ok {
					return
				}

				if err := writeSseEvent(c, w, event); err != nil {
					if ctx.Err() != nil {
						childLogger.Debug(
							"sse client got disconnected",
							"error", err,
						)
					} else {
						childLogger.Warn(
							"failed to send sse event",
							"error", err,
						)
					}
					return
				}

				childLogger.Debug(
					"sse event sent",
					"file", event.Name,
					"op", event.Op.String(),
				)
			case <-ctx.Done():
				return
			}
		}
	})
}
