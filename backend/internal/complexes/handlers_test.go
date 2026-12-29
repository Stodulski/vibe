package complexes

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/mp"
)

const validComplex = `{"name":"Vibe Palermo","slug":"vibe-palermo","address":"Av. Santa Fe 1234",` +
	`"city":"CABA","province":"Buenos Aires","phone":"+541100000000",` +
	`"deposit_percentage":30,"cancellation_hours":24}`

func TestCreatePersistsAndAudits(t *testing.T) {
	f := newFixture(t)
	owner := uuid.New()

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", owner, nil, nil, validComplex))

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted == nil {
		t.Fatal("the complex was not persisted")
	}
	if f.store.inserted.OwnerID != owner {
		t.Errorf("the complex was filed under the wrong owner; got %s", f.store.inserted.OwnerID)
	}
	// amenities is NOT NULL in the database and a nil slice binds as NULL, so
	// a nil here is a 500 for every new venue.
	if f.store.inserted.Amenities == nil {
		t.Error("a new complex must carry an empty amenities list, not nil")
	}
	if len(f.audit.entries) != 1 || f.audit.entries[0].Action != "create" {
		t.Errorf("the create was not audited; got %+v", f.audit.entries)
	}
}

// Owner-typed text reaches the handler with its surrounding whitespace, and the
// request decoder strips it before anything is stored: a stored "Afa " is what
// leaked into the storefront's SEO title.
func TestCreateStoresTheTrimmedText(t *testing.T) {
	f := newFixture(t)
	body := strings.Replace(validComplex, `"name":"Vibe Palermo"`, `"name":"  Afa \t"`, 1)

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted == nil {
		t.Fatal("the complex was not persisted")
	}
	if f.store.inserted.Name != "Afa" {
		t.Errorf("name: want %q stored; got %q", "Afa", f.store.inserted.Name)
	}
}

// An explicit empty amenities list must persist and echo back the same as an
// omitted one: both mean "no amenities", and the client must not have to tell
// them apart.
func TestCreateWithEmptyAmenitiesPersistsAnEmptyList(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"Vibe Palermo","slug":"vibe-palermo","address":"a","city":"c","province":"p",` +
		`"phone":"1","cancellation_hours":24,"amenities":[]}`

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted == nil || len(f.store.inserted.Amenities) != 0 {
		t.Errorf("want an empty amenities list persisted; got %v", f.store.inserted.Amenities)
	}

	var resp struct {
		Complex struct {
			Amenities []string `json:"amenities"`
		} `json:"complex"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if resp.Complex.Amenities == nil || len(resp.Complex.Amenities) != 0 {
		t.Errorf("want amenities: [] in the response; got %v", resp.Complex.Amenities)
	}
}

// An unknown amenity is refused with a field error naming it, the same way
// Update refuses one: the closed vocabulary is enforced identically on both
// paths.
func TestCreateRejectsAnUnknownAmenity(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"Vibe Palermo","slug":"vibe-palermo","address":"a","city":"c","province":"p",` +
		`"phone":"1","cancellation_hours":24,"amenities":["sauna"]}`

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted != nil {
		t.Error("a complex with an unknown amenity must not be persisted")
	}

	var resp struct {
		Errors []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	found := false
	for _, e := range resp.Errors {
		if e.Field == "amenities" {
			found = true
		}
	}
	if !found {
		t.Errorf("want a field error on amenities; got %+v", resp.Errors)
	}
}

// Two valid amenities plus a duplicate of one of them must persist cleaned:
// the duplicate dropped, order kept, same as Update.
func TestCreateDropsDuplicateAmenitiesAndKeepsOrder(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"Vibe Palermo","slug":"vibe-palermo","address":"a","city":"c","province":"p",` +
		`"phone":"1","cancellation_hours":24,"amenities":["wifi","parking","wifi"]}`

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201; got %d (%s)", w.Code, w.Body.String())
	}
	want := []string{"wifi", "parking"}
	if f.store.inserted == nil || !reflect.DeepEqual(f.store.inserted.Amenities, want) {
		t.Errorf("want amenities %v persisted, deduplicated and in order; got %v", want, f.store.inserted.Amenities)
	}
}

// A slug is the public URL of the venue, so a collision would send one
// complex's clients to another's booking page.
// The slug is normalised rather than rejected: an owner typing "Vibe Palermo"
// gets vibe-palermo, which is the URL their clients will see.
func TestCreateNormalisesTheSlug(t *testing.T) {
	tests := map[string]string{
		"Vibe Palermo":  "vibe-palermo",
		"VIBE":          "vibe",
		"  vibe  ":      "vibe",
		"vibe!!palermo": "vibepalermo",
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			f := newFixture(t)
			body := `{"name":"Vibe","slug":"` + input + `","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`

			w := httptest.NewRecorder()
			f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

			if w.Code != http.StatusCreated {
				t.Fatalf("want 201; got %d (%s)", w.Code, w.Body.String())
			}
			if f.store.inserted.Slug != want {
				t.Errorf("want slug %q; got %q", want, f.store.inserted.Slug)
			}
		})
	}
}

func TestCreateRejectsATakenSlug(t *testing.T) {
	f := newFixture(t)
	f.store.slugTaken = true

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, validComplex))

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("want 422; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted != nil {
		t.Error("a complex must not be created on a taken slug")
	}
}

// H-13 / CPX-09: "../admin" slugified to the bare "admin" and was accepted
// with 201 — the venue was created, paid for, and its own storefront URL was
// permanently unreachable, because frontend's router matches its own
// static /admin route before the public /{slug} page ever gets a look.
// slugify runs before validation, so this is the same code path a client
// typing "admin" directly would hit; the traversal-looking input is here to
// document exactly the payload CPX-09 used, not because slugify needs a
// separate defense against it.
func TestCreateRejectsASlugThatCollidesWithAClientRoute(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"Admin Club","slug":"../admin","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted != nil {
		t.Error("a complex must not be created on a slug reserved by the client's own router")
	}
}

