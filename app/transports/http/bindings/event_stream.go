package bindings

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type eventWriter struct {
	ctx     context.Context
	w       http.ResponseWriter
	flusher http.Flusher
}

func newEventWriter(ctx context.Context, w http.ResponseWriter) *eventWriter {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, _ := w.(http.Flusher)
	if flusher == nil {
		if inner := unwrapWriter(w); inner != nil {
			flusher, _ = inner.(http.Flusher)
		}
	}

	w.WriteHeader(http.StatusOK)

	return &eventWriter{ctx: ctx, w: w, flusher: flusher}
}

// send reports whether the client is still there to receive more events.
func (e *eventWriter) send(event string, payload any) bool {
	data, err := json.Marshal(payload)
	if err != nil {
		return false
	}
	if event != "" {
		if _, err := fmt.Fprintf(e.w, "event: %s\n", event); err != nil {
			return false
		}
	}
	if _, err := fmt.Fprintf(e.w, "data: %s\n\n", data); err != nil {
		return false
	}
	if e.flusher != nil {
		e.flusher.Flush()
	}
	return e.ctx.Err() == nil
}
