//go:build integration

package store_test

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
	sqldb "github.com/stodulski/vibe-server/internal/db"
)

// TestIntegration_ListActiveComplexesForHubsKeepsOnlyLiveSwitchedOnComplexes
// proves the hub read against a real database: a complex that is switched off,
// soft-deleted or not connected to MercadoPago is absent, and a complex's court
// sports come only from its switched-on, live courts, one entry per court.
func TestIntegration_ListActiveComplexesForHubsKeepsOnlyLiveSwitchedOnComplexes(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := context.Background()

	// The hub read is the concrete store's method, not the ComplexStore
	// interface's, so the test builds the store the same way stores.New does.
	store := &complexstore.Store{DB: f.DB, Q: sqldb.New(f.DB)}

	live := insertHubComplex(ctx, t, f, "Club Live", "Banfield", true)
	off := insertHubComplex(ctx, t, f, "Club Off", "Banfield", false)
	gone := insertHubComplex(ctx, t, f, "Club Gone", "Banfield", true)
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET deleted_at = now() WHERE id = $1`, gone); err != nil {
		t.Fatalf("soft-deleting a complex: %v", err)
	}
	unpaid := insertHubComplex(ctx, t, f, "Club Sin MP", "Banfield", true)
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET mp_access_token = NULL WHERE id = $1`, unpaid); err != nil {
		t.Fatalf("disconnecting a complex from MercadoPago: %v", err)
	}
	dropped := insertHubComplex(ctx, t, f, "Club MP Caido", "Banfield", true)
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET mp_connection_ends_at = now() WHERE id = $1`, dropped); err != nil {
		t.Fatalf("flagging a complex MercadoPago dropped: %v", err)
	}

	insertHubCourt(ctx, t, f, live, "Cancha 1", "padel", true)
	outdoor := insertHubCourt(ctx, t, f, live, "Cancha 2", "padel", true)
	if _, err := f.DB.Exec(ctx, `UPDATE courts SET court_type = 'outdoor' WHERE id = $1`, outdoor); err != nil {
		t.Fatalf("making a court outdoor: %v", err)
	}
	insertHubCourt(ctx, t, f, live, "Cancha 3", "tennis", true)
	off4 := insertHubCourt(ctx, t, f, live, "Cancha 4", "soccer", false)
	softDeleted := insertHubCourt(ctx, t, f, live, "Cancha 5", "hockey", true)
	if _, err := f.DB.Exec(ctx, `UPDATE courts SET deleted_at = now() WHERE id = $1`, softDeleted); err != nil {
		t.Fatalf("soft-deleting a court: %v", err)
	}

	// Prices: a zero band is not a price; the lowest positive band across the
	// switched-on courts wins; a switched-off court's price does not count.
	for _, band := range []struct {
		court uuid.UUID
		price int
		day   string
	}{{outdoor, 0, "monday"}, {outdoor, 450000, "tuesday"}, {off4, 100000, "monday"}} {
		if _, err := f.DB.Exec(ctx, `INSERT INTO court_prices (court_id, price, day_type) VALUES ($1, $2, $3::day_of_week)`, band.court, band.price, band.day); err != nil {
			t.Fatalf("inserting a court price: %v", err)
		}
	}
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET amenities = '{birthdays,parking}' WHERE id = $1`, live); err != nil {
		t.Fatalf("setting amenities: %v", err)
	}

	const logo = "https://cdn.example.test/club-live-logo.png"
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET logo_url = $2 WHERE id = $1`, live, logo); err != nil {
		t.Fatalf("setting the live complex's logo: %v", err)
	}

	rows, err := store.ListActiveComplexesForHubs(ctx)
	if err != nil {
		t.Fatalf("ListActiveComplexesForHubs: %v", err)
	}

	byID := make(map[uuid.UUID]complexstore.HubComplex, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	if _, ok := byID[off]; ok {
		t.Error("a switched-off complex was listed for its city hub")
	}
	if _, ok := byID[gone]; ok {
		t.Error("a soft-deleted complex was listed for its city hub")
	}
	if _, ok := byID[unpaid]; ok {
		t.Error("a complex without MercadoPago connected was listed for its city hub")
	}

	got, ok := byID[live]
	if !ok {
		t.Fatal("the live, switched-on complex was not listed")
	}
	if got.City != "Banfield" || got.Name != "Club Live" {
		t.Errorf("listed the complex as %q in %q; want Club Live in Banfield", got.Name, got.City)
	}
	if got.Province != "Buenos Aires" {
		t.Errorf("province = %q; want Buenos Aires", got.Province)
	}
	if got.CoverURL != nil {
		t.Errorf("cover_url = %q; want nil, the complex has none", *got.CoverURL)
	}
	if got.LogoURL == nil || *got.LogoURL != logo {
		t.Errorf("logo_url = %v; want %q", got.LogoURL, logo)
	}
	// One entry per switched-on court: both padel courts and the tennis court.
	// The switched-off and the soft-deleted court contribute nothing.
	if want := []string{"padel", "padel", "tennis"}; !slices.Equal(got.CourtSports, want) {
		t.Errorf("court sports = %v; want %v", got.CourtSports, want)
	}
	// The indoor ones only: one padel court (the other is outdoor) and the tennis court.
	if want := []string{"padel", "tennis"}; !slices.Equal(got.IndoorCourtSports, want) {
		t.Errorf("indoor court sports = %v; want %v", got.IndoorCourtSports, want)
	}
	if got.MinHourlyPrice == nil || *got.MinHourlyPrice != 450000 {
		t.Errorf("min hourly price = %v; want 450000, the lowest positive band", got.MinHourlyPrice)
	}
	if want := []string{"birthdays", "parking"}; !slices.Equal(got.Amenities, want) {
		t.Errorf("amenities = %v; want %v", got.Amenities, want)
	}
}

// TestIntegration_ListComplexCitiesForHubsKeepsEveryCityAComplexWasEverIn proves
// the city read against a real database: a city stays listed whether its complex
// is live, switched off or soft-deleted, each city is listed once, and only the
// city and province come back.
func TestIntegration_ListComplexCitiesForHubsKeepsEveryCityAComplexWasEverIn(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := context.Background()

	store := &complexstore.Store{DB: f.DB, Q: sqldb.New(f.DB)}

	insertHubComplex(ctx, t, f, "Club Live", "Villa Test Live", true)
	insertHubComplex(ctx, t, f, "Club Live Two", "Villa Test Live", true)
	insertHubComplex(ctx, t, f, "Club Off", "Villa Test Off", false)
	gone := insertHubComplex(ctx, t, f, "Club Gone", "Villa Test Gone", true)
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET deleted_at = now() WHERE id = $1`, gone); err != nil {
		t.Fatalf("soft-deleting a complex: %v", err)
	}

	cities, err := store.ListComplexCitiesForHubs(ctx)
	if err != nil {
		t.Fatalf("ListComplexCitiesForHubs: %v", err)
	}

	count := make(map[string]int)
	for _, c := range cities {
		count[c.City]++
		if c.City == "Villa Test Live" && c.Province != "Buenos Aires" {
			t.Errorf("province of %q = %q; want Buenos Aires", c.City, c.Province)
		}
	}
	for _, city := range []string{"Villa Test Live", "Villa Test Off", "Villa Test Gone"} {
		if count[city] != 1 {
			t.Errorf("%q listed %d times; want once", city, count[city])
		}
	}
}