func TestCreateEnforcesThePerAccountLimit(t *testing.T) {
	f := newFixture(t)
	f.store.owned = make([]*complexstore.Complex, 4) // the configured maximum

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, validComplex))

	if w.Code != http.StatusForbidden {
		t.Errorf("want 403; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.inserted != nil {
		t.Error("the limit must stop the insert")
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"no name", `{"name":"","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
		{"whitespace-only name is empty", `{"name":" \t ","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
		{"whitespace-only address is empty", `{"name":"V","slug":"vibe","address":"   ","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
		{"empty slug", `{"name":"V","slug":"","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
		{"slug of only punctuation", `{"name":"V","slug":"!!!","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
		{"deposit over 100", `{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","deposit_percentage":150,"cancellation_hours":24}`},
		{"cancellation over a week", `{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":200}`},
		{"malformed email", `{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","email":"not-an-email","cancellation_hours":24}`},
		{"reserved slug", `{"name":"V","slug":"admin","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
		{"slug over the length bound", `{"name":"V","slug":"` + strings.Repeat("a", maxSlugLength+1) + `","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)

			w := httptest.NewRecorder()
			f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, tt.body))

			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("want 422; got %d (%s)", w.Code, w.Body.String())
			}
			if f.store.inserted != nil {
				t.Error("an invalid complex must not be persisted")
			}
		})
	}
}

// A cancellation window of zero is not "no window", it is "always refundable":
// pricing.CanRefund returns true unconditionally on cancellationHours <= 0, and
// pricing.LinkLive is `now.Before(expiresAt) || CanRefund(...)`, so a complex at
// zero hands out booking links that never expire.
//
// Zero has its own test rather than a row in TestCreateRejectsInvalidInput
// because it is the only value in that table whose rejection is new, and
// because of how it got written in the first place: `CancellationHours int` is
// a value and not a pointer, so a request that simply omits the field submits
// zero. The "omitted" case below is therefore not a redundant restatement of
// the "explicit" one — it is the path that actually produced the two
// cancellation_hours = 0 rows this project has.
func TestCreateRejectsAZeroCancellationWindow(t *testing.T) {
	bodies := map[string]string{
		"explicit": `{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":0}`,
		"omitted":  `{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1"}`,
		"negative": `{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":-1}`,
	}

	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)

			w := httptest.NewRecorder()
			f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("want 422; got %d (%s)", w.Code, w.Body.String())
			}
			if f.store.inserted != nil {
				t.Errorf("a zero cancellation window must not be persisted; got %d hours",
					f.store.inserted.CancellationHours)
			}
			if !strings.Contains(w.Body.String(), "cancellation_hours") {
				t.Errorf("the rejection must name cancellation_hours, or the owner cannot fix it: %s", w.Body.String())
			}
		})
	}
}

// One hour is the floor, and this is what stops the floor drifting upward
// unnoticed. Without it a check of `>= 2` — or a copy-paste of the 24-hour
// default into the bound — would pass every other test in this file.
func TestCreateAcceptsTheSmallestLegalCancellationWindow(t *testing.T) {
	for _, hours := range []int{1, 24, 168} {
		t.Run(fmt.Sprintf("hours=%d", hours), func(t *testing.T) {
			f := newFixture(t)
			body := fmt.Sprintf(
				`{"name":"V","slug":"vibe","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":%d}`,
				hours)

			w := httptest.NewRecorder()
			f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

			if w.Code != http.StatusCreated {
				t.Fatalf("want 201 for a %d-hour window; got %d (%s)", hours, w.Code, w.Body.String())
			}
			if f.store.inserted == nil || f.store.inserted.CancellationHours != hours {
				t.Errorf("the window must reach the store unchanged; got %+v", f.store.inserted)
			}
		})
	}
}

// And the floor from above, on Update. 1 is legal; 0 is not.
func TestUpdateAcceptsAOneHourCancellationWindow(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New(), CancellationHours: 24}

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"cancellation_hours":1}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated == nil || f.store.updated.CancellationHours != 1 {
		t.Errorf("a one-hour window must be persisted; got %+v", f.store.updated)
	}
}

// H-14: a lost update must be refused, not silently applied. The store maps
// two concurrent edits to ErrRecordNotFound (the row's updated_at moved
// between this request's read and its write — see complexstore.Store.Update); this
// pins that the handler in turn tells the caller "conflict, retry" rather
// than either a 500 or a false 200.
func TestUpdateReportsAnEditConflictOnALostUpdate(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New(), Name: "Vibe Palermo"}
	f.store.updateErr = data.ErrRecordNotFound

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"name":"Renamed Mid-Race"}`))

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated != nil {
		t.Errorf("a refused update must not be recorded as applied; got %+v", f.store.updated)
	}
}

// A stale If-Match/version returns data.ErrEditConflict directly; before this
// it fell through to ServerError and answered 500 instead of 409. It answers
// with its own stale-version kind rather than the generic conflict kind.
func TestUpdateReportsAnEditConflictOnAStaleVersion(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New(), Name: "Vibe Palermo"}
	f.store.updateErr = data.ErrEditConflict

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"name":"Renamed Under Someone Else","version":3}`))

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated != nil {
		t.Errorf("a refused update must not be recorded as applied; got %+v", f.store.updated)
	}

	var body httpx.Problem
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body is not valid JSON: %v", err)
	}
	if want := httpx.KindStaleVersion.URI(); body.Type != want {
		t.Errorf("want type %q; got %q", want, body.Type)
	}
}

