package middleware

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/getsentry/sentry-go"
	"github.com/redis/go-redis/v9"

	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

type idemTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (c *idemTransport) Flush(_ time.Duration) bool              { return true }
func (c *idemTransport) FlushWithContext(_ context.Context) bool { return true }
func (c *idemTransport) Configure(_ sentry.ClientOptions)        {}
func (c *idemTransport) Close()                                  {}
func (c *idemTransport) SendEvent(e *sentry.Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, e)
}

// The idempotency store being down is a side failure: the request carries on.
// If the request then fails with a 500 of its own, that 500 must still reach
// Sentry. Logging the side failure through the Responder used to claim the
// request, so the real failure sent nothing.
func TestAnIdempotencyOutageDoesNotHideTheRequestsOwn500(t *testing.T) {
	tr := &idemTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{Transport: tr})
	if err != nil {
		t.Fatalf("sentry.NewClient() = %v", err)
	}
	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = rdb.Close() })
	mr.Close()

	logger := slog.New(sentryx.NewHandler(slog.NewTextHandler(io.Discard, nil), hub))
	respond := httpx.NewResponder(logger)
	failing := func(w http.ResponseWriter, r *http.Request) {
		respond.ServerError(w, r, errors.New("insert booking: deadlock"))
	}
	guarded := NewIdempotency(rdb, "test", respond).Guard("idem-outage-test")(failing)

	r := sentryx.WithRequestScope(book(t, "9d1d1f4e-0a0a-4a4a-8b8b-0000000000aa", `{"slot":"11:00"}`), "req-idem")
	w := httptest.NewRecorder()
	guarded(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if len(tr.events) != 2 {
		t.Fatalf("events = %d, want the store outage and the request's own 500", len(tr.events))
	}
}
