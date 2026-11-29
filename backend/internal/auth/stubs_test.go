package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/stodulski/vibe-server/internal/audit"
	authstore "github.com/stodulski/vibe-server/internal/auth/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/googleid"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/notifications"
)

type stubUsers struct {
	mu sync.Mutex

	byEmail map[string]*authstore.User
	byID    map[uuid.UUID]*authstore.User

	getErr    error
	insertErr error
	// updatePasswordErr fails the credential reset a Google claim of an
	// unverified account must persist before any session starts.
	updatePasswordErr error
	// deleteErr fails the account delete, the way a foreign key that still
	// points at one of the owner's complexes did in production.
	deleteErr error
	// updateErr fails the account write PUT /auth/me and ConfirmEmailChange
	// both make, so a test can drive a transient store failure on exactly
	// that step rather than only on the read that precedes it.
	updateErr error

	inserted *authstore.User
	// updated is the account as Update was asked to persist it. The stub used to
	// take the argument and drop it, which made every field this handler writes
	// unobservable — a phone number could be mangled on the way through and
	// every test still passed.
	updated         *authstore.User
	deleted         *uuid.UUID
	verified        *uuid.UUID
	passwordUpdated *uuid.UUID
	// passwordHash is the hash the last credential reset persisted, so a test
	// can check which password bytes it was made from.
	passwordHash    []byte
	failedIncrement int
	failedReset     int
}

func newStubUsers() *stubUsers {
	return &stubUsers{byEmail: map[string]*authstore.User{}, byID: map[uuid.UUID]*authstore.User{}}
}

func (s *stubUsers) add(u *authstore.User) *stubUsers {
	s.byEmail[strings.ToLower(u.Email)] = u
	s.byID[u.ID] = u
	return s
}

func (s *stubUsers) GetByEmail(_ context.Context, email string) (*authstore.User, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if u, ok := s.byEmail[strings.ToLower(email)]; ok {
		return u, nil
	}
	return nil, data.ErrRecordNotFound
}

func (s *stubUsers) GetByID(_ context.Context, id uuid.UUID) (*authstore.User, error) {
	if u, ok := s.byID[id]; ok {
		return u, nil
	}
	return nil, data.ErrRecordNotFound
}

func (s *stubUsers) Insert(_ context.Context, u *authstore.User) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	// The handler detects a taken address from the unique-constraint error the
	// database raises, not from a pre-read — which is what makes registration
	// race-free. The stub has to behave the same way.
	if _, taken := s.byEmail[strings.ToLower(u.Email)]; taken {
		return authstore.ErrDuplicateEmail
	}
	u.ID = uuid.New()
	s.inserted = u
	s.add(u)
	return nil
}

func (s *stubUsers) Update(_ context.Context, u *authstore.User) error {
	if s.updateErr != nil {
		return s.updateErr
	}
	// Copy, so a later mutation by the handler cannot rewrite what the test
	// observes as having been persisted.
	stored := *u
	s.updated = &stored
	s.add(u)
	return nil
}

func (s *stubUsers) Delete(_ context.Context, id uuid.UUID) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	s.deleted = &id
	return nil
}

func (s *stubUsers) IncrementFailedAttempts(context.Context, uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failedIncrement++
	return nil
}

func (s *stubUsers) ResetFailedAttempts(context.Context, uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failedReset++
	return nil
}

func (s *stubUsers) SetEmailVerified(_ context.Context, id uuid.UUID) error {
	s.verified = &id
	// Like the database, the flag is what the next read of the account sees.
	if u, ok := s.byID[id]; ok {
		u.EmailVerified = true
	}
	return nil
}

func (s *stubUsers) UpdatePassword(_ context.Context, id uuid.UUID, hash []byte) error {
	if s.updatePasswordErr != nil {
		return s.updatePasswordErr
	}
	s.passwordUpdated = &id
	s.passwordHash = hash
	return nil
}