// TestUpdateRejectsInvalidInput consolidates the Update refusals that only
// vary the body and, where the standalone tests pinned it, the field the
// rejection must name: a zero cancellation window (the same floor as
// Create's, on Update's separate v.Check call — see H-14), a slug renamed
// onto a route the client's own router owns (H-13's Update-side collision;
// Create already refused it and a rename is the same collision reached by a
// second write path), and a slug over the length bound. None of these set up
// a fixture beyond the complex being updated, and all assert the same
// refusal shape, so they live as rows here rather than as separate
// functions.
func TestUpdateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name         string
		complex      *complexstore.Complex
		body         string
		wantContains string
	}{
		{
			name:         "zero cancellation window",
			complex:      &complexstore.Complex{ID: uuid.New(), CancellationHours: 24},
			body:         `{"cancellation_hours":0}`,
			wantContains: "cancellation_hours",
		},
		{
			name:    "slug over the length bound",
			complex: &complexstore.Complex{ID: uuid.New(), Slug: "vibe-palermo"},
			body:    `{"slug":"` + strings.Repeat("a", maxSlugLength+1) + `"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)

			w := httptest.NewRecorder()
			f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), tt.complex, nil, tt.body))

			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("want 422; got %d (%s)", w.Code, w.Body.String())
			}
			// The in-memory complex is mutated before validation runs, so this
			// asserts what the client can observe: nothing was persisted.
			if f.store.updated != nil {
				t.Errorf("a refused update must not reach the store; got %+v", f.store.updated)
			}
			if tt.wantContains != "" && !strings.Contains(w.Body.String(), tt.wantContains) {
				t.Errorf("the rejection must name %s, or the owner cannot fix it: %s", tt.wantContains, w.Body.String())
			}
		})
	}
}

// A reserved slug is refused on Create and on Update alike, and the refusal
// names the slug field. Each name is a one-segment route the client's router
// declares, or the city hub the backend serves, so a complex claiming one
// would be unreachable at its own URL.
func TestReservedSlugsAreRefusedOnCreateAndOnEdit(t *testing.T) {
	for _, slug := range []string{"admin"} {
		t.Run("create "+slug, func(t *testing.T) {
			f := newFixture(t)
			body := `{"name":"V","slug":"` + slug + `","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`

			w := httptest.NewRecorder()
			f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

			assertReservedSlugRefusal(t, w)
			if f.store.inserted != nil {
				t.Error("a complex must not be created on a reserved slug")
			}
		})

		t.Run("edit to "+slug, func(t *testing.T) {
			f := newFixture(t)
			complex := &complexstore.Complex{ID: uuid.New(), Slug: "vibe-palermo"}

			w := httptest.NewRecorder()
			f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
				`{"slug":"`+slug+`"}`))

			assertReservedSlugRefusal(t, w)
			if f.store.updated != nil {
				t.Errorf("a refused rename must not reach the store; got %+v", f.store.updated)
			}
		})
	}
}

func assertReservedSlugRefusal(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422; got %d (%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !strings.Contains(body, `"slug"`) || !strings.Contains(body, "is reserved") {
		t.Errorf(`the refusal must name the "slug" field as "is reserved"; got %s`, body)
	}
}

// Only a changed slug is checked against reservedSlugs. A complex can already
// carry a slug the list refuses (H-13 describes one created before the check
// existed), and it must stay editable: resending its own slug unchanged is not
// a rename onto a route, so the owner's other edits must still be saved.
func TestUpdateKeepsAnUnchangedReservedSlugEditable(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New(), Name: "Admin Club", Slug: "admin"}

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"name":"Renamed Club","slug":"admin"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated == nil || f.store.updated.Name != "Renamed Club" {
		t.Errorf("the edit must be persisted; got %+v", f.store.updated)
	}
}

func TestUpdateMovesAComplexToAFreeSlug(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New(), Slug: "vibe-palermo"}

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"slug":"vibe-nuevo"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated == nil || f.store.updated.Slug != "vibe-nuevo" {
		t.Errorf("a free slug must be persisted; got %+v", f.store.updated)
	}
}

// H-13: SlugAvailable is also the suggestion path — the fix direction is
// explicit that it must not offer a reserved slug either, even though no
// complex has ever claimed it in the database.
func TestSlugAvailableReportsAReservedSlugAsUnavailable(t *testing.T) {
	f := newFixture(t)

	w := httptest.NewRecorder()
	f.handler.SlugAvailable(w, ownerRequest(t, http.MethodGet, "/?slug=admin", uuid.New(), nil, nil, ""))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	body := decode(t, w)
	if available, _ := body["available"].(bool); available {
		t.Errorf("a reserved slug must report available: false; got %v", body)
	}
	// slugsWithPrefix is empty and slugTaken is false, so the only thing
	// that can be making this unavailable is the reserved list — proving the
	// check is not accidentally piggybacking on the "taken in the database"
	// path it shares a map with.
	if f.store.slugTaken {
		t.Fatal("test setup: the database must not report this slug as taken")
	}
}

func TestSlugAvailableReportsAFreeSlugAsAvailable(t *testing.T) {
	f := newFixture(t)

	w := httptest.NewRecorder()
	f.handler.SlugAvailable(w, ownerRequest(t, http.MethodGet, "/?slug=vibe-palermo", uuid.New(), nil, nil, ""))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	body := decode(t, w)
	if available, _ := body["available"].(bool); !available {
		t.Errorf("an unreserved, unclaimed slug must report available: true; got %v", body)
	}
}

