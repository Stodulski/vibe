package bookings

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
)

// A client's cancellation hands the exact slot it freed (complex, court, start,
// end) to the freed-slot listener, which queues the Instagram story.
func TestAPublicCancelHandsTheFreedSlotToTheListener(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	booking := futureBooking(complexID)
	f.store.booking = booking
	f.linkResolver.booking = booking
	f.complexes.complex = &complexstore.Complex{ID: complexID, Name: "Vibe", Slug: "vibe", CancellationHours: 24}
	f.clients.client = &clientstore.Client{ID: booking.ClientID, Phone: "+5491155551234"}

	f.courts.court = &courtstore.Court{ID: booking.CourtID, ComplexID: complexID, Name: "Cancha 1", Sport: "tenis"}

	w := httptest.NewRecorder()
	f.handler.PublicCancel(w, publicRequest(t, http.MethodPost, "/", `{"token":"test-token"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	assertFreedSlot(t, f, complexID, "vibe", booking.CourtID, booking.StartsAt, booking.EndsAt)
	if got := f.freedSlots.slots[0].Sport; got != "tenis" {
		t.Errorf("sport = %q, want the court's (tenis)", got)
	}
}

// The owner cancelling a booking whose game has started frees no hours anyone
// can still book: nobody on the waitlist or the freed-slot listener is told.
func TestAnOwnerCancelOfAStartedBookingAnnouncesNothing(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	booking := futureBooking(complexID)
	booking.StartsAt = time.Now().Add(-15 * time.Minute)
	booking.EndsAt = booking.StartsAt.Add(90 * time.Minute)
	booking.CollectionStatus = "unpaid"
	f.store.booking = booking
	complex := &complexstore.Complex{ID: complexID, Name: "Vibe", Slug: "vibe", CancellationHours: 24}
	f.complexes.complex = complex
	f.clients.client = &clientstore.Client{ID: booking.ClientID, Phone: "+5491155551234"}

	if _, err := f.service.Cancel(t.Context(), complex, Actor{}, booking.ID, "lluvia"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if len(f.freedSlots.slots) != 0 || len(f.waitlist.freed) != 0 {
		t.Errorf("hours under way were announced: slots %v, waitlist %v", f.freedSlots.slots, f.waitlist.freed)
	}
}

// The owner cancelling a booking (rain, a repair) tells the waitlist, but
// publishes no story: only a client's cancellation does.
func TestAnOwnerCancelTellsTheWaitlistButNotTheFreedSlotListener(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	booking := futureBooking(complexID)
	f.store.booking = booking
	complex := &complexstore.Complex{ID: complexID, Name: "Vibe", Slug: "vibe", CancellationHours: 24}
	f.complexes.complex = complex
	f.clients.client = &clientstore.Client{ID: booking.ClientID, Phone: "+5491155551234"}

	if _, err := f.service.Cancel(t.Context(), complex, Actor{}, booking.ID, "lluvia"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if len(f.waitlist.freed) != 1 {
		t.Errorf("the waitlist was told %d times, want once", len(f.waitlist.freed))
	}
	if len(f.freedSlots.slots) != 0 {
		t.Errorf("the owner's cancellation was announced as a freed slot: %v", f.freedSlots.slots)
	}
}

func assertFreedSlot(t *testing.T, f *fixture, complexID uuid.UUID, slug string, courtID uuid.UUID, startsAt, endsAt time.Time) {
	t.Helper()
	if len(f.freedSlots.slots) != 1 {
		t.Fatalf("want the freed slot handed to the listener once; got %d", len(f.freedSlots.slots))
	}
	got := f.freedSlots.slots[0]
	if got.ComplexID != complexID || got.Slug != slug || got.CourtID != courtID || !got.StartsAt.Equal(startsAt) || !got.EndsAt.Equal(endsAt) {
		t.Fatalf("freed slot = %+v; want complex %s slug %s court %s %s-%s", got, complexID, slug, courtID, startsAt, endsAt)
	}
}

// S8.4: a booking that was still pending (a storefront hold awaiting payment)
// never put a confirmed slot off sale, so cancelling it queues no freed-slot
// story, on either cancellation path.
func TestCancellingAPendingBookingAnnouncesNoFreedSlot(t *testing.T) {
	t.Run("owner", func(t *testing.T) {
		f := newFixture(t)
		complexID := uuid.New()
		booking := futureBooking(complexID)
		booking.Status, booking.CollectionStatus = "pending", "unpaid"
		f.store.booking = booking
		complex := &complexstore.Complex{ID: complexID, Name: "Vibe", Slug: "vibe", CancellationHours: 24}
		f.complexes.complex = complex
		f.clients.client = &clientstore.Client{ID: booking.ClientID, Phone: "+5491155551234"}

		if _, err := f.service.Cancel(t.Context(), complex, Actor{}, booking.ID, "lluvia"); err != nil {
			t.Fatalf("Cancel: %v", err)
		}
		if booking.Status != "cancelled" {
			t.Fatalf("status = %s, want cancelled", booking.Status)
		}
		if len(f.freedSlots.slots) != 0 {
			t.Fatalf("a pending booking's cancellation announced %d freed slots", len(f.freedSlots.slots))
		}
	})
	t.Run("client", func(t *testing.T) {
		f := newFixture(t)
		complexID := uuid.New()
		booking := futureBooking(complexID)
		booking.Status, booking.CollectionStatus = "pending", "unpaid"
		f.store.booking = booking
		f.linkResolver.booking = booking
		f.complexes.complex = &complexstore.Complex{ID: complexID, Name: "Vibe", Slug: "vibe", CancellationHours: 24}
		f.clients.client = &clientstore.Client{ID: booking.ClientID, Phone: "+5491155551234"}

		w := httptest.NewRecorder()
		f.handler.PublicCancel(w, publicRequest(t, http.MethodPost, "/", `{"token":"test-token"}`))
		if w.Code != http.StatusOK {
			t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
		}
		if len(f.freedSlots.slots) != 0 {
			t.Fatalf("a pending booking's cancellation announced %d freed slots", len(f.freedSlots.slots))
		}
	})
}