type stubTokens struct {
	stored    map[string]*authstore.RefreshToken
	used      map[string]*authstore.RefreshToken
	deleted   [][]byte
	allWiped  []uuid.UUID
	markedUse [][]byte
	// insertErr fails the write of a replacement refresh token, so a test can
	// drive the transient store failure that used to leave the client holding a
	// token already marked spent.
	insertErr error
}

func newStubTokens() *stubTokens {
	return &stubTokens{stored: map[string]*authstore.RefreshToken{}, used: map[string]*authstore.RefreshToken{}}
}

func (s *stubTokens) InsertRefreshToken(_ context.Context, userID uuid.UUID, hash []byte, ttl time.Duration) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	s.stored[string(hash)] = &authstore.RefreshToken{UserID: userID, ExpiresAt: time.Now().Add(ttl)}
	return nil
}

func (s *stubTokens) GetRefreshToken(_ context.Context, hash []byte) (*authstore.RefreshToken, error) {
	if t, ok := s.stored[string(hash)]; ok {
		return t, nil
	}
	return nil, data.ErrRecordNotFound
}

func (s *stubTokens) GetUsedRefreshToken(_ context.Context, hash []byte) (*authstore.RefreshToken, error) {
	if t, ok := s.used[string(hash)]; ok {
		return t, nil
	}
	return nil, data.ErrRecordNotFound
}

func (s *stubTokens) MarkRefreshTokenUsed(_ context.Context, hash []byte) error {
	s.markedUse = append(s.markedUse, hash)
	if t, ok := s.stored[string(hash)]; ok {
		t.UsedAt = time.Now()
		s.used[string(hash)] = t
		delete(s.stored, string(hash))
	}
	return nil
}

// ageUsedTokens backdates every spent token by d, so a test can present one
// again from outside the concurrent-refresh grace window.
func (s *stubTokens) ageUsedTokens(d time.Duration) {
	for _, t := range s.used {
		t.UsedAt = t.UsedAt.Add(-d)
	}
}

func (s *stubTokens) DeleteRefreshToken(_ context.Context, hash []byte) error {
	s.deleted = append(s.deleted, hash)
	delete(s.stored, string(hash))
	return nil
}

func (s *stubTokens) DeleteAllForUser(_ context.Context, userID uuid.UUID) error {
	s.allWiped = append(s.allWiped, userID)
	return nil
}

type stubVerifications struct {
	tokens    map[string]*authstore.EmailVerificationToken
	inserted  int
	cooldowns int
	deleted   []uuid.UUID
	insertErr error
	// consumedElsewhere makes the delete find nothing, as when a concurrent
	// request with the same link deleted the token first.
	consumedElsewhere bool
}

func newStubVerifications() *stubVerifications {
	return &stubVerifications{tokens: map[string]*authstore.EmailVerificationToken{}}
}

func (s *stubVerifications) Insert(_ context.Context, userID uuid.UUID, hash []byte) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	s.inserted++
	s.tokens[string(hash)] = &authstore.EmailVerificationToken{UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}
	return nil
}

func (s *stubVerifications) InsertWithCooldown(ctx context.Context, userID uuid.UUID, hash []byte) error {
	s.cooldowns++
	return s.Insert(ctx, userID, hash)
}

func (s *stubVerifications) GetByHash(_ context.Context, hash []byte) (*authstore.EmailVerificationToken, error) {
	if t, ok := s.tokens[string(hash)]; ok {
		return t, nil
	}
	return nil, data.ErrRecordNotFound
}

func (s *stubVerifications) DeleteByUser(_ context.Context, userID uuid.UUID) (int64, error) {
	s.deleted = append(s.deleted, userID)
	// Like the store, a consumed link is gone: presenting it again finds nothing.
	var n int64
	for hash, t := range s.tokens {
		if t.UserID == userID {
			delete(s.tokens, hash)
			n++
		}
	}
	if s.consumedElsewhere {
		return 0, nil
	}
	return n, nil
}