func TestDeleteIsRefusedWhileBookingsAreLive(t *testing.T) {
	f := newFixture(t)
	f.bookings.hasActive = true
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.Delete(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusConflict {
		t.Errorf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.softDeleted != nil {
		t.Error("the complex must not be deleted while bookings are live")
	}
}

// A fixed weekly booking has no booking row for dates not booked yet, so the
// live-bookings check cannot see it; the store refuses inside the delete
// transaction and the message must say why.
func TestDeleteIsRefusedWhileAFixedWeeklyBookingHoldsTheComplex(t *testing.T) {
	f := newFixture(t)
	f.store.softDeleteErr = complexstore.ErrActiveSeries
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.Delete(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "turnos fijos") {
		t.Errorf("the refusal must name the fixed weekly bookings; got %s", w.Body.String())
	}
	if f.bookings.cancelled != nil || len(f.audit.entries) != 0 {
		t.Error("a refused delete must neither cancel bookings nor audit")
	}
}

func TestDeleteCascadesToCourtsAndFutureBookings(t *testing.T) {
	f := newFixture(t)
	f.store.courtsDeactivated = 3
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.Delete(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.softDeleted == nil || *f.store.softDeleted != complex.ID {
		t.Error("the complex was not deleted")
	}
	if f.bookings.cancelled == nil || *f.bookings.cancelled != complex.ID {
		t.Error("future bookings were left live on a deleted complex")
	}
	if len(f.audit.entries) != 1 || f.audit.entries[0].Action != "delete" {
		t.Errorf("the delete was not audited; got %+v", f.audit.entries)
	}

	// How many courts went down with the venue, in both places an owner or an
	// auditor can read it. The count travels from the one transaction that
	// closed them; a handler that dropped it would answer "complex deleted"
	// and leave nobody able to say what else stopped working.
	var body struct {
		Message           string `json:"message"`
		CourtsDeactivated int    `json:"courts_deactivated"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.CourtsDeactivated != 3 {
		t.Errorf("the response must say how many courts were deactivated; want 3, got %d (%s)",
			body.CourtsDeactivated, w.Body.String())
	}

	outcome, ok := f.audit.entries[0].NewValue.(deletionOutcome)
	if !ok {
		t.Fatalf("the audit entry must carry the cascade outcome; got %T", f.audit.entries[0].NewValue)
	}
	if outcome.CourtsDeactivated != 3 {
		t.Errorf("the audit entry must say how many courts were deactivated; want 3, got %d", outcome.CourtsDeactivated)
	}
}

func TestGetPublicReturnsTheVenueWithItsCourts(t *testing.T) {
	f := newFixture(t)
	complexID, courtID := uuid.New(), uuid.New()
	f.store.complex = &complexstore.Complex{ID: complexID, Slug: "vibe", Name: "Vibe", IsActive: true}
	f.store.schedules = []*complexstore.Schedule{{Day: "monday", OpenTime: "08:00", CloseTime: "22:00"}}
	f.courts.courts = []*courtstore.Court{{ID: courtID, ComplexID: complexID, Name: "Court 1", IsActive: true}}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Court 1") {
		t.Errorf("the public page must list the courts; got %s", w.Body.String())
	}
}

// The storefront names the city hub its city belongs to, so a page links back to
// /canchas/<city_slug> with the same key the hub index groups by.
func TestGetPublicCarriesTheCitySlugOfItsHub(t *testing.T) {
	f := newFixture(t)
	f.store.complex = &complexstore.Complex{ID: uuid.New(), Slug: "vibe", Name: "Vibe", City: "Caleta Olivia", IsActive: true}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"city_slug":"caleta-olivia"`) {
		t.Errorf("the public complex must carry its hub's city_slug; got %s", w.Body.String())
	}
}

// A city with no slug characters belongs to no hub, so the key is left out.
func TestGetPublicOmitsTheCitySlugWhenTheCityHasNoHub(t *testing.T) {
	f := newFixture(t)
	f.store.complex = &complexstore.Complex{ID: uuid.New(), Slug: "vibe", Name: "Vibe", City: "---", IsActive: true}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "city_slug") {
		t.Errorf("a complex in no hub must omit city_slug; got %s", w.Body.String())
	}
}

func TestGetPublicReportsAnUnknownSlugAsNotFound(t *testing.T) {
	f := newFixture(t)
	f.store.getErr = data.ErrRecordNotFound

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "missing")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404; got %d", w.Code)
	}
}

// A slug that only a deleted complex ever held answers 410 with the name, the
// city and the hub key of that complex, and nothing else of it.
func TestGetPublicAnswersGoneForASlugOnlyADeletedComplexHeld(t *testing.T) {
	f := newFixture(t)
	f.store.getErr = data.ErrRecordNotFound
	f.store.gone = &complexstore.GoneComplex{Name: "Vibe Palermo", City: "Caleta Olivia"}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe-palermo")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusGone {
		t.Fatalf("want 410; got %d (%s)", w.Code, w.Body.String())
	}
	var body map[string]map[string]any
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode 410 body: %v", err)
	}
	if len(body) != 1 || body["gone"] == nil {
		t.Fatalf("the 410 body must carry only \"gone\"; got %s", w.Body.String())
	}
	want := map[string]any{"name": "Vibe Palermo", "city": "Caleta Olivia", "city_slug": "caleta-olivia"}
	if len(body["gone"]) != len(want) {
		t.Fatalf("the gone object must carry exactly three fields; got %s", w.Body.String())
	}
	for k, v := range want {
		if body["gone"][k] != v {
			t.Errorf("gone.%s = %v; want %v", k, body["gone"][k], v)
		}
	}
}

// A live complex holding the slug decides the answer, even when it is switched
// off: a deactivated venue stays a 404, never a 410.
func TestGetPublicKeepsADeactivatedComplexAt404EvenWithADeletedHolderOnRecord(t *testing.T) {
	f := newFixture(t)
	f.store.complex = &complexstore.Complex{ID: uuid.New(), Slug: "vibe", Name: "Vibe", IsActive: false}
	f.store.gone = &complexstore.GoneComplex{Name: "Old Vibe", City: "Rosario"}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 for a switched-off live complex; got %d (%s)", w.Code, w.Body.String())
	}
}

// A failed read of the gone lookup is a fault like any other failed read: 500,
// never a 410 or a 404 that would hide it.
func TestGetPublicAnswersAFailedGoneLookupAsAFault(t *testing.T) {
	f := newFixture(t)
	f.store.getErr = data.ErrRecordNotFound
	f.store.goneErr = errors.New("connection reset")

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500; got %d (%s)", w.Code, w.Body.String())
	}
}

