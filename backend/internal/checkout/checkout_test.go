package checkout

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
)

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

// A seller credential that no longer decrypts refuses every checkout for that
// venue until someone re-keys it, so it must reach Sentry as an error grouped
// by the kind of failure. With the complex id inside the title, every venue
// opened its own info-level issue.
func TestAnUnreadableSellerTokenIsReportedAsOneGroupedError(t *testing.T) {
	tr := &captureTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{Transport: tr})
	if err != nil {
		t.Fatalf("building a test sentry client: %v", err)
	}
	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })

	complexID := uuid.New()
	var logs bytes.Buffer
	_, err = Seller(t.Context(), slog.New(slog.NewTextHandler(&logs, nil)), complexstore.NewComplexWithUnreadableCredentialForTest(complexID))

	if !errors.Is(err, ErrNotConnected) {
		t.Fatalf("an unreadable credential must refuse the checkout; got %v", err)
	}
	if len(tr.events) != 1 {
		t.Fatalf("want exactly one Sentry event; got %d", len(tr.events))
	}
	ev := tr.events[0]
	if ev.Level != sentry.LevelError {
		t.Errorf("the event must be an error so it is not lost among info messages; got level %q", ev.Level)
	}
	if strings.Contains(ev.Message, complexID.String()) {
		t.Errorf("the title must not carry the complex id, or every venue gets its own issue; got %q", ev.Message)
	}
	if !strings.Contains(ev.Message, "SELLER TOKEN UNREADABLE") {
		t.Errorf("the title must name the failure; got %q", ev.Message)
	}
	// The line goes to the application's logger (with its service, env and
	// version attributes), not to slog.Default.
	if !strings.Contains(logs.String(), "seller token unreadable") || !strings.Contains(logs.String(), complexID.String()) {
		t.Errorf("the refusal must be logged on the logger the caller handed in; got %q", logs.String())
	}
}