// insertHubComplex inserts a complex in the given city, owned by a fresh owner
// (a complex's owner may hold only one live complex), and returns its id. It is
// connected to MercadoPago, as a complex the hubs list must be.
func insertHubComplex(ctx context.Context, t *testing.T, f *datatest.Fixture, name, city string, active bool) uuid.UUID {
	t.Helper()

	var owner uuid.UUID
	if err := f.DB.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name, phone, role, email_verified)
		VALUES ($1, $2, 'Owner', 'Hub', '+5491100000000', 'owner', true)
		RETURNING id`,
		"hub-owner-"+uuid.NewString()+"@example.test", []byte("not-a-real-hash"),
	).Scan(&owner); err != nil {
		t.Fatalf("creating owner for %s: %v", name, err)
	}

	var id uuid.UUID
	if err := f.DB.QueryRow(ctx, `
		INSERT INTO complexes (owner_id, name, slug, address, city, province, phone, is_active, mp_access_token)
		VALUES ($1, $2, $3, 'Av. Siempreviva 742', $4, 'Buenos Aires', '+5491100000001', $5, 'sealed-test-token')
		RETURNING id`,
		owner, name, "hub-"+uuid.NewString(), city, active,
	).Scan(&id); err != nil {
		t.Fatalf("creating complex %s: %v", name, err)
	}
	return id
}

// insertHubCourt inserts a court of the given sport under a complex and returns
// its id.
func insertHubCourt(ctx context.Context, t *testing.T, f *datatest.Fixture, complexID uuid.UUID, name, sport string, active bool) uuid.UUID {
	t.Helper()

	var id uuid.UUID
	if err := f.DB.QueryRow(ctx, `
		INSERT INTO courts (complex_id, name, sport, is_active)
		VALUES ($1, $2, $3::sport_type, $4)
		RETURNING id`,
		complexID, name, sport, active,
	).Scan(&id); err != nil {
		t.Fatalf("creating court %s: %v", name, err)
	}
	return id
}

// TestIntegration_ListActiveComplexesForHubsCarriesTheComplexCoordinates proves
// the hub read returns each complex's stored coordinates and nil for a complex
// that has none, which is what the hub index averages per city.
func TestIntegration_ListActiveComplexesForHubsCarriesTheComplexCoordinates(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := context.Background()
	store := &complexstore.Store{DB: f.DB, Q: sqldb.New(f.DB)}

	placed := insertHubComplex(ctx, t, f, "Club Placed", "Rosario", true)
	bare := insertHubComplex(ctx, t, f, "Club Bare", "Rosario", true)
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET latitude = -32.9442, longitude = -60.6505 WHERE id = $1`, placed); err != nil {
		t.Fatalf("placing a complex: %v", err)
	}

	rows, err := store.ListActiveComplexesForHubs(ctx)
	if err != nil {
		t.Fatalf("ListActiveComplexesForHubs: %v", err)
	}
	byID := make(map[uuid.UUID]complexstore.HubComplex, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	if got := byID[placed]; got.Latitude == nil || got.Longitude == nil || *got.Latitude != -32.9442 || *got.Longitude != -60.6505 {
		t.Errorf("placed complex coordinates = %v, %v; want -32.9442, -60.6505", got.Latitude, got.Longitude)
	}
	if got := byID[bare]; got.Latitude != nil || got.Longitude != nil {
		t.Errorf("complex without coordinates = %v, %v; want nil, nil", got.Latitude, got.Longitude)
	}
}