func TestConnectMercadoPagoStoresTheOwnersCredentials(t *testing.T) {
	f := newFixture(t)
	f.payments.tokens = &mp.OAuthTokens{AccessToken: "AT", RefreshToken: "RT", UserID: 12345}
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.ConnectMercadoPago(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil,
		`{"code":"auth-code","redirect_uri":"https://vibe.test/mp/callback","code_verifier":"verifier"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.mpCredentials == nil {
		t.Fatal("the credentials were not stored")
	}
	if f.store.mpCredentials.access != "AT" || f.store.mpCredentials.refresh != "RT" {
		t.Errorf("the wrong tokens were stored; got %+v", f.store.mpCredentials)
	}
}

// A failed exchange must not leave the complex looking connected.
func TestConnectMercadoPagoStoresNothingOnAFailedExchange(t *testing.T) {
	f := newFixture(t)
	f.payments.err = errors.New("invalid_grant")
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.ConnectMercadoPago(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil,
		`{"code":"bad","redirect_uri":"https://vibe.test/mp/callback","code_verifier":"verifier"}`))

	if w.Code == http.StatusOK {
		t.Errorf("a failed exchange must not report success; got %d", w.Code)
	}
	if f.store.mpCredentials != nil {
		t.Error("nothing must be stored when the exchange fails")
	}
}

const connectBody = `{"code":"auth-code","redirect_uri":"https://vibe.test/mp/callback","code_verifier":"verifier"}`

// MercadoPago refusing the code is the owner's mistake to retry, not a server
// fault: it answers 4xx with a stable sentence that carries nothing MercadoPago
// said, and it is logged as a warning, not an error.
func TestConnectMercadoPagoAnswersARejectedCodeAs400(t *testing.T) {
	f := newFixture(t)
	f.payments.err = fmt.Errorf("%w: %w", mp.ErrOAuthRejected, &mp.APIError{StatusCode: 400, Body: `{"error":"invalid_grant","secret_detail":"leak-me"}`})
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.ConnectMercadoPago(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil, connectBody))

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400; got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "leak-me") || strings.Contains(w.Body.String(), "invalid_grant") {
		t.Errorf("what MercadoPago said must not reach the client; got %s", w.Body.String())
	}
	if f.store.mpCredentials != nil {
		t.Error("nothing must be stored when the code is rejected")
	}
	logs := f.logs.String()
	if !strings.Contains(logs, "level=WARN") || strings.Contains(logs, "level=ERROR") {
		t.Errorf("a rejected code must be logged at warn and not at error; got %q", logs)
	}
}

// MercadoPago being down, or failing, is a gateway failure, not a bug of ours.
func TestConnectMercadoPagoAnswersAnOutageAs502(t *testing.T) {
	f := newFixture(t)
	f.payments.err = fmt.Errorf("%w: status 503", mp.ErrOAuthUnavailable)
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.ConnectMercadoPago(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil, connectBody))

	if w.Code != http.StatusBadGateway {
		t.Fatalf("want 502; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.mpCredentials != nil {
		t.Error("nothing must be stored when MercadoPago is unavailable")
	}
}

// An error nobody classified is still ours to answer as a fault.
func TestConnectMercadoPagoKeepsUnclassifiedFailuresAs500(t *testing.T) {
	f := newFixture(t)
	f.payments.err = errors.New("marshal exploded")
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.ConnectMercadoPago(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil, connectBody))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500; got %d (%s)", w.Code, w.Body.String())
	}
}

// Swapping the seller account under live bookings is refused with its own
// sentence, and the refusal comes from the store, so nothing is written.
func TestConnectMercadoPagoRefusesADifferentAccountWhileBookingsAreActive(t *testing.T) {
	f := newFixture(t)
	f.payments.tokens = &mp.OAuthTokens{AccessToken: "AT", RefreshToken: "RT", UserID: 999}
	f.store.connectErr = complexstore.ErrActiveBookings
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.ConnectMercadoPago(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil, connectBody))

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "cannot connect a different MercadoPago account while you have active bookings") {
		t.Errorf("the 409 must say what was refused; got %s", w.Body.String())
	}
	if f.store.mpCredentials != nil {
		t.Error("a refused reconnect must store nothing")
	}
	if len(f.audit.entries) != 0 {
		t.Errorf("a refused reconnect must not be audited as a connect; got %+v", f.audit.entries)
	}
}

// Refused while bookings are live: the store's own atomic refusal surfaces as
// the 409 that tells the owner what to do, and nothing is cleared.
func TestDisconnectMercadoPagoIsRefusedWhileBookingsAreActive(t *testing.T) {
	f := newFixture(t)
	f.store.disconnectErr = complexstore.ErrActiveBookings
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.DisconnectMercadoPago(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "cannot disconnect MercadoPago while you have upcoming bookings") {
		t.Errorf("the 409 must say what was refused; got %s", w.Body.String())
	}
	if f.store.mpCleared != nil {
		t.Error("a refused disconnect must clear nothing")
	}
}

// A disconnect the owner's own bookings will refuse must not touch the
// visitors still paying: refused, it releases nothing and clears nothing.
func TestARefusedDisconnectLeavesUnpaidHoldsAlone(t *testing.T) {
	f := newFixture(t)
	f.bookings.hasOwnerBookings = true
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.DisconnectMercadoPago(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409; got %d (%s)", w.Code, w.Body.String())
	}
	if len(f.holds.released) != 0 {
		t.Errorf("a refused disconnect released unpaid holds: %v", f.holds.released)
	}
	if f.store.mpCleared != nil {
		t.Error("a refused disconnect must clear nothing")
	}
}

func TestDisconnectMercadoPagoClearsTheCredentials(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.DisconnectMercadoPago(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.mpCleared == nil || *f.store.mpCleared != complex.ID {
		t.Error("the credentials were not cleared")
	}
	// Unpaid storefront bookings are released before, not after: once the
	// credentials are gone a payment on their links cannot be matched.
	if len(f.holds.released) != 1 || f.holds.released[0] != complex.ID || f.holds.clearedFirst {
		t.Errorf("want the unpaid holds released once, before clearing; released=%v clearedFirst=%v",
			f.holds.released, f.holds.clearedFirst)
	}
}

// A checkout link that could not be closed may still be paid, so the
// credentials that match that payment to the venue must stay.
func TestDisconnectMercadoPagoStopsWhenAnUnpaidHoldCannotBeReleased(t *testing.T) {
	f := newFixture(t)
	f.holds.err = errors.New("checkout still open")
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.DisconnectMercadoPago(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil, ""))

	if w.Code != http.StatusBadGateway {
		t.Fatalf("want 502; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "a payment in progress could not be closed") {
		t.Errorf("the 502 must say why; got %s", w.Body.String())
	}
	if f.store.mpCleared != nil {
		t.Error("the credentials must stay while a checkout may still be paid")
	}
}

// The presigned URL is what lets the browser upload directly; the key must be
// namespaced to the complex so one owner cannot overwrite another's images.
func TestPresignUploadNamespacesTheKeyToTheComplex(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.PresignUpload(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil,
		`{"type":"logo","content_type":"image/png","file_size":1024}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	body := decode(t, w)
	if body["upload_url"] == nil || body["public_url"] == nil {
		t.Errorf("the response must carry both URLs; got %v", body)
	}
}

// TestPresignUploadSignsTheTypeItValidated pins the type the client declared
// through to the signature and the key's extension.
//
// The handler validated three content types and then hardcoded image/webp into
// both, so a client legitimately declaring image/jpeg received a URL that only
// accepts image/webp — R2 signs the content type, so the upload either failed
// there or succeeded by lying about what it was.
//
// TestPresignUploadNamespacesTheKeyToTheComplex posts image/png and passed the
// whole time, because it only asserted that two URLs came back.
func TestPresignUploadSignsTheTypeItValidated(t *testing.T) {
	for _, c := range []struct{ contentType, ext string }{
		{"image/jpeg", "jpg"},
		{"image/png", "png"},
		{"image/webp", "webp"},
	} {
		t.Run(c.contentType, func(t *testing.T) {
			f := newFixture(t)
			complex := &complexstore.Complex{ID: uuid.New()}

			w := httptest.NewRecorder()
			f.handler.PresignUpload(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil,
				`{"type":"logo","content_type":"`+c.contentType+`","file_size":1024}`))

			if w.Code != http.StatusOK {
				t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
			}
			if f.storage.signedContentType != c.contentType {
				t.Errorf("the signed content type must be the one the client declared and this "+
					"handler validated; want %q, signed %q", c.contentType, f.storage.signedContentType)
			}
			if !strings.HasSuffix(f.storage.signedKey, "."+c.ext) {
				t.Errorf("the key must carry the declared type's extension, or the stored object "+
					"is named as something it is not; want a .%s suffix, got %q", c.ext, f.storage.signedKey)
			}
		})
	}
}