type stubResets struct {
	tokens  map[string]*authstore.PasswordResetToken
	deleted []uuid.UUID
	err     error
	// getErr is what GetByHash returns, so a test can drive a store failure
	// on the lookup rather than only on the insert. Without it no test could
	// tell the "this link is invalid" answer apart from "the database is
	// down", because the handler gave both the same one.
	getErr error
}

func newStubResets() *stubResets {
	return &stubResets{tokens: map[string]*authstore.PasswordResetToken{}}
}

func (s *stubResets) InsertWithCooldown(_ context.Context, userID uuid.UUID, hash []byte) error {
	if s.err != nil {
		return s.err
	}
	s.tokens[string(hash)] = &authstore.PasswordResetToken{UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}
	return nil
}

func (s *stubResets) GetByHash(_ context.Context, hash []byte) (*authstore.PasswordResetToken, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if t, ok := s.tokens[string(hash)]; ok {
		return t, nil
	}
	return nil, data.ErrRecordNotFound
}

func (s *stubResets) DeleteByUser(_ context.Context, userID uuid.UUID) error {
	s.deleted = append(s.deleted, userID)
	// The real store removes the rows, which is what makes a reset link
	// single-use; a stub that only records the call cannot show that.
	for hash, tok := range s.tokens {
		if tok.UserID == userID {
			delete(s.tokens, hash)
		}
	}
	return nil
}

type stubEmailChanges struct {
	tokens map[string]*authstore.EmailChangeRequest
	byUser map[uuid.UUID]*authstore.EmailChangeRequest

	// putErr, peekErr, consumeErr and pendingErr let a test drive a store
	// failure on exactly one method — matching stubResets.getErr, without
	// which no test could tell "this link is invalid" apart from "the
	// database is down" for each step in isolation.
	putErr     error
	peekErr    error
	consumeErr error
	pendingErr error
}

func newStubEmailChanges() *stubEmailChanges {
	return &stubEmailChanges{
		tokens: map[string]*authstore.EmailChangeRequest{},
		byUser: map[uuid.UUID]*authstore.EmailChangeRequest{},
	}
}

func (s *stubEmailChanges) Put(_ context.Context, userID uuid.UUID, newEmail string, hash []byte) error {
	if s.putErr != nil {
		return s.putErr
	}
	// A new request replaces any previous one for this user — the real
	// store's ON CONFLICT (user_id) DO UPDATE, reproduced here by dropping
	// the old token first.
	if old, ok := s.byUser[userID]; ok {
		delete(s.tokens, string(old.TokenHash))
	}
	req := &authstore.EmailChangeRequest{UserID: userID, NewEmail: newEmail, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour)}
	s.tokens[string(hash)] = req
	s.byUser[userID] = req
	return nil
}

func (s *stubEmailChanges) Peek(_ context.Context, hash []byte) (*authstore.EmailChangeRequest, error) {
	if s.peekErr != nil {
		return nil, s.peekErr
	}
	t, ok := s.tokens[string(hash)]
	if !ok {
		return nil, data.ErrRecordNotFound
	}
	return t, nil
}

func (s *stubEmailChanges) Consume(_ context.Context, hash []byte) error {
	if s.consumeErr != nil {
		return s.consumeErr
	}
	t, ok := s.tokens[string(hash)]
	if !ok {
		return data.ErrRecordNotFound
	}
	delete(s.tokens, string(hash))
	if s.byUser[t.UserID] == t {
		delete(s.byUser, t.UserID)
	}
	return nil
}

func (s *stubEmailChanges) GetPendingByUser(_ context.Context, userID uuid.UUID) (*authstore.EmailChangeRequest, error) {
	if s.pendingErr != nil {
		return nil, s.pendingErr
	}
	if t, ok := s.byUser[userID]; ok {
		return t, nil
	}
	return nil, data.ErrRecordNotFound
}

type stubComplexes struct{ owned []*complexstore.Complex }

func (s *stubComplexes) GetByOwner(context.Context, uuid.UUID) ([]*complexstore.Complex, error) {
	return s.owned, nil
}

