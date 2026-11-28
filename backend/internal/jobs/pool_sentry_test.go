package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/google/uuid"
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

// A dead-lettered transactional email is a client who was never told: it used
// to be one Warn line. It is now an error event, one issue per job type.
func TestADeadLetteredOrExpiredJobIsReportedByType(t *testing.T) {
	tr := captureSentry(t)
	p := NewPool(nil, Config{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})

	for _, result := range []string{"dead_lettered", "dead_lettered", "expired", "retried", "done"} {
		job := &Job{ID: uuid.New(), Type: "email.booking_confirmed", Attempts: 5, MaxAttempts: 5}
		p.log(job, result, errors.New("brevo: 500"), nil, time.Now())
	}

	events := tr.sent()
	if len(events) != 3 {
		t.Fatalf("events = %d, want one per dead-lettered or expired job and none for retried or done", len(events))
	}
	if !slices.Equal(events[0].Fingerprint, events[1].Fingerprint) {
		t.Errorf("two dead letters of one type must group: %v vs %v", events[0].Fingerprint, events[1].Fingerprint)
	}
	if slices.Equal(events[0].Fingerprint, events[2].Fingerprint) {
		t.Errorf("an expiry is a different failure from a dead letter; both grouped as %v", events[0].Fingerprint)
	}
	for _, ev := range events {
		if ev.Level != sentry.LevelError || !strings.Contains(ev.Message, "email.booking_confirmed") {
			t.Errorf("event = %q %q, want an error naming the job type", ev.Level, ev.Message)
		}
		if ev.Contexts["log"]["error"] != "brevo: 500" {
			t.Errorf("log context = %v, want the last error", ev.Contexts["log"])
		}
	}
}

// A panicking handler is turned into a retry, which is right for the job and
// silent for everyone else: the stack was thrown away.
func TestAPanickingHandlerIsReportedWithItsStack(t *testing.T) {
	tr := captureSentry(t)
	p := NewPool(nil, Config{JobTimeout: time.Second})

	err := p.run(&Job{Type: "email.reminder"}, func(context.Context, json.RawMessage) error {
		var m map[string]int
		m["x"] = 1
		return nil
	})

	if err == nil {
		t.Fatal("a panic must still become an error so the job is retried")
	}
	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want the panic reported once", len(events))
	}
	ev := events[0]
	if ev.Tags["goroutine"] != "job:email.reminder" {
		t.Errorf("tag goroutine = %q, want the job type", ev.Tags["goroutine"])
	}
	if len(ev.Exception) == 0 || ev.Exception[len(ev.Exception)-1].Stacktrace == nil {
		t.Errorf("exception = %+v, want the panic with a stack", ev.Exception)
	}
}