func TestPresignUploadRejectsANonImage(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.PresignUpload(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), complex, nil,
		`{"type":"logo","content_type":"application/x-sh","file_size":1024}`))

	if w.Code == http.StatusOK {
		t.Errorf("an executable content type must not be presigned; got %d (%s)", w.Code, w.Body.String())
	}
}

// An owner must not be able to delete an object outside their own storage
// namespace by passing an arbitrary URL.
func TestDeleteUploadRejectsAForeignURL(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New()}

	w := httptest.NewRecorder()
	f.handler.DeleteUpload(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil,
		`{"url":"https://someone-else.example/private.png"}`))

	if w.Code == http.StatusOK {
		t.Errorf("a URL outside our storage must not be accepted; got %d", w.Code)
	}
	if len(f.storage.deletedKeys) != 0 {
		t.Errorf("nothing outside our storage may be deleted; got %v", f.storage.deletedKeys)
	}
}

func TestHandlersRequireTheComplexInContext(t *testing.T) {
	f := newFixture(t)

	for name, call := range map[string]http.HandlerFunc{
		"get":        f.handler.Get,
		"update":     f.handler.Update,
		"delete":     f.handler.Delete,
		"schedules":  f.handler.UpdateSchedules,
		"mp status":  f.handler.MercadoPagoStatus,
		"mp connect": f.handler.ConnectMercadoPago,
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			call(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

			if w.Code != http.StatusInternalServerError {
				t.Errorf("want 500 with no complex in context; got %d", w.Code)
			}
		})
	}
}

// An owner of one complex must not be able to delete another complex's images.
// The route guard proves the caller owns the complex in the path, never the
// object in the body, and every venue's logo_url and cover_url are public — the
// sitemap enumerates the slugs and the public complex endpoint hands out both
// URLs — so the attacker needs nothing this API has not already given them.
func TestDeleteUploadRejectsAnotherComplexsKey(t *testing.T) {
	f := newFixture(t)
	mine := &complexstore.Complex{ID: uuid.New()}
	theirs := uuid.New()

	w := httptest.NewRecorder()
	f.handler.DeleteUpload(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), mine, nil,
		fmt.Sprintf(`{"url":"https://cdn.example/complexes/%s/logo/%s.webp"}`, theirs, uuid.New())))

	// 404 rather than 403: a 403 would confirm the object exists and turn this
	// endpoint into a probe for another tenant's storage keys.
	if w.Code != http.StatusNotFound {
		t.Errorf("another tenant's key must answer 404; got %d (%s)", w.Code, w.Body.String())
	}
	// The status alone proves nothing — a handler that answers 404 and deletes
	// anyway is still the same vulnerability. Assert the call never happened.
	if len(f.storage.deletedKeys) != 0 {
		t.Errorf("no object outside the caller's own complex may be deleted; got %v", f.storage.deletedKeys)
	}
}

// H-12 / CPX-04: a key of complexes/{A}/../{B}/logo/x.jpg lexically starts
// with A's prefix, so a plain strings.HasPrefix comparison let it straight
// through to DeleteObject. In production the only thing that stopped the
// cross-tenant delete was the storage SDK normalizing ".." out of the path it
// sent to R2 while the signature was computed over the raw key — an accident
// of URL normalization, not the guard, and it surfaced as a caller-triggered
// 500 rather than a deliberate refusal. This must now be rejected outright,
// before it is ever compared against a prefix.
func TestDeleteUploadRejectsATraversalKey(t *testing.T) {
	f := newFixture(t)
	mine := &complexstore.Complex{ID: uuid.New()}
	theirs := uuid.New()

	w := httptest.NewRecorder()
	f.handler.DeleteUpload(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), mine, nil,
		fmt.Sprintf(`{"url":"https://cdn.example/complexes/%s/../%s/logo/x.jpg"}`, mine.ID, theirs)))

	if w.Code != http.StatusBadRequest {
		t.Errorf("a key carrying a \"..\" segment must be refused outright with a 4xx, "+
			"not resolved and compared; got %d (%s)", w.Code, w.Body.String())
	}
	if len(f.storage.deletedKeys) != 0 {
		t.Errorf("a traversal key must never reach DeleteObject; got %v", f.storage.deletedKeys)
	}
}

// The namespace check must not cost the owner their own images: the key the
// presign step hands out has to survive the delete guard unchanged.
func TestDeleteUploadAcceptsTheComplexsOwnKey(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New()}
	key := fmt.Sprintf("complexes/%s/logo/%s.webp", complex.ID, uuid.New())

	w := httptest.NewRecorder()
	f.handler.DeleteUpload(w, ownerRequest(t, http.MethodDelete, "/", uuid.New(), complex, nil,
		fmt.Sprintf(`{"url":"https://cdn.example/%s"}`, key)))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if len(f.storage.deletedKeys) != 1 || f.storage.deletedKeys[0] != key {
		t.Errorf("the complex's own object must be deleted exactly once; got %v", f.storage.deletedKeys)
	}
}