type stubBookings struct{ hasActive bool }

func (s *stubBookings) HasActiveBookings(context.Context, uuid.UUID) (bool, error) {
	return s.hasActive, nil
}

type stubBlacklist struct {
	blacklisted []string
	invalidated []uuid.UUID
	// err is what both writes return, so a handler test can drive the
	// degraded path where the revocation held locally but was not shared.
	err error
}

func (s *stubBlacklist) BlacklistToken(_ context.Context, raw string, _ time.Time) error {
	s.blacklisted = append(s.blacklisted, raw)
	return s.err
}

func (s *stubBlacklist) InvalidateUserTokens(_ context.Context, userID uuid.UUID) error {
	s.invalidated = append(s.invalidated, userID)
	return s.err
}

// welcomeSent is one Welcome call: the email, and the owner it was queued under.
type welcomeSent struct {
	email  notifications.WelcomeEmail
	userID string
}

type stubNotifier struct {
	verifications []notifications.VerificationEmail
	resets        []notifications.PasswordResetEmail
	duplicates    []notifications.DuplicateRegistrationEmail
	emailChanges  []notifications.EmailChangeRequestedEmail
	welcomes      []welcomeSent
	// The security notices, each with the event id it was keyed on.
	passwordChanges []securityNotice[notifications.PasswordChangedEmail]
	emailChanged    []securityNotice[notifications.EmailChangedEmail]
	deletions       []securityNotice[notifications.AccountDeletedEmail]
}

type securityNotice[T any] struct {
	email T
	event string
}

func (s *stubNotifier) PasswordChanged(e notifications.PasswordChangedEmail, eventID string) {
	s.passwordChanges = append(s.passwordChanges, securityNotice[notifications.PasswordChangedEmail]{e, eventID})
}

func (s *stubNotifier) EmailChanged(e notifications.EmailChangedEmail, requestID string) {
	s.emailChanged = append(s.emailChanged, securityNotice[notifications.EmailChangedEmail]{e, requestID})
}

func (s *stubNotifier) AccountDeleted(e notifications.AccountDeletedEmail, userID string) {
	s.deletions = append(s.deletions, securityNotice[notifications.AccountDeletedEmail]{e, userID})
}

func (s *stubNotifier) Welcome(e notifications.WelcomeEmail, userID string) {
	s.welcomes = append(s.welcomes, welcomeSent{email: e, userID: userID})
}

func (s *stubNotifier) EmailVerification(e notifications.VerificationEmail) {
	s.verifications = append(s.verifications, e)
}

func (s *stubNotifier) PasswordReset(e notifications.PasswordResetEmail) {
	s.resets = append(s.resets, e)
}

func (s *stubNotifier) DuplicateRegistration(e notifications.DuplicateRegistrationEmail) {
	s.duplicates = append(s.duplicates, e)
}

func (s *stubNotifier) EmailChangeRequested(e notifications.EmailChangeRequestedEmail) {
	s.emailChanges = append(s.emailChanges, e)
}

// stubTurnstile is a TurnstileVerifier double. A nil err from Verify (the
// zero value) means an enabled verifier that accepts every token; set err to
// drive a rejection, or enabled to false to exercise the disabled path
// without depending on NewHandler's own nil-to-disabled substitution.
type stubTurnstile struct {
	enabled bool
	err     error
	// calls records every token/remoteIP pair Verify was asked to check, so a
	// test can assert the client IP the handler forwarded and that an empty
	// token never reaches Verify at all.
	calls []struct{ token, remoteIP string }
}

func (s *stubTurnstile) Enabled() bool { return s.enabled }

func (s *stubTurnstile) Verify(_ context.Context, token, remoteIP string) error {
	s.calls = append(s.calls, struct{ token, remoteIP string }{token, remoteIP})
	return s.err
}

