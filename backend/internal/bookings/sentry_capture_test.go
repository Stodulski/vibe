package bookings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/google/uuid"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

// captureTransport is a sentry.Transport that records every event handed to
// it instead of sending anything over the network. sentry.Client.processEvent
// calls Transport.SendEvent synchronously (no background worker involved),
// so an event recorded here is visible to the test immediately after the
// call to sentry.CaptureMessage returns.
type captureTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (c *captureTransport) Flush(_ time.Duration) bool              { return true }
func (c *captureTransport) FlushWithContext(_ context.Context) bool { return true }
func (c *captureTransport) Configure(_ sentry.ClientOptions)        {}
func (c *captureTransport) Close()                                  {}
func (c *captureTransport) SendEvent(event *sentry.Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, event)
}

func (c *captureTransport) all() []*sentry.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]*sentry.Event(nil), c.events...)
}

func (c *captureTransport) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.events)
}

// messages renders every captured event (renderEvent), so a test can assert
// on what an operator would actually read rather than on a bare count.
func (c *captureTransport) messages() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.events))
	for _, e := range c.events {
		out = append(out, renderEvent(e))
	}
	return out
}

// findMessage returns the first captured message containing needle.
func findMessage(messages []string, needle string) (string, bool) {
	for _, m := range messages {
		if strings.Contains(m, needle) {
			return m, true
		}
	}
	return "", false
}

// withCapturedSentryEvents binds a client backed by captureTransport to the
// current hub for the duration of the test, and restores whatever client was
// bound before (nil in every test today, since nothing else in this suite
// initializes Sentry). It returns the transport so the test can assert on
// what was captured.
func withCapturedSentryEvents(t *testing.T) *captureTransport {
	t.Helper()

	tr := &captureTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{Dsn: "", Transport: tr})
	if err != nil {
		t.Fatalf("building a test sentry client: %v", err)
	}

	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })

	return tr
}

// errStoreUnavailable stands in for the database being unreachable while a
// public route is resolving a token — distinct from data.ErrRecordNotFound,
// which resolveLink maps to 404, not a captured error.
var errStoreUnavailable = errors.New("database unavailable")

// TestAPublicRouteFailureIsReportedWithoutTheCredential is task 12.2
// (design.md Decision 4(b), specs/booking-link-credential's last requirement)
// restated for the 500 capture: a server error on any of the three public
// routes is now reported, because a broken public page is exactly what nobody
// else would notice, but nothing about the booking link credential may reach
// Sentry with it. The link carries the token in its query string (status,
// cancel-info) or the body (cancel).
//
// Each case serializes the whole captured event, which is everything the SDK
// would send apart from what BeforeSend removes in cmd/api, and requires the
// token to be absent from it: the request scope drops every query value
// (sentryx.WithRequestScope, on top of the SDK's own filtering of a "token"
// parameter) and never reads the body, so the credential does not depend on
// the cmd/api scrubber alone.
//
// Mutation: format the token into a capture or a logged error on any of the
// three routes (or into resolveLink's error) — the strings.Contains assertion
// fails.
func TestAPublicRouteFailureIsReportedWithoutTheCredential(t *testing.T) {
	const token = "tok-public-link-7f3a9c2e5b"
	for _, tc := range []struct {
		name string
		call func(f *fixture) *httptest.ResponseRecorder
	}{
		{"status", func(f *fixture) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			f.handler.PublicStatus(w, scopedPublicRequest(t, http.MethodGet, "/?token="+token, ""))
			return w
		}},
		{"cancel-info", func(f *fixture) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			f.handler.PublicCancelInfo(w, scopedPublicRequest(t, http.MethodGet, "/?token="+token, ""))
			return w
		}},
		{"cancel", func(f *fixture) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			f.handler.PublicCancel(w, scopedPublicRequest(t, http.MethodPost, "/", `{"token":"`+token+`"}`))
			return w
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.linkResolver.err = errStoreUnavailable
			tr := withCapturedSentryEvents(t)

			w := tc.call(f)

			if w.Code != http.StatusInternalServerError {
				t.Fatalf("want the forced store failure to surface as 500; got %d (%s)", w.Code, w.Body.String())
			}
			if tr.count() != 1 {
				t.Fatalf("a store failure on this route must be reported exactly once; got %d event(s): %v", tr.count(), tr.messages())
			}
			raw, err := json.Marshal(tr.all()[0])
			if err != nil {
				t.Fatalf("marshal the event: %v", err)
			}
			if strings.Contains(string(raw), token) {
				t.Errorf("the booking link credential reached the Sentry event: %s", raw)
			}
		})
	}
}

// scopedPublicRequest is publicRequest inside a request's Sentry scope, the
// way RecoverPanic hands every request to the routes.
func scopedPublicRequest(t *testing.T, method, target, body string) *http.Request {
	t.Helper()
	return sentryx.WithRequestScope(publicRequest(t, method, target, body), "req-public")
}

// renderEvent is an event as an operator reads it: the title, then its data
// (sentryx.ContextKey) sorted by key.
func renderEvent(e *sentry.Event) string {
	data := e.Contexts["log"]
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{e.Message}
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, data[k]))
	}
	return strings.Join(parts, " ")
}

// MercadoPago refusing the checkout answers 503: one event for that failure,
// not the log line plus the refusal.
func TestACheckoutThatCannotBeCreatedIsOneEvent(t *testing.T) {
	f := newFixture(t)
	complexID, courtID := preparePublicBooking(f)
	f.checkout.err = errCheckoutUnavailable
	tr := withCapturedSentryEvents(t)

	w := httptest.NewRecorder()
	req := scopedPublicRequest(t, http.MethodPost, "/", publicBookBody(complexID, courtID, 90))
	f.handler.PublicBook(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503; got %d (%s)", w.Code, w.Body.String())
	}
	if tr.count() != 1 {
		t.Fatalf("want one event for the refused checkout; got %d: %v", tr.count(), tr.messages())
	}
}

// A refund owed by hand is alerted where it is decided (payments,
// MANUAL REFUND OWED); the cancel path's own line about the same refund is not
// a second event.
func TestARefundOwedByHandIsNotReportedAgainByTheCancel(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	booking := futureBooking(complexID)
	f.store.booking = booking
	f.linkResolver.booking = booking
	f.complexes.complex = &complexstore.Complex{ID: complexID, Name: "Vibe", CancellationHours: 24}
	f.clients.client = &clientstore.Client{ID: booking.ClientID}
	f.courts.court = &courtstore.Court{ID: booking.CourtID, Name: "Court 1"}
	f.refunds.outcome = paymentstore.RefundOutcome{
		Result: paymentstore.RefundManual, AmountCentavos: 150_000, Reason: "paid in cash",
	}
	tr := withCapturedSentryEvents(t)

	w := httptest.NewRecorder()
	f.handler.Cancel(w, ownerRequest(t, http.MethodPost, "/", complexID,
		map[string]string{"bookingID": booking.ID.String()}, `{}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d", w.Code)
	}
	if tr.count() != 0 {
		t.Fatalf("the refund was alerted by payments; the cancel sent %v", tr.messages())
	}
}
