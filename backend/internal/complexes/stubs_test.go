package complexes

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/getsentry/sentry-go"
	"github.com/stodulski/vibe-server/internal/audit"
	authstore "github.com/stodulski/vibe-server/internal/auth/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
	"github.com/stodulski/vibe-server/internal/storage"
)

type stubStore struct {
	owned     []*complexstore.Complex
	complex   *complexstore.Complex
	schedules []*complexstore.Schedule
	slugTaken bool
	slugErr   error
	getErr    error
	insertErr error

	// gone is the deleted complex GetGoneBySlug reports, nil for none; goneErr
	// is its failure, if any.
	gone    *complexstore.GoneComplex
	goneErr error

	// slugsWithPrefix are extra taken variants SlugsWithPrefix reports.
	slugsWithPrefix []string
	// slugsChecked is every slug SlugExists was asked about, in order.
	slugsChecked []string

	inserted          *complexstore.Complex
	updated           *complexstore.Complex
	updateErr         error
	softDeleted       *uuid.UUID
	courtsDeactivated int
	softDeleteErr     error
	upsertedSchedule  []*complexstore.Schedule
	mpCredentials     *struct {
		access, refresh, user string
		expiresIn             int
	}
	mpCleared *uuid.UUID
	// connectErr and disconnectErr stand in for the store's own refusal
	// (complexstore.ErrActiveBookings) — the guard runs inside the store's
	// transaction, so the unit tests can only prove what the service and the
	// handler do with it; the integration tests prove the guard itself.
	connectErr    error
	disconnectErr error

	// allSlugs and needingRefresh back the two reads that exist for other
	// modules and for the OAuth refresh sweep. hubs and cities back the city hub
	// reads.
	allSlugs       []complexstore.ComplexSlug
	needingRefresh []*complexstore.Complex
	hubs           []complexstore.HubComplex
	cities         []complexstore.HubCity
}

func (s *stubStore) GetByOwner(context.Context, uuid.UUID) ([]*complexstore.Complex, error) {
	return s.owned, s.getErr
}

func (s *stubStore) GetBySlug(context.Context, string) (*complexstore.Complex, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.complex, nil
}

func (s *stubStore) GetGoneBySlug(context.Context, string) (*complexstore.GoneComplex, error) {
	if s.goneErr != nil {
		return nil, s.goneErr
	}
	if s.gone == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.gone, nil
}

func (s *stubStore) GetSchedules(context.Context, uuid.UUID) ([]*complexstore.Schedule, error) {
	return s.schedules, nil
}

func (s *stubStore) Insert(_ context.Context, c *complexstore.Complex) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	c.ID = uuid.New()
	// The column default (is_active DEFAULT true), which the real insert returns.
	c.IsActive = true
	s.inserted = c
	return nil
}

func (s *stubStore) Update(_ context.Context, c *complexstore.Complex, _ *int) error {
	if s.updateErr != nil {
		return s.updateErr
	}
	s.updated = c
	return nil
}

func (s *stubStore) SoftDeleteCascade(_ context.Context, id uuid.UUID) (int, error) {
	s.softDeleted = &id
	return s.courtsDeactivated, s.softDeleteErr
}

// SlugExists records what it was asked. The stub used to discard the slug, so
// a test could not tell a check made against the normalised slug the handler
// is about to insert from one made against the raw input — or from no check at
// all that happened to return the right answer.
func (s *stubStore) SlugExists(_ context.Context, slug string) (bool, error) {
	s.slugsChecked = append(s.slugsChecked, slug)
	return s.slugTaken, s.slugErr
}

func (s *stubStore) SlugsWithPrefix(_ context.Context, base string) ([]string, error) {
	if s.slugTaken {
		return append([]string{base}, s.slugsWithPrefix...), s.slugErr
	}
	return s.slugsWithPrefix, s.slugErr
}

func (s *stubStore) UpsertSchedule(_ context.Context, sc *complexstore.Schedule) error {
	s.upsertedSchedule = append(s.upsertedSchedule, sc)
	return nil
}

func (s *stubStore) UpdateMPCredentials(_ context.Context, _ uuid.UUID, access, refresh, user string, expiresIn int) error {
	s.mpCredentials = &struct {
		access, refresh, user string
		expiresIn             int
	}{access, refresh, user, expiresIn}
	return nil
}

func (s *stubStore) ConnectMPCredentials(ctx context.Context, id uuid.UUID, access, refresh, user string, expiresIn int) error {
	if s.connectErr != nil {
		return s.connectErr
	}
	return s.UpdateMPCredentials(ctx, id, access, refresh, user, expiresIn)
}