// stubGoogleVerifier is a GoogleVerifier double. A nil err from Verify (the
// zero value) means an enabled verifier that accepts every credential with
// claims; set err to drive a rejection, or enabled to false to exercise the
// disabled (503) path without depending on NewHandler's own nil-to-disabled
// substitution.
type stubGoogleVerifier struct {
	enabled bool
	claims  *googleid.Claims
	err     error
	// calls records every credential Verify was asked to check, so a test can
	// assert the exact token the handler forwarded.
	calls []string
}

func (s *stubGoogleVerifier) Enabled() bool { return s.enabled }

func (s *stubGoogleVerifier) Verify(_ context.Context, credential string) (*googleid.Claims, error) {
	s.calls = append(s.calls, credential)
	if s.err != nil {
		return nil, s.err
	}
	return s.claims, nil
}

// stubCodeExchanger is a GoogleCodeExchanger double. A nil err from Exchange
// (the zero value) means an enabled exchanger that answers idToken for every
// code; set err to drive a rejection (googleid.ErrCodeRejected,
// googleid.ErrUnavailable, or anything else), or enabled to false to
// exercise the disabled path without depending on NewService's own
// nil-to-disabled substitution.
type stubCodeExchanger struct {
	enabled bool
	idToken string
	err     error
	// calls records every (code, verifier, redirectURI) triple Exchange was
	// asked to trade, so a test can assert exactly what GoogleFinish
	// forwarded — in particular, the verifier it read back out of the state
	// store rather than one it invented.
	calls []struct{ code, verifier, redirectURI string }
}

func (s *stubCodeExchanger) Enabled() bool { return s.enabled }

func (s *stubCodeExchanger) Exchange(_ context.Context, code, verifier, redirectURI string) (string, error) {
	s.calls = append(s.calls, struct{ code, verifier, redirectURI string }{code, verifier, redirectURI})
	if s.err != nil {
		return "", s.err
	}
	return s.idToken, nil
}

// stubIdentities is an IdentityStore double, recording every link it was
// asked to write.
type stubIdentities struct {
	inserted []*authstore.UserIdentity
	err      error
}

func (s *stubIdentities) Insert(_ context.Context, identity *authstore.UserIdentity) error {
	if s.err != nil {
		return s.err
	}
	stored := *identity
	s.inserted = append(s.inserted, &stored)
	return nil
}

type stubCache struct{ invalidated []uuid.UUID }

func (s *stubCache) InvalidateUser(_ context.Context, id uuid.UUID) {
	s.invalidated = append(s.invalidated, id)
}

// stubRecorder keeps every entry whole.
//
// It counts nothing and summarises nothing on purpose: an audit test asserts
// what the entry contains — which account, which action, whose id in the actor
// column, and what did and did not reach the value — and a double that only
// counted calls could not tell a correct entry from an empty one.
type stubRecorder struct{ entries []audit.Entry }

func (s *stubRecorder) Record(e audit.Entry) { s.entries = append(s.entries, e) }

// only returns the single entry the handler under test wrote, failing loudly
// when the count is anything but one — a second, unnoticed entry is as much a
// defect as a missing one.
func (s *stubRecorder) only(t *testing.T) audit.Entry {
	t.Helper()
	if len(s.entries) != 1 {
		t.Fatalf("want exactly 1 audit entry, got %d: %+v", len(s.entries), s.entries)
	}
	return s.entries[0]
}

