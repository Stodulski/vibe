package sentryx

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/getsentry/sentry-go"
)

// handler is the slog bridge: every record at error level or above becomes
// one Sentry error event, and every record, sent or not, reaches the inner
// handler unchanged.
type handler struct {
	inner    slog.Handler
	fallback *sentry.Hub
	attrs    []field
	group    string
}

// NewHandler wraps inner so that error records are also reported. A record
// logged with a request's context goes out on that request's hub; any other
// goes out on fallback (sentry.CurrentHub in the process). A hub with no
// client sends nothing.
//
// The event is grouped by the record's message, which call sites keep
// constant: the ids are attributes, and attributes become extra data.
func NewHandler(inner slog.Handler, fallback *sentry.Hub) slog.Handler {
	return handler{inner: inner, fallback: fallback}
}

func (h handler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelError || h.inner.Enabled(ctx, level)
}

func (h handler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError && !isReported(ctx) {
		h.send(ctx, r)
	}
	if !h.inner.Enabled(ctx, r.Level) {
		return nil
	}
	if err := h.inner.Handle(ctx, r); err != nil {
		return fmt.Errorf("sentry log bridge: %w", err)
	}
	return nil
}

func (h handler) send(ctx context.Context, r slog.Record) {
	if recordAlreadyReported(r) {
		return
	}
	hub := h.fallback
	if scopeFrom(ctx) != nil || (ctx != nil && sentry.GetHubFromContext(ctx) != nil) {
		hub = Hub(ctx)
	}
	if hub == nil || hub.Client() == nil {
		return
	}
	// One event per message per window: an outage writes the same line for
	// every request. The first goes out, and the next one after the window
	// carries how many were held back.
	suppressed, ok := throttleFor(hub.Client()).allow("log|" + r.Message)
	if !ok {
		return
	}

	fields := make([]field, 0, len(h.attrs)+r.NumAttrs()+1)
	fields = append(fields, h.attrs...)
	r.Attrs(func(a slog.Attr) bool {
		fields = append(fields, flatten(h.group, []slog.Attr{a})...)
		return true
	})
	if suppressed > 0 {
		fields = append(fields, field{key: "suppressed", value: strconv.Itoa(suppressed)})
	}
	ev := newRecordEvent(r.Message, fields)

	if hub != h.fallback {
		capture(ctx, ev)
		return
	}
	hub.CaptureEvent(ev)
}

// recordAlreadyReported reports whether any error attribute of r carries the
// AlreadyReported mark.
func recordAlreadyReported(r slog.Record) bool {
	found := false
	r.Attrs(func(a slog.Attr) bool {
		if a.Value.Kind() == slog.KindAny {
			if err, ok := a.Value.Any().(error); ok && wasReported(err) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func (h handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := h
	next.inner = h.inner.WithAttrs(attrs)
	next.attrs = append(append([]field(nil), h.attrs...), flatten(h.group, attrs)...)
	return next
}

func (h handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	next := h
	next.inner = h.inner.WithGroup(name)
	if h.group == "" {
		next.group = name
	} else {
		next.group = h.group + "." + name
	}
	return next
}
