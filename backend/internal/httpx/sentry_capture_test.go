package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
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
	return append([]*sentry.Event(nil), r.events...)
}

// captureSentry binds a recording client to the process hub and returns a
// Responder whose logger runs through the production bridge, so a test sees
// every event a response produces — the explicit capture and any bridged log
// line alike.
func captureSentry(t *testing.T) (*sentryRecorder, *Responder) {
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

	logger := slog.New(sentryx.NewHandler(slog.NewTextHandler(&bytes.Buffer{}, nil), hub))
	return tr, NewResponder(logger)
}

func scoped(t *testing.T, method, target string) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	return sentryx.WithRequestScope(r, "req-42")
}

// A 500 used to be a log line and nothing else: the operator learned about a
// broken endpoint from a client. It is now one event, with the request.
func TestAServerErrorIsCapturedOnceWithTheRequest(t *testing.T) {
	tr, rs := captureSentry(t)

	rs.ServerError(httptest.NewRecorder(), scoped(t, http.MethodPost, "/api/v1/courts"), errors.New("store: timeout"))

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want one: the capture, without its log line bridged as a twin", len(events))
	}
	ev := events[0]
	if ev.Level != sentry.LevelError || len(ev.Exception) == 0 {
		t.Fatalf("event = level %q exceptions %d, want an error with the exception", ev.Level, len(ev.Exception))
	}
	if ev.Exception[len(ev.Exception)-1].Value != "store: timeout" {
		t.Errorf("exception = %q, want the error", ev.Exception[len(ev.Exception)-1].Value)
	}
	if ev.Request == nil || ev.Request.Method != http.MethodPost || ev.Tags["request_id"] != "req-42" {
		t.Errorf("request %+v tags %v, want method, path and request id", ev.Request, ev.Tags)
	}
}

// Expected refusals are answers, not incidents.
func TestExpectedClientErrorsAreNeverCaptured(t *testing.T) {
	tr, rs := captureSentry(t)
	refuser := rs.WithRefusals(nil)

	rs.NotFound(httptest.NewRecorder(), scoped(t, http.MethodGet, "/a"))
	rs.BadRequest(httptest.NewRecorder(), scoped(t, http.MethodGet, "/a"), errors.New("bad"))
	rs.RateLimitExceeded(httptest.NewRecorder(), scoped(t, http.MethodGet, "/a"))
	refuser.Refuse(httptest.NewRecorder(), scoped(t, http.MethodGet, "/a"), Conflict("taken"))
	refuser.Refuse(httptest.NewRecorder(), scoped(t, http.MethodGet, "/a"), NotImplemented("not configured"))

	if n := len(tr.sent()); n != 0 {
		t.Fatalf("events = %d, want none for 4xx and 501", n)
	}
}

// A 502 or 503 refusal (MercadoPago down, checkout unavailable, the realtime
// hub gone) was written with no log line and no event at all.
func TestAServerSideRefusalIsCaptured(t *testing.T) {
	tr, rs := captureSentry(t)
	refuser := rs.WithRefusals(nil)

	w := httptest.NewRecorder()
	refuser.Refuse(w, scoped(t, http.MethodPost, "/api/v1/checkout"), BadGateway("mercadopago_unavailable"))
	refuser.Refuse(httptest.NewRecorder(), scoped(t, http.MethodGet, "/api/v1/stream"), Unavailable(nil))

	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 unchanged", w.Code)
	}
	events := tr.sent()
	if len(events) != 2 {
		t.Fatalf("events = %d, want one per 5xx refusal", len(events))
	}
	if events[0].Level != sentry.LevelError || events[0].Tags["request_id"] != "req-42" {
		t.Errorf("event = level %q tags %v, want an error with the request id", events[0].Level, events[0].Tags)
	}
}

// Every route the mux serves names its pattern to the request's Sentry
// scope, so a 500 on a hold route carries "{token}" rather than the hold
// token from the path.
func TestAServerErrorOnARoutedRequestCarriesThePatternNotThePath(t *testing.T) {
	tr, rs := captureSentry(t)
	const token = "hold-0a1b2c3d4e5f6a7b8c9d"
	mux := NewServeMux(http.NotFoundHandler(), http.NotFoundHandler())
	mux.HandlerFunc(http.MethodPost, "/api/v1/book/holds/{token}/release", func(w http.ResponseWriter, r *http.Request) {
		rs.ServerError(w, r, errors.New("release: store down"))
	})
	h := mux.Build()

	h.ServeHTTP(httptest.NewRecorder(), scoped(t, http.MethodPost, "/api/v1/book/holds/"+token+"/release"))

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	raw, _ := json.Marshal(events[0])
	if strings.Contains(string(raw), token) {
		t.Fatalf("the hold token reached the event: %s", raw)
	}
	if !strings.HasSuffix(events[0].Request.URL, "/api/v1/book/holds/{token}/release") {
		t.Errorf("url = %q, want the route pattern", events[0].Request.URL)
	}
}

// A client that hung up mid-request is not a server fault: logged as a
// warning, never sent.
func TestAServerErrorForAClientThatWentAwayIsNotCaptured(t *testing.T) {
	tr := &sentryRecorder{}
	client, err := sentry.NewClient(sentry.ClientOptions{Transport: tr})
	if err != nil {
		t.Fatalf("sentry.NewClient() = %v", err)
	}
	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })
	var logs bytes.Buffer
	rs := NewResponder(slog.New(sentryx.NewHandler(slog.NewTextHandler(&logs, nil), hub)))

	r := scoped(t, http.MethodGet, "/api/v1/reports")
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	rs.ServerError(httptest.NewRecorder(), r.WithContext(ctx), fmt.Errorf("export: %w", context.Canceled))

	if n := len(tr.sent()); n != 0 {
		t.Fatalf("events = %d, want none for a client that went away", n)
	}
	if !strings.Contains(logs.String(), "level=WARN") {
		t.Errorf("want a warning in the log; got %s", logs.String())
	}
}

// A feature this deployment was never configured for (Google sign-in without
// a client id) answers 503 by design; it is not an incident.
func TestANotConfiguredRefusalIsNotCaptured(t *testing.T) {
	tr, rs := captureSentry(t)
	w := httptest.NewRecorder()

	rs.WithRefusals(nil).Refuse(w, scoped(t, http.MethodPost, "/api/v1/auth/google"), NotConfigured("google sign-in is not configured"))

	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "google sign-in is not configured") {
		t.Fatalf("response = %d %s, want the 503 and its detail unchanged", w.Code, w.Body.String())
	}
	if n := len(tr.sent()); n != 0 {
		t.Fatalf("events = %d, want none for a feature that is simply not configured", n)
	}
}