type fixture struct {
	handler       *Handler
	service       *Service
	users         *stubUsers
	tokens        *stubTokens
	verifications *stubVerifications
	resets        *stubResets
	emailChanges  *stubEmailChanges
	complexes     *stubComplexes
	bookings      *stubBookings
	blacklist     *stubBlacklist
	notify        *stubNotifier
	cache         *stubCache
	audit         *stubRecorder
	turnstile     *stubTurnstile
	google        *stubGoogleVerifier
	codeExchanger *stubCodeExchanger
	identities    *stubIdentities
	// logs is everything the handler wrote to its logger. Some failures are
	// deliberately invisible to the caller — the generic answer is what stops
	// account enumeration — so the log is the only place their absence or
	// presence can be asserted.
	logs *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{
		users:         newStubUsers(),
		tokens:        newStubTokens(),
		verifications: newStubVerifications(),
		resets:        newStubResets(),
		emailChanges:  newStubEmailChanges(),
		complexes:     &stubComplexes{},
		bookings:      &stubBookings{},
		blacklist:     &stubBlacklist{},
		notify:        &stubNotifier{},
		cache:         &stubCache{},
		audit:         &stubRecorder{},
		// Disabled by default, matching a deployment with no
		// TURNSTILE_SECRET_KEY: every existing test keeps exercising the
		// unprotected path unchanged. Tests for the feature itself opt in
		// via newFixtureWithTurnstile.
		turnstile: &stubTurnstile{enabled: false},
		// Disabled by default, matching a deployment with no
		// GOOGLE_OAUTH_CLIENT_ID: every existing test keeps exercising the
		// unconfigured (503) path unchanged. Tests for the feature itself
		// opt in via newFixtureWithGoogle.
		google: &stubGoogleVerifier{enabled: false},
		// Disabled by default, matching a deployment with no
		// GOOGLE_OAUTH_CLIENT_SECRET: every existing test keeps exercising
		// the unconfigured path unchanged. Tests for the feature itself opt
		// in via newFixtureWithGoogleOAuth.
		codeExchanger: &stubCodeExchanger{enabled: false},
		identities:    &stubIdentities{},
		logs:          &bytes.Buffer{},
	}
	logger := slog.New(slog.NewTextHandler(f.logs, nil))
	cfg := Config{
		JWTSecret:     testJWTSecret,
		Environment:   "test",
		FrontendURL:   "https://vibe.test",
		OAuthClientID: "test-client-id.apps.googleusercontent.com",
		// bcrypt.MinCost, not the production cost: this suite registers and
		// signs in hundreds of users, and a cost-12 hash under the race
		// detector takes seconds each. It used to be a package variable a
		// TestMain wrote; it is configuration now.
		PasswordHashCost: bcrypt.MinCost,
	}
	f.service = NewService(Dependencies{
		Users:         f.users,
		Tokens:        f.tokens,
		Verifications: f.verifications,
		Resets:        f.resets,
		EmailChanges:  f.emailChanges,
		Complexes:     f.complexes,
		Bookings:      f.bookings,
		Blacklist:     f.blacklist,
		Notify:        f.notify,
		Cache:         f.cache,
		Audit:         f.audit,
		Turnstile:     f.turnstile,
		Google:        f.google,
		CodeExchanger: f.codeExchanger,
		Identities:    f.identities,
		Respond:       httpx.NewResponder(logger),
		Logger:        logger,
	}, cfg)
	f.handler = NewHandler(f.service, httpx.NewResponder(logger), logger, cfg)
	return f
}

// newFixtureWithTurnstile is newFixture with Turnstile verification enabled,
// for the tests that exercise checkTurnstile itself.
func newFixtureWithTurnstile(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.turnstile.enabled = true
	return f
}

// newFixtureWithGoogle is newFixture with Google sign-in enabled and its stub
// verifier returning a fixed set of claims for every credential, for the
// tests that exercise googleSignInWithClaims, verifyGoogleCredential and
// GoogleComplete themselves. A test that needs different claims overwrites
// f.google.claims before calling the handler.
func newFixtureWithGoogle(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.google.enabled = true
	f.google.claims = &googleid.Claims{
		Subject:    "10769150350006150715113082367",
		Email:      "ana@example.com",
		GivenName:  "Ana",
		FamilyName: "Perez",
		Name:       "Ana Perez",
	}
	return f
}