func (s *stubStore) RecordMPConnectionEnd(context.Context, uuid.UUID, int, time.Time) (bool, error) {
	return true, nil
}

func (s *stubStore) DisconnectMPCredentials(_ context.Context, id uuid.UUID) error {
	if s.disconnectErr != nil {
		return s.disconnectErr
	}
	s.mpCleared = &id
	return nil
}

func (s *stubStore) GetByID(context.Context, uuid.UUID) (*complexstore.Complex, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.complex, nil
}

func (s *stubStore) GetAllSlugs(context.Context) ([]complexstore.ComplexSlug, error) {
	return s.allSlugs, s.getErr
}

func (s *stubStore) ListActiveComplexesForHubs(context.Context) ([]complexstore.HubComplex, error) {
	return s.hubs, s.getErr
}

func (s *stubStore) ListComplexCitiesForHubs(context.Context) ([]complexstore.HubCity, error) {
	return s.cities, s.getErr
}

func (s *stubStore) ListComplexesNeedingMPRefresh(context.Context) ([]*complexstore.Complex, error) {
	return s.needingRefresh, s.getErr
}

// stubOAuth stands in for the MercadoPago OAuth client the refresh sweep uses.
type stubOAuth struct {
	tokens *mp.OAuthTokens
	err    error
	calls  int
}

func (o *stubOAuth) RefreshOAuthToken(context.Context, string) (*mp.OAuthTokens, error) {
	o.calls++
	if o.err != nil {
		return nil, o.err
	}
	return o.tokens, nil
}

type stubCourts struct {
	courts []*courtstore.Court
	prices []*courtstore.CourtPrice
}

func (c *stubCourts) GetByComplex(context.Context, uuid.UUID) ([]*courtstore.Court, error) {
	return c.courts, nil
}

func (c *stubCourts) GetPricesByCourtIDs(context.Context, []uuid.UUID) ([]*courtstore.CourtPrice, error) {
	return c.prices, nil
}

type stubBookings struct {
	hasActive bool
	// hasOwnerBookings answers HasBookingsOtherThanUnpaidHolds.
	hasOwnerBookings bool
	err              error
	cancelled        *uuid.UUID
}

func (b *stubBookings) HasBookingsOtherThanUnpaidHolds(context.Context, uuid.UUID) (bool, error) {
	return b.hasOwnerBookings, b.err
}

func (b *stubBookings) HasActiveBookings(context.Context, uuid.UUID) (bool, error) {
	return b.hasActive, b.err
}

func (b *stubBookings) CancelFutureByComplex(_ context.Context, id uuid.UUID) error {
	b.cancelled = &id
	return nil
}

type stubPayments struct {
	tokens *mp.OAuthTokens
	err    error

	// calls and gotVerifier record what the exchange was asked to do, so a
	// test can prove an exchange did not happen, or which verifier it used.
	calls       int
	gotVerifier string
}

func (p *stubPayments) ExchangeOAuthCode(_ context.Context, _, _, codeVerifier string) (*mp.OAuthTokens, error) {
	p.calls++
	p.gotVerifier = codeVerifier
	if p.err != nil {
		return nil, p.err
	}
	return p.tokens, nil
}

type stubStorage struct {
	uploadURL, publicURL string
	err                  error
	deletedKeys          []string

	// signedKey and signedContentType record what the handler actually asked to
	// be signed. The stub used to discard every argument, so a test could not
	// tell a URL signed for the caller's declared type from one signed for a
	// hardcoded webp — and the handler hardcoded webp for both the key's
	// extension and the signed type while validating three.
	signedKey         string
	signedContentType string

	// putKeys records server-side uploads. Nothing in this package makes one;
	// see PutObject below.
	putKeys []string
}

func (s *stubStorage) GeneratePresignedPUT(_ context.Context, key, contentType string, _ int64, _ time.Duration) (string, string, error) {
	s.signedKey, s.signedContentType = key, contentType
	if s.err != nil {
		return "", "", s.err
	}
	return s.uploadURL, s.publicURL, nil
}

// PutObject and GeneratePresignedGET are the private-bucket half of
// storage.ObjectStorage. No complexes route uses either — image uploads go
// through the presigned PUT above — so they are here to satisfy the interface
// and record enough that a future caller in this package cannot use them
// silently.
func (s *stubStorage) PutObject(_ context.Context, obj storage.Object) error {
	s.putKeys = append(s.putKeys, obj.Key)
	return s.err
}

