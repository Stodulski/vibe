package bookings

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
)

// An owner loading "Juan, the one on Thursdays" from a notebook often has no
// surname to type. The dashboard path takes a first name alone; the public
// path still asks for both (TestPublicBook* fixtures send them).
func TestStaffCreateAcceptsABookingWithoutALastName(t *testing.T) {
	f := newFixture(t)
	complexID, courtID := uuid.New(), uuid.New()
	gapPricedCourt(f, courtID)
	f.courts.court = &courtstore.Court{ID: courtID, ComplexID: complexID, Name: "Court 1", IsActive: true}
	f.clients.client = &clientstore.Client{ID: uuid.New(), FirstName: "Juan"}
	scheduleOnly(f, "09:00", "23:00")

	date, _ := bookableDate()
	body := fmt.Sprintf(`{"court_id":%q,"date":%q,"start_time":"18:00","duration_minutes":90,"price":650000,`+
		`"client_first_name":"Juan","client_phone":"+541100000000"}`, courtID, date.Format("2006-01-02"))
	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", complexID,
		map[string]string{"id": complexID.String()}, body))

	if w.Code != http.StatusCreated {
		t.Fatalf("a booking with only a first name was refused; want 201, got %d (%s)", w.Code, w.Body.String())
	}
	if len(f.store.inserted) != 1 {
		t.Fatalf("want the booking stored; got %d", len(f.store.inserted))
	}
}