// FINDING 4. A venue that switched itself off kept serving its address, phone,
// courts and prices from the public page, while every booking attempt against
// it answered a bare 404 the page could not explain.
func TestGetPublicIsClosedForADeactivatedComplex(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	f.store.complex = &complexstore.Complex{ID: complexID, Slug: "vibe", Name: "Vibe", IsActive: false}
	f.courts.courts = []*courtstore.Court{{ID: uuid.New(), ComplexID: complexID, Name: "Court 1", IsActive: true}}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("a deactivated venue must not be browsable; got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "Court 1") {
		t.Errorf("nothing about the venue may leak in the refusal; got %s", w.Body.String())
	}
}

// The public page listed every court the complex ever had while the
// availability grid filtered to active ones, so a retired court appeared with a
// price list and no slots to book it in.
func TestGetPublicOmitsInactiveCourts(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	f.store.complex = &complexstore.Complex{ID: complexID, Slug: "vibe", Name: "Vibe", IsActive: true}
	f.courts.courts = []*courtstore.Court{
		{ID: uuid.New(), ComplexID: complexID, Name: "Court 1", IsActive: true},
		{ID: uuid.New(), ComplexID: complexID, Name: "Retired Court", IsActive: false},
	}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "Retired Court") {
		t.Errorf("a court the grid will not offer must not be listed; got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Court 1") {
		t.Errorf("the active court must still be listed; got %s", w.Body.String())
	}
}

// mp_user_id is the MercadoPago collector id the payment path compares an
// incoming payment against to decide the money reached the right seller.
// Publishing it on an unauthenticated endpoint hands that check's expected
// value to anyone who asks; owner_id names a platform account a booking
// decision never needs.
func TestGetPublicWithholdsTheOwnerAndCollectorIdentifiers(t *testing.T) {
	f := newFixture(t)
	ownerID, mpUserID, token := uuid.New(), "1234567890", "APP_USR-secret"
	complex := complexstore.NewComplexForTest(uuid.New(), &token, nil)
	complex.OwnerID = ownerID
	complex.Slug = "vibe"
	complex.Name = "Vibe"
	complex.IsActive = true
	complex.MPUserID = &mpUserID
	f.store.complex = complex

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, leaked := range []string{"owner_id", ownerID.String(), "mp_user_id", mpUserID, token} {
		if strings.Contains(body, leaked) {
			t.Errorf("the public page must not carry %q; got %s", leaked, body)
		}
	}
	if !strings.Contains(body, `"payments_enabled":true`) {
		t.Errorf("the page still needs to know the venue can take a payment; got %s", body)
	}
}

// The availability check and the uniqueness constraint have to be asking the
// same question. They were not: SlugExists ignored soft-deleted complexes and
// the constraint does not, so a deleted venue's slug reported free and then
// failed on the insert — a 500 for input the owner could have corrected.
//
// The constraint is the authority, so the handler translates its refusal into
// the same field error the pre-check produces. That also covers the case the
// pre-check can never catch: another request taking the slug in between.
func TestCreateReportsADuplicateSlugAsAFieldErrorNotACrash(t *testing.T) {
	f := newFixture(t)
	f.store.slugTaken = false // the availability check says the slug is free
	f.store.insertErr = complexstore.ErrDuplicateSlug

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, validComplex))

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422 naming the field; got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "slug") {
		t.Errorf("the response must name the slug as the problem; got %s", w.Body.String())
	}
	// The frontend renders from the code, not from prose: a 422 that does not
	// carry it leaves the owner with an empty error.
	if !strings.Contains(w.Body.String(), "slug_taken") {
		t.Errorf("want the slug_taken code the frontend maps; got %s", w.Body.String())
	}
}

// The translation must be to that one constraint, not to every insert failure:
// a database that is down is not the owner's slug being wrong.
func TestCreateStillReportsOtherInsertFailuresAsServerErrors(t *testing.T) {
	f := newFixture(t)
	f.store.insertErr = errors.New("connection refused")

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, validComplex))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 for an unrelated insert failure; got %d (%s)", w.Code, w.Body.String())
	}
}

// The pre-check has to be asked about the slug that will actually be inserted,
// which is the normalised one — otherwise it clears a name nobody is storing.
func TestCreateChecksAvailabilityOfTheNormalisedSlug(t *testing.T) {
	f := newFixture(t)
	body := `{"name":"Vibe","slug":"Vibe Palermo","address":"a","city":"c","province":"p","phone":"1","cancellation_hours":24}`

	w := httptest.NewRecorder()
	f.handler.Create(w, ownerRequest(t, http.MethodPost, "/", uuid.New(), nil, nil, body))

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201; got %d (%s)", w.Code, w.Body.String())
	}
	if len(f.store.slugsChecked) != 1 {
		t.Fatalf("want exactly one availability check; got %v", f.store.slugsChecked)
	}
	if f.store.slugsChecked[0] != "vibe-palermo" {
		t.Errorf("availability was checked for %q; the insert uses %q",
			f.store.slugsChecked[0], f.store.inserted.Slug)
	}
}

// TestMercadoPagoStatusServesTheAppID pins the single source of truth for the
// MercadoPago application id: the client builds the authorize URL from what
// mp/status returns, so a client built with a different id can no longer send
// the seller through an app the API cannot exchange the code with ("the
// client_id does not match the original").
func TestMercadoPagoStatusServesTheAppID(t *testing.T) {
	f := newFixture(t)
	owner := uuid.New()
	complex := &complexstore.Complex{ID: uuid.New(), OwnerID: owner}

	w := httptest.NewRecorder()
	f.handler.MercadoPagoStatus(w, ownerRequest(t, http.MethodGet, "/", owner, complex, nil, ""))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d: %s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding body: %v", err)
	}
	if body["app_id"] != "app-123" {
		t.Errorf("app_id = %v, want app-123", body["app_id"])
	}
	if body["connected"] != false {
		t.Errorf("connected = %v, want false for a complex without credentials", body["connected"])
	}
}

