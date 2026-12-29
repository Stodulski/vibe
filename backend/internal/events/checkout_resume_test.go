package events

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/data"
	eventstore "github.com/stodulski/vibe-server/internal/events/store"
	"github.com/stodulski/vibe-server/internal/mp"
)

// heldSpot signs a person up and leaves them without paying.
func heldSpot(t *testing.T, f *fixture) (*eventstore.Registration, string) {
	t.Helper()
	got, err := f.svc.SignUp(t.Context(), visitor(), "vibe", f.store.event.ID, signUpInput())
	if err != nil {
		t.Fatal(err)
	}
	return got.Registration, got.Token
}

func paymentOf(reg *eventstore.Registration, status string) map[string][]mp.Payment {
	return map[string][]mp.Payment{reg.ID.String(): {{ID: 77, Status: status, ExternalReference: reg.ID.String()}}}
}

func TestResumeCheckoutHandsBackTheSameCheckout(t *testing.T) {
	f := newFixture(t)
	reg, token := heldSpot(t, f)
	// A card that was rejected before does not stand in the way.
	f.checkout.found = paymentOf(reg, "rejected")
	heldUntil := reg.HeldUntil

	got, err := f.svc.ResumeCheckout(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	if got.InitPoint != "https://mp.test/pay?pref=pref-1" || !got.ExpiresAt.Equal(heldUntil) {
		t.Errorf("resumed = %+v; want the sign-up's own checkout until %s", got, heldUntil)
	}
	if len(f.checkout.input) != 1 || len(f.payments.inserted) != 1 || !reg.HeldUntil.Equal(heldUntil) || reg.Status != eventstore.RegistrationHeld {
		t.Errorf("resuming must create nothing and extend nothing: preferences=%d rows=%d registration=%+v",
			len(f.checkout.input), len(f.payments.inserted), reg)
	}
}

func TestResumeCheckoutRefusesASpotThatCannotBePaid(t *testing.T) {
	for name, tc := range map[string]struct {
		arrange func(*fixture, *eventstore.Registration)
		want    error
	}{
		"paid":               {func(_ *fixture, r *eventstore.Registration) { r.Status = eventstore.RegistrationConfirmed }, ErrRegistrationPaid},
		"cancelled":          {func(_ *fixture, r *eventstore.Registration) { r.Status = eventstore.RegistrationCancelled }, ErrRegistrationNotPayable},
		"expired":            {func(_ *fixture, r *eventstore.Registration) { r.Status = eventstore.RegistrationExpired }, ErrRegistrationNotPayable},
		"hold over unswept":  {func(_ *fixture, r *eventstore.Registration) { r.HeldUntil = time.Now().Add(-time.Second) }, ErrRegistrationNotPayable},
		"event cancelled":    {func(f *fixture, _ *eventstore.Registration) { f.store.event.Status = eventstore.EventCancelled }, ErrRegistrationNotPayable},
		"checkout closed":    {func(f *fixture, _ *eventstore.Registration) { f.checkout.closesAt = time.Now().Add(-time.Minute) }, ErrRegistrationNotPayable},
		"checkout not saved": {func(f *fixture, _ *eventstore.Registration) { f.payments.inserted = nil }, ErrCheckoutUnavailable},
		"checkout unread":    {func(f *fixture, _ *eventstore.Registration) { f.checkout.readErr = errBoom }, ErrCheckoutUnavailable},
		"hold ends while MercadoPago answers": {func(f *fixture, r *eventstore.Registration) {
			f.checkout.onSearch = func() { r.HeldUntil = time.Now().Add(-time.Second) }
		}, ErrRegistrationNotPayable},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			reg, token := heldSpot(t, f)
			tc.arrange(f, reg)
			if got, err := f.svc.ResumeCheckout(t.Context(), token); !errors.Is(err, tc.want) || got != nil {
				t.Fatalf("got %+v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestResumeCheckoutOfAnUnknownTokenIsNotFound(t *testing.T) {
	f := newFixture(t)
	heldSpot(t, f)
	if _, err := f.svc.ResumeCheckout(t.Context(), "nope"); !errors.Is(err, data.ErrRecordNotFound) {
		t.Fatalf("got %v; want not found", err)
	}
}

// A second payment is never offered over money that is moving or arrived.
func TestResumeCheckoutAsksMercadoPagoFirst(t *testing.T) {
	for _, status := range []string{"pending", "in_process", "authorized"} {
		t.Run(status, func(t *testing.T) {
			f := newFixture(t)
			reg, token := heldSpot(t, f)
			f.checkout.found = paymentOf(reg, status)
			if _, err := f.svc.ResumeCheckout(t.Context(), token); !errors.Is(err, ErrRegistrationPaymentInProcess) {
				t.Fatalf("got %v; want the payment in process", err)
			}
		})
	}

	t.Run("unreachable", func(t *testing.T) {
		f := newFixture(t)
		_, token := heldSpot(t, f)
		f.checkout.searchErr = errBoom
		if _, err := f.svc.ResumeCheckout(t.Context(), token); !errors.Is(err, ErrRegistrationPaymentUnknown) {
			t.Fatalf("got %v; want no link while the payments are unknown", err)
		}
	})

	t.Run("approved without a webhook confirms the spot", func(t *testing.T) {
		f := newFixture(t)
		reg, token := heldSpot(t, f)
		f.checkout.found = paymentOf(reg, "approved")
		f.reconcile.confirms = map[string]*eventstore.Registration{"77": reg}
		if _, err := f.svc.ResumeCheckout(t.Context(), token); !errors.Is(err, ErrRegistrationPaid) {
			t.Fatalf("got %v; want paid", err)
		}
		if len(f.reconcile.reconciled) != 1 || f.reconcile.reconciled[0] != "77" {
			t.Errorf("reconciled = %v; want the approved payment processed once", f.reconcile.reconciled)
		}
	})

	t.Run("approved and still being confirmed", func(t *testing.T) {
		f := newFixture(t)
		reg, token := heldSpot(t, f)
		f.checkout.found = paymentOf(reg, "approved")
		if _, err := f.svc.ResumeCheckout(t.Context(), token); !errors.Is(err, ErrRegistrationPaymentInProcess) {
			t.Fatalf("got %v; want in process", err)
		}
	})

	t.Run("approved but not handed over", func(t *testing.T) {
		f := newFixture(t)
		reg, token := heldSpot(t, f)
		f.checkout.found = paymentOf(reg, "approved")
		f.reconcile.err = errBoom
		if _, err := f.svc.ResumeCheckout(t.Context(), token); !errors.Is(err, ErrRegistrationPaymentUnknown) {
			t.Fatalf("got %v; want unknown", err)
		}
	})
}

// A payment that names another reference is not this spot's.
func TestResumeCheckoutIgnoresAnotherReferencesPayment(t *testing.T) {
	f := newFixture(t)
	reg, token := heldSpot(t, f)
	f.checkout.found = map[string][]mp.Payment{reg.ID.String(): {{ID: 9, Status: "approved", ExternalReference: uuid.NewString()}}}
	if _, err := f.svc.ResumeCheckout(t.Context(), token); err != nil || len(f.reconcile.reconciled) != 0 {
		t.Fatalf("err = %v, reconciled = %v", err, f.reconcile.reconciled)
	}
}

func TestPublicRegistrationCheckoutAnswersTheKindThePageSwitchesOn(t *testing.T) {
	for name, tc := range map[string]struct {
		status string
		code   int
		kind   string
	}{
		"payable":    {"", http.StatusOK, ""},
		"in process": {"in_process", http.StatusConflict, "payment-in-process"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			h := newHandler(f)
			reg, token := heldSpot(t, f)
			if tc.status != "" {
				f.checkout.found = paymentOf(reg, tc.status)
			}
			w := httptest.NewRecorder()
			h.PublicRegistrationCheckout(w, f.publicRequest(t, http.MethodPost, "/", `{"token":"`+token+`"}`, nil))
			body := decodeBody(t, w)
			if w.Code != tc.code {
				t.Fatalf("code = %d (%s); want %d", w.Code, w.Body.String(), tc.code)
			}
			if tc.kind == "" {
				got, _ := body["checkout"].(map[string]any)
				if got["mp_init_point"] != "https://mp.test/pay?pref=pref-1" || got["expires_at"] != reg.HeldUntil.UTC().Format(time.RFC3339) {
					t.Errorf("checkout = %v", got)
				}
			} else if typ, _ := body["type"].(string); !strings.HasSuffix(typ, tc.kind) {
				t.Errorf("type = %q; want kind %q", typ, tc.kind)
			}
		})
	}
}