// newFixtureWithGoogleOAuth is newFixtureWithGoogle with the OIDC
// authorization-code flow also enabled (a stub code exchanger answering
// idToken for every code), for the tests that exercise GoogleStart and
// GoogleFinish. f.google — the same stub the GIS flow uses — is what
// GoogleFinish verifies the exchanged idToken against, so a test drives an ID
// token rejection or a nonce mismatch through f.google.err/f.google.claims,
// exactly as the GIS tests do.
func newFixtureWithGoogleOAuth(t *testing.T) *fixture {
	t.Helper()
	f := newFixtureWithGoogle(t)
	f.codeExchanger.enabled = true
	f.codeExchanger.idToken = "the-id-token"
	return f
}

func postJSON(t *testing.T, body string) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("body is not valid JSON: %v\n%s", err, w.Body.String())
	}
	return out
}

// fieldError reads a validation Problem's errors[] array (as decode returns
// it, still generic JSON) for field's message, if present.
func fieldError(body map[string]any, field string) (string, bool) {
	errs, _ := body["errors"].([]any)
	for _, e := range errs {
		entry, ok := e.(map[string]any)
		if !ok {
			continue
		}
		if entry["field"] == field {
			msg, _ := entry["message"].(string)
			return msg, true
		}
	}
	return "", false
}

// withUser puts an authenticated account in the request context, as the
// authentication middleware does.
func withUser(r *http.Request, u *authstore.User) *http.Request {
	return httpx.ContextSetUser(r, u)
}

// tokenFromURL pulls the single-use token out of an emailed link.
func tokenFromURL(t *testing.T, link string) string {
	t.Helper()
	_, query, found := strings.Cut(link, "token=")
	if !found {
		t.Fatalf("no token in %q", link)
	}
	token, _, _ := strings.Cut(query, "&")
	return token
}

// testLoginPath is the login page GoogleStart and GoogleFinish redirect to on
// failure, shared by every test that asserts one of their error redirects.
const testLoginPath = "https://vibe.test/login?error="

// assertRedirectedTo fails unless w is a 303 to location that wrote no cookie
// at all.
func assertRedirectedTo(t *testing.T, w *httptest.ResponseRecorder, location string) {
	t.Helper()
	if w.Code != http.StatusSeeOther {
		t.Fatalf("want 303; got %d (%s)", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Location"); got != location {
		t.Errorf("Location = %q, want %q", got, location)
	}
	assertNoCookiesWritten(t, w)
}

// assertNoCookiesWritten fails if the response wrote any Set-Cookie header at
// all — not merely no session. A redirect that only ever answers with a
// browser-visible Location must not establish or disturb anything else.
func assertNoCookiesWritten(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if written := w.Header().Values("Set-Cookie"); len(written) != 0 {
		t.Errorf("the redirect wrote %v; it must set no cookie at all", written)
	}
}

// assertNoSession fails if the response carries either session cookie.
func assertNoSession(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	for _, name := range []string{"access_token", "refresh_token"} {
		if findCookie(w.Header(), name) != nil {
			t.Errorf("a %s cookie was set where no session should have been established", name)
		}
	}
}

// assertInvalidCode fails unless w is the one answer an unknown, expired or
// already-spent code (or OIDC state) gets — the same answer for all three, so
// that nothing about which ones have existed can be read off it.
func assertInvalidCode(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422; got %d (%s)", w.Code, w.Body.String())
	}
	body := decode(t, w)
	message, ok := fieldError(body, "code")
	if !ok || message != "invalid or expired" {
		t.Errorf("code error = %q (present %v), want %q", message, ok, "invalid or expired")
	}
	for _, name := range []string{"access_token", "refresh_token"} {
		if findCookie(w.Header(), name) != nil {
			t.Errorf("a refused exchange set a %s cookie", name)
		}
	}
}

// activeUser is an account that can sign in, for the Google sign-in tests.
func activeUser(t *testing.T, email string) *authstore.User {
	t.Helper()
	user := &authstore.User{
		ID: uuid.New(), Email: email, FirstName: "Ana", LastName: "Perez",
		Phone: "+5491112345678", Role: "owner", IsActive: true, EmailVerified: true,
	}
	if err := user.SetPassword("irrelevant-here", bcrypt.MinCost); err != nil {
		t.Fatal(err)
	}
	return user
}