// Once MercadoPago refuses to renew the connection the panel is told to ask for a
// new one, while payments still work and after they stopped. The credentials
// still decrypt after that, and must not read as connected.
func TestMercadoPagoStatusAsksForAReconnect(t *testing.T) {
	access, refresh := "access", "refresh"
	past, future := time.Now().Add(-time.Minute), time.Now().Add(time.Hour)
	for name, tc := range map[string]struct {
		endsAt               *time.Time
		connected, reconnect bool
	}{
		"working": {nil, true, false},
		"refused": {&future, true, true},
		"ended":   {&past, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			owner := uuid.New()
			complex := complexstore.NewComplexForTest(uuid.New(), &access, &refresh)
			complex.OwnerID, complex.MPConnectionEndsAt = owner, tc.endsAt

			w := httptest.NewRecorder()
			f.handler.MercadoPagoStatus(w, ownerRequest(t, http.MethodGet, "/", owner, complex, nil, ""))

			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("decoding body: %v", err)
			}
			if body["connected"] != tc.connected || body["reconnect_required"] != tc.reconnect {
				t.Errorf("connected = %v, reconnect_required = %v; want %v, %v",
					body["connected"], body["reconnect_required"], tc.connected, tc.reconnect)
			}
			if got := newPublicComplex(complex).PaymentsEnabled; got != tc.connected {
				t.Errorf("the public page's payments_enabled = %v, want %v", got, tc.connected)
			}
		})
	}
}

// The owner's description is plain text. Surrounding whitespace is trimmed
// before it is measured or stored, so what the owner typed is what the public
// page shows.
func TestUpdatePersistsTheTrimmedDescription(t *testing.T) {
	f := newFixture(t)
	complex := &complexstore.Complex{ID: uuid.New(), Name: "Vibe Palermo"}

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"description":"  Dos canchas techadas y bar.  "}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated == nil || f.store.updated.Description == nil {
		t.Fatalf("the description must be persisted; got %+v", f.store.updated)
	}
	if got := *f.store.updated.Description; got != "Dos canchas techadas y bar." {
		t.Errorf("want the trimmed description; got %q", got)
	}
}

// A blank description is no description: it clears the column to NULL rather
// than storing an empty string, and the owner's response says null.
func TestUpdateClearsTheDescriptionWhenBlank(t *testing.T) {
	f := newFixture(t)
	previous := "Texto anterior"
	complex := &complexstore.Complex{ID: uuid.New(), Name: "Vibe Palermo", Description: &previous}

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"description":"   "}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated == nil || f.store.updated.Description != nil {
		t.Errorf("a blank description must be stored as NULL; got %+v", f.store.updated)
	}
	if !strings.Contains(w.Body.String(), `"description":null`) {
		t.Errorf("the owner response must answer a cleared description as null; got %s", w.Body.String())
	}
}

// An omitted description is not a clear: a PUT that edits only the name leaves
// the stored text exactly as it was.
func TestUpdateKeepsTheDescriptionWhenOmitted(t *testing.T) {
	f := newFixture(t)
	previous := "Texto anterior"
	complex := &complexstore.Complex{ID: uuid.New(), Name: "Vibe Palermo", Description: &previous}

	w := httptest.NewRecorder()
	f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
		`{"name":"Vibe Palermo Norte"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	if f.store.updated == nil || f.store.updated.Description == nil || *f.store.updated.Description != previous {
		t.Errorf("an omitted description must keep its stored text; got %+v", f.store.updated)
	}
}

// The limit counts characters, the same measure the database CHECK uses, so
// accented text is not charged twice for its UTF-8 bytes.
func TestUpdateBoundsTheDescriptionInCharacters(t *testing.T) {
	tests := []struct {
		name        string
		description string
		wantStatus  int
	}{
		{name: "one character over the limit", description: strings.Repeat("a", descriptionMaxLen+1), wantStatus: http.StatusUnprocessableEntity},
		{name: "accented text at the limit", description: strings.Repeat("ñ", descriptionMaxLen), wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			complex := &complexstore.Complex{ID: uuid.New(), Name: "Vibe Palermo"}

			w := httptest.NewRecorder()
			f.handler.Update(w, ownerRequest(t, http.MethodPatch, "/", uuid.New(), complex, nil,
				`{"description":"`+tt.description+`"}`))

			if w.Code != tt.wantStatus {
				t.Fatalf("want %d; got %d (%s)", tt.wantStatus, w.Code, w.Body.String())
			}
			if tt.wantStatus == http.StatusUnprocessableEntity {
				if !strings.Contains(w.Body.String(), "description") {
					t.Errorf("the rejection must name description; got %s", w.Body.String())
				}
				if f.store.updated != nil {
					t.Errorf("an over-limit description must not reach the store; got %+v", f.store.updated)
				}
			}
		})
	}
}

// The storefront shows the owner's description when there is one.
func TestGetPublicCarriesTheDescriptionWhenSet(t *testing.T) {
	f := newFixture(t)
	text := "Dos canchas techadas y bar."
	f.store.complex = &complexstore.Complex{ID: uuid.New(), Slug: "vibe", Name: "Vibe", IsActive: true, Description: &text}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	var body struct {
		Complex map[string]any `json:"complex"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("public body is not valid JSON: %v", err)
	}
	if got := body.Complex["description"]; got != text {
		t.Errorf("want the public description %q; got %v", text, got)
	}
}

// A venue with no description has no description key in the public payload,
// because the storefront projection omits empty optional fields.
func TestGetPublicOmitsTheDescriptionWhenUnset(t *testing.T) {
	f := newFixture(t)
	f.store.complex = &complexstore.Complex{ID: uuid.New(), Slug: "vibe", Name: "Vibe", IsActive: true}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r = withSlug(r, "vibe")

	w := httptest.NewRecorder()
	f.handler.GetPublic(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200; got %d (%s)", w.Code, w.Body.String())
	}
	var body struct {
		Complex map[string]any `json:"complex"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("public body is not valid JSON: %v", err)
	}
	if v, present := body.Complex["description"]; present {
		t.Errorf("an unset description must be omitted from the public payload; got %v", v)
	}
}
