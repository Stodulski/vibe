package complexes

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/mpcred"
)

func (w *refreshWorld) venue(t *testing.T) *complexstore.Complex {
	t.Helper()
	c, err := w.store.GetByID(t.Context(), w.id)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Checkout only asks for a refresh after a 401, so a refused grant there means
// both tokens are dead: the venue stops being connected and keeps its
// credentials, which the webhook of an earlier checkout still needs.
func TestARefusedGrantAtCheckoutEndsTheConnection(t *testing.T) {
	w := newRefreshWorld(t)
	future := time.Now().Add(100 * 24 * time.Hour)
	w.store.expiresAt = &future
	w.mercado.err = invalidGrant

	if _, err := w.f.service.RefreshMPCredentials(t.Context(), w.id, "access-0"); err == nil {
		t.Fatal("want the refusal reported")
	}

	if c := w.venue(t); !c.MPReconnectRequired() || c.MPConnected() {
		t.Errorf("reconnect required = %v, connected = %v; want true, false", c.MPReconnectRequired(), c.MPConnected())
	}
	if access, refresh := w.store.tokens(); access != "access-0" || refresh != "refresh-0" {
		t.Errorf("the credentials must survive; got access=%q refresh=%q", access, refresh)
	}
}

// The sweep runs weeks before the access token expires. The owner is told and
// asked to reconnect right away, and the venue keeps charging until that expiry.
func TestARefusedSweepKeepsTheVenueChargingUntilItsAccessTokenExpires(t *testing.T) {
	past, future := time.Now().Add(-time.Hour), time.Now().Add(20*24*time.Hour)
	for name, tc := range map[string]struct {
		expiresAt *time.Time
		connected bool
	}{
		"expired":        {&past, false},
		"still valid":    {&future, true},
		"unknown expiry": {nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			w := newRefreshWorld(t)
			w.store.expiresAt = tc.expiresAt
			w.mercado.err = invalidGrant
			w.f.store.needingRefresh = []*complexstore.Complex{w.venue(t)}

			w.f.service.RefreshMPTokens(t.Context())

			c := w.venue(t)
			if !c.MPReconnectRequired() || c.MPConnected() != tc.connected {
				t.Errorf("reconnect required = %v, connected = %v; want true, %v", c.MPReconnectRequired(), c.MPConnected(), tc.connected)
			}
			if tc.expiresAt != nil && !c.MPConnectionEndsAt.Equal(*tc.expiresAt) {
				t.Errorf("the connection ends at %v, want the token's expiry %v", c.MPConnectionEndsAt, tc.expiresAt)
			}
			if got := w.f.notify.of("refresh_failed"); len(got) != 1 {
				t.Errorf("want the owner told once; got %d notices", len(got))
			}
		})
	}
}

// The sweep retries a refused venue on every run. The run summary alerts for the
// first refusal only, and a retry MercadoPago accepts makes the venue good again.
func TestTheSweepRetriesARefusedVenueQuietly(t *testing.T) {
	w := newRefreshWorld(t)
	w.mercado.err = invalidGrant
	if _, err := w.f.service.RefreshMPCredentials(t.Context(), w.id, "access-0"); err == nil {
		t.Fatal("want the refusal reported")
	}
	messages := sentryMessages(t)

	w.f.store.needingRefresh = []*complexstore.Complex{w.venue(t)}
	w.f.service.RefreshMPTokens(t.Context())
	if got := messages(); len(got) != 0 {
		t.Errorf("a refusal already known must not alert again; captured %q", got)
	}

	w.mercado.err = nil
	w.mercado.spent = nil
	w.f.store.needingRefresh = []*complexstore.Complex{w.venue(t)}
	w.f.service.RefreshMPTokens(t.Context())
	if c := w.venue(t); c.MPReconnectRequired() || !c.MPConnected() {
		t.Error("an accepted refresh must make the venue connected again")
	}
}

// Connecting does not wait for the refresh lock. An owner who reconnects while
// MercadoPago is refusing the old token is connected: nobody is told otherwise,
// and the checkout that was waiting goes on with the new token.
func TestAReconnectDuringTheRefusalWins(t *testing.T) {
	w := newRefreshWorld(t)
	w.mercado.err = invalidGrant
	w.mercado.during = func() {
		_ = w.store.UpdateMPCredentials(context.Background(), w.id, "access-new", "refresh-new", "42", 3600) //nolint:errcheck // the stub does not fail here
	}

	access, err := w.f.service.RefreshMPCredentials(t.Context(), w.id, "access-0")

	if err != nil || access != "access-new" {
		t.Errorf("got %q, %v; want the reconnected token", access, err)
	}
	if w.venue(t).MPReconnectRequired() || len(w.f.notify.sent) != 0 {
		t.Errorf("a reconnected venue was treated as refused; notices %+v", w.f.notify.sent)
	}
}

// Likewise an owner who disconnects meanwhile has nothing to reconnect.
func TestADisconnectDuringTheRefusalWins(t *testing.T) {
	w := newRefreshWorld(t)
	w.mercado.err = invalidGrant
	w.mercado.during = func() {
		_ = w.store.UpdateMPCredentials(context.Background(), w.id, "", "", "", 0) //nolint:errcheck // the stub does not fail here
	}

	if _, err := w.f.service.RefreshMPCredentials(t.Context(), w.id, "access-0"); !errors.Is(err, mpcred.ErrMPNotConnected) {
		t.Errorf("want ErrMPNotConnected; got %v", err)
	}
	if w.venue(t).MPReconnectRequired() || len(w.f.notify.sent) != 0 {
		t.Errorf("a disconnected venue was asked to reconnect; notices %+v", w.f.notify.sent)
	}
}

// A 4xx that is not invalid_grant is about Vibe's own request: a wrong client
// secret would otherwise disconnect every venue and email every owner.
func TestARefusalThatIsNotAboutTheGrantLeavesTheVenueAlone(t *testing.T) {
	for name, refusal := range map[string]*mp.APIError{
		"wrong client secret": {StatusCode: http.StatusBadRequest, Body: `{"error":"invalid_client"}`},
		"throttled":           {StatusCode: http.StatusTooManyRequests, Body: `{"message":"too many requests"}`},
	} {
		t.Run(name, func(t *testing.T) {
			w := newRefreshWorld(t)
			past := time.Now().Add(-time.Hour)
			w.store.expiresAt = &past
			w.mercado.err = refusal
			access, refresh := w.store.tokens()
			w.f.store.needingRefresh = []*complexstore.Complex{complexstore.NewComplexForTest(w.id, &access, &refresh)}
			messages := sentryMessages(t)

			if _, err := w.f.service.RefreshMPCredentials(t.Context(), w.id, "access-0"); err == nil {
				t.Fatal("want the failure reported")
			}
			w.f.service.RefreshMPTokens(t.Context())

			if w.venue(t).MPReconnectRequired() {
				t.Error("the venue was asked to reconnect for a refusal that is not about its grant")
			}
			if len(w.f.notify.sent) != 0 {
				t.Errorf("the owner was told to reconnect: %+v", w.f.notify.sent)
			}
			if got := strings.Join(messages(), "\n"); !strings.Contains(got, "MP OAuth refresh FAILED") {
				t.Errorf("this one is ours to fix, so it must alert; captured %q", got)
			}
		})
	}
}
