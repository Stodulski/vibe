package scheduler

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

type sentryRecorder struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (r *sentryRecorder) Flush(time.Duration) bool              { return true }
func (r *sentryRecorder) FlushWithContext(context.Context) bool { return true }
func (r *sentryRecorder) Configure(sentry.ClientOptions)        {}
func (r *sentryRecorder) Close()                                {}
func (r *sentryRecorder) SendEvent(e *sentry.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *sentryRecorder) sent() []*sentry.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events)
}

func captureSentry(t *testing.T) *sentryRecorder {
	t.Helper()
	tr := &sentryRecorder{}
	client, err := sentry.NewClient(sentry.ClientOptions{Transport: tr})
	if err != nil {
		t.Fatalf("sentry.NewClient() = %v", err)
	}
	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })
	return tr
}

// assertPanicReported checks that exactly one fatal event with a stack was
// sent for the panic, tagged with the goroutine's name.
func assertPanicReported(t *testing.T, tr *sentryRecorder, goroutine string) {
	t.Helper()
	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want the panic reported once", len(events))
	}
	ev := events[0]
	if ev.Tags["goroutine"] != goroutine {
		t.Errorf("tag goroutine = %q, want %q", ev.Tags["goroutine"], goroutine)
	}
	if ev.Level != sentry.LevelFatal || len(ev.Exception) == 0 || ev.Exception[len(ev.Exception)-1].Stacktrace == nil {
		t.Errorf("event = level %q exceptions %+v, want a fatal panic with a stack", ev.Level, ev.Exception)
	}
}

// A panicking job cost one run and a log line nobody was paged on.
func TestAPanickingJobIsReportedWithItsStackAndName(t *testing.T) {
	tr := captureSentry(t)
	s := New(&stubLocks{}, slog.New(slog.NewTextHandler(io.Discard, nil)), func(fn func()) { fn() })
	s.jitter = func(time.Duration) time.Duration { return 0 }

	s.once(context.Background(), Job{Name: "retry_refunds", Run: func(context.Context) { panic("boom") }})

	assertPanicReported(t, tr, "cron:retry_refunds")
}