func (s *stubStorage) GeneratePresignedGET(_ context.Context, key, _ string, _ time.Duration) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	return "https://cdn.example/signed/" + key, nil
}

func (s *stubStorage) DeleteObject(_ context.Context, key string) error {
	s.deletedKeys = append(s.deletedKeys, key)
	return nil
}

func (s *stubStorage) KeyFromPublicURL(url string) (string, bool) {
	const prefix = "https://cdn.example/"
	if strings.HasPrefix(url, prefix) {
		return strings.TrimPrefix(url, prefix), true
	}
	return "", false
}

type stubRecorder struct{ entries []audit.Entry }

func (r *stubRecorder) Record(e audit.Entry) { r.entries = append(r.entries, e) }

// stubHolds records which complex had its unpaid storefront bookings released,
// and whether the credentials were still there at that moment.
type stubHolds struct {
	store        *stubStore
	err          error
	released     []uuid.UUID
	clearedFirst bool
}

func (h *stubHolds) ReleaseUnpaidHolds(_ context.Context, complexID uuid.UUID) error {
	h.released = append(h.released, complexID)
	h.clearedFirst = h.store.mpCleared != nil
	return h.err
}

type fixture struct {
	handler  *Handler
	service  *Service
	store    *stubStore
	courts   *stubCourts
	bookings *stubBookings
	holds    *stubHolds
	payments *stubPayments
	attempts *MPOAuthAttempts
	oauth    *stubOAuth
	storage  *stubStorage
	audit    *stubRecorder
	notify   *stubMPNotifier
	notices  *stubRefreshNotices
	logs     *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{
		store:    &stubStore{},
		courts:   &stubCourts{},
		bookings: &stubBookings{},
		payments: &stubPayments{},
		attempts: NewMPOAuthAttempts(nil, "test"),
		oauth:    &stubOAuth{},
		storage:  &stubStorage{uploadURL: "https://cdn.example/upload", publicURL: "https://cdn.example/logo.png"},
		audit:    &stubRecorder{},
		notify:   &stubMPNotifier{},
		notices:  &stubRefreshNotices{told: map[uuid.UUID]string{}},
		logs:     &bytes.Buffer{},
	}
	// The production log bridge, so a test that binds a Sentry client sees
	// every event a failure produces: the alert and any bridged log line.
	logger := slog.New(sentryx.NewHandler(slog.NewTextHandler(f.logs, nil), sentry.CurrentHub()))
	responder := httpx.NewResponder(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	cfg := Config{FrontendURL: "https://vibe.test", MPAppID: "app-123"}
	f.service = NewService(Dependencies{
		Store: f.store,
		// Left nil and closed by SetCourts below, exactly as cmd/api does it:
		// the court service does not exist when this one is built.
		Courts:         nil,
		Bookings:       f.bookings,
		Payments:       f.payments,
		Attempts:       f.attempts,
		OAuth:          f.oauth,
		Storage:        f.storage,
		Audit:          f.audit,
		Logger:         logger,
		Run:            func(fn func()) { fn() }, // run background work inline so tests can observe it
		Notify:         f.notify,
		RefreshNotices: f.notices,
	}, cfg)
	f.service.SetCourts(f.courts)
	f.holds = &stubHolds{store: f.store}
	f.service.SetHoldReleaser(f.holds)
	f.handler = NewHandler(f.service, responder, cfg)
	return f
}

// ownerRequest builds a request from an authenticated owner. Pass a non-nil
// complexID to also put the owned complex in context, as the ownership
// middleware does.
func ownerRequest(t *testing.T, method, target string, ownerID uuid.UUID, complex *complexstore.Complex, params map[string]string, body string) *http.Request {
	t.Helper()

	var r *http.Request
	if body == "" {
		r = httptest.NewRequestWithContext(t.Context(), method, target, nil)
	} else {
		r = httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}

	r = httpx.ContextSetUser(r, &authstore.User{ID: ownerID, Role: "owner"})
	if complex != nil {
		r = httpx.ContextSetComplex(r, complex)
	}
	for k, v := range params {
		r.SetPathValue(k, v)
	}
	return r
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not valid JSON: %v\n%s", err, w.Body.String())
	}
	return body
}

// withSlug binds the {slug} path parameter, as the router does for the public
// complex route.
func withSlug(r *http.Request, slug string) *http.Request {
	r.SetPathValue("slug", slug)
	return r
}
