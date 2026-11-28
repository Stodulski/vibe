package places

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/stodulski/vibe-server/internal/platform/sentryx"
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

// The geocoder's own quota (429) and a place id the caller made up (404) are
// expected answers, not incidents; a failing upstream (502) is reported once.
func TestOnlyAFailingUpstreamIsReported(t *testing.T) {
	tests := []struct {
		name         string
		upstreamCode int
		upstreamBody string
		wantEvents   int
	}{
		{"quota", http.StatusTooManyRequests, `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`, 0},
		{"unknown place", http.StatusNotFound, `{"error":{"code":404,"status":"NOT_FOUND"}}`, 0},
		{"outage", http.StatusServiceUnavailable, `{"error":{"code":503,"status":"UNAVAILABLE"}}`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &sentryRecorder{}
			client, err := sentry.NewClient(sentry.ClientOptions{Transport: tr})
			if err != nil {
				t.Fatalf("sentry.NewClient() = %v", err)
			}
			hub := sentry.CurrentHub()
			previous := hub.Client()
			hub.BindClient(client)
			t.Cleanup(func() { hub.BindClient(previous) })

			h, _ := newTestHandler(t, func(w http.ResponseWriter, _ capturedRequest) {
				w.WriteHeader(tt.upstreamCode)
				_, _ = w.Write([]byte(tt.upstreamBody))
			})
			r := sentryx.WithRequestScope(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?place_id=abc", nil), "req-places")
			h.Details(httptest.NewRecorder(), r)

			if got := len(tr.sent()); got != tt.wantEvents {
				t.Fatalf("events = %d, want %d", got, tt.wantEvents)
			}
		})
	}
}
