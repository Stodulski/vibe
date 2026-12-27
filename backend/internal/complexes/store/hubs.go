package store

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/data"
)

// HubComplex is one live, switched-on complex as a city hub lists it: the public
// fields a listing shows, and the sport of each of its switched-on courts.
type HubComplex struct {
	ID       uuid.UUID
	Name     string
	Slug     string
	Address  string
	City     string
	Province string
	CoverURL *string
	LogoURL  *string
	IsActive bool
	// Latitude and Longitude are where the owner placed the complex; nil when it has
	// no coordinates.
	Latitude  *float64
	Longitude *float64
	// CourtSports has one entry per switched-on court, sorted by sport, so a
	// sport's court count is how many times it appears.
	CourtSports []string
	// IndoorCourtSports is CourtSports for the indoor (techada) courts only.
	IndoorCourtSports []string
	// MinHourlyPrice is the lowest priced band of a switched-on court, in centavos
	// per hour; nil when no band is priced.
	MinHourlyPrice *int
	// Amenities are the complex's amenity keys, never nil.
	Amenities []string
	UpdatedAt time.Time
}

// accentFold maps the accented letters a city name can carry onto their base
// letter. It runs after lowercasing, so only lowercase forms are listed.
var accentFold = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c",
)

// CitySlug is the URL form of a city: lowercase, accents removed, a run of spaces
// or hyphens joined into one hyphen, and every other character dropped. A city
// hub is keyed by it, and so is the link from a complex page back to its hub, so
// "Vicente López", "vicente-lopez" and "VICENTE LÓPEZ" name the same hub.
func CitySlug(city string) string {
	folded := accentFold.Replace(strings.ToLower(strings.TrimSpace(city)))

	var b strings.Builder
	pendingDash := false
	for _, r := range folded {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteRune(r)
		case r == '-' || unicode.IsSpace(r):
			pendingDash = true
		}
	}
	return b.String()
}

// ListActiveComplexesForHubs returns every live, switched-on complex connected to
// MercadoPago, ordered by city then name. Callers group the rows by city; see db/queries/hubs.sql for
// why the city match is not done in SQL.
func (m *Store) ListActiveComplexesForHubs(ctx context.Context) ([]HubComplex, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.Q.ListActiveComplexesForHubs(ctx)
	if err != nil {
		return nil, err
	}

	complexes := make([]HubComplex, 0, len(rows))
	for _, row := range rows {
		complexes = append(complexes, HubComplex{
			ID:                data.PgToUUID(row.ID),
			Name:              row.Name,
			Slug:              row.Slug,
			Address:           row.Address,
			City:              row.City,
			Province:          row.Province,
			CoverURL:          data.PgToTextPtr(row.CoverUrl),
			LogoURL:           data.PgToTextPtr(row.LogoUrl),
			IsActive:          row.IsActive,
			Latitude:          data.PgToFloat8Ptr(row.Latitude),
			Longitude:         data.PgToFloat8Ptr(row.Longitude),
			CourtSports:       row.CourtSports,
			IndoorCourtSports: row.IndoorCourtSports,
			MinHourlyPrice:    minHourlyPriceOf(row.MinHourlyPrice),
			Amenities:         amenitiesOf(row.Amenities),
			UpdatedAt:         data.PgToTime(row.UpdatedAt),
		})
	}
	return complexes, nil
}

// minHourlyPriceOf reads the query's 0, which stands for no priced band, as nil.
func minHourlyPriceOf(price int32) *int {
	if price <= 0 {
		return nil
	}
	p := int(price)
	return &p
}

// amenitiesOf returns the amenity keys as a non-nil list.
func amenitiesOf(amenities []string) []string {
	if amenities == nil {
		return []string{}
	}
	return amenities
}

// HubCity is a city a complex was ever recorded in, with the province it names. It
// carries nothing else, so a deleted complex's name, address and owner stay unread.
type HubCity struct {
	City     string
	Province string
}

// ListComplexCitiesForHubs returns the distinct city and province of every complex,
// switched-off and soft-deleted ones included, so a city keeps its hub after its
// last switched-on complex goes. See db/queries/hubs.sql.
func (m *Store) ListComplexCitiesForHubs(ctx context.Context) ([]HubCity, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.Q.ListComplexCitiesForHubs(ctx)
	if err != nil {
		return nil, err
	}

	cities := make([]HubCity, 0, len(rows))
	for _, row := range rows {
		cities = append(cities, HubCity{City: row.City, Province: row.Province})
	}
	return cities, nil
}
