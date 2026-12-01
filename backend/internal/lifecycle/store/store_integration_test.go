//go:build integration

package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
	"github.com/stodulski/vibe-server/internal/db"
	"github.com/stodulski/vibe-server/internal/lifecycle"
	"github.com/stodulski/vibe-server/internal/lifecycle/store"
)

func newLifecycleStore(f *datatest.Fixture) *store.Store {
	return &store.Store{Q: db.New(f.DB)}
}

// insertUser adds an owner. verified sets email_verified; createdAgo backdates
// created_at relative to the fixture's transaction clock, which NOW() is held at.
func insertUser(t *testing.T, f *datatest.Fixture, verified bool, createdAgo time.Duration) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := f.DB.QueryRow(context.Background(), `
		INSERT INTO users (email, password_hash, first_name, last_name, phone, role, email_verified, created_at)
		VALUES ($1, $2, 'Ana', 'Test', '+5491100000009', 'owner', $3, NOW() - make_interval(secs => $4))
		RETURNING id`,
		"nudge-"+uuid.NewString()+"@example.test", []byte("not-a-real-hash"), verified, createdAgo.Seconds(),
	).Scan(&id)
	if err != nil {
		t.Fatalf("inserting owner: %v", err)
	}
	return id
}

func emailOf(t *testing.T, f *datatest.Fixture, id uuid.UUID) string {
	t.Helper()
	var e string
	if err := f.DB.QueryRow(context.Background(), `SELECT email::text FROM users WHERE id = $1`, id).Scan(&e); err != nil {
		t.Fatalf("reading email: %v", err)
	}
	return e
}

// insertComplex adds a live complex for owner, created createdAgo before the transaction.
func insertComplex(t *testing.T, f *datatest.Fixture, owner uuid.UUID, name string, createdAgo time.Duration) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := f.DB.QueryRow(context.Background(), `
		INSERT INTO complexes (owner_id, name, slug, address, city, province, phone, created_at)
		VALUES ($1, $2, $3, 'Av. Siempreviva 742', 'Rosario', 'Santa Fe', '+5491100000008',
		        NOW() - make_interval(secs => $4))
		RETURNING id`,
		owner, name, "nudge-"+uuid.NewString(), createdAgo.Seconds(),
	).Scan(&id)
	if err != nil {
		t.Fatalf("inserting complex: %v", err)
	}
	return id
}

func candidateIDs(cs []lifecycle.Candidate) map[uuid.UUID]lifecycle.Candidate {
	out := make(map[uuid.UUID]lifecycle.Candidate, len(cs))
	for _, c := range cs {
		out[c.UserID] = c
	}
	return out
}

// insertCourt adds a live court to complexID and, when priced, one price row,
// which is what makes it bookable.
func insertCourt(t *testing.T, f *datatest.Fixture, complexID uuid.UUID, priced bool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := f.DB.QueryRow(context.Background(),
		`INSERT INTO courts (complex_id, name) VALUES ($1, 'Cancha 1') RETURNING id`, complexID).Scan(&id); err != nil {
		t.Fatalf("inserting court: %v", err)
	}
	if priced {
		priceCourt(t, f, id)
	}
	return id
}

// priceCourt gives courtID one price row.
func priceCourt(t *testing.T, f *datatest.Fixture, courtID uuid.UUID) {
	t.Helper()
	if _, err := f.DB.Exec(context.Background(),
		`INSERT INTO court_prices (court_id, price, day_type) VALUES ($1, 2000000, 'monday')`, courtID); err != nil {
		t.Fatalf("pricing court: %v", err)
	}
}

func listFor(t *testing.T, st *store.Store, ctx context.Context, kind lifecycle.Kind) map[uuid.UUID]lifecycle.Candidate {
	t.Helper()
	cs, err := st.ListCandidates(ctx, kind, 1000)
	if err != nil {
		t.Fatalf("ListCandidates(%s): %v", kind, err)
	}
	return candidateIDs(cs)
}

const day = 24 * time.Hour

// An unverified account is due its verification nudge between one and seven days
// after it was made. Younger accounts are still being filled in, older ones are on
// their way to deletion, and a suppressed address never hears from us again.
func TestVerifyEmailIsDueForUnverifiedAccountsBetween1And7Days(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	due := insertUser(t, f, false, 25*time.Hour)
	tooNew := insertUser(t, f, false, time.Hour)
	tooOld := insertUser(t, f, false, 8*day)
	verified := insertUser(t, f, true, 25*time.Hour)
	suppressed := insertUser(t, f, false, 25*time.Hour)
	if err := st.Suppress(ctx, emailOf(t, f, suppressed), lifecycle.ReasonUnsubscribe); err != nil {
		t.Fatalf("Suppress: %v", err)
	}

	got := listFor(t, st, ctx, lifecycle.KindVerifyEmail)
	if _, ok := got[due]; !ok {
		t.Fatal("an unverified account 25 hours old was not due a verification nudge")
	}
	for name, id := range map[string]uuid.UUID{"too new": tooNew, "too old": tooOld, "verified": verified, "suppressed": suppressed} {
		if _, ok := got[id]; ok {
			t.Errorf("%s account was listed as due", name)
		}
	}
}

// A verified owner with no live complex is due create_complex after a day.
func TestCreateComplexIsDueForVerifiedOwnersWithoutAComplex(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	due := insertUser(t, f, true, 25*time.Hour)
	tooNew := insertUser(t, f, true, time.Hour)
	withComplex := insertUser(t, f, true, 25*time.Hour)
	insertComplex(t, f, withComplex, "Ya Tiene", 25*time.Hour)

	got := listFor(t, st, ctx, lifecycle.KindCreateComplex)
	if _, ok := got[due]; !ok {
		t.Fatal("a verified owner with no complex, 25 hours old, was not due")
	}
	if _, ok := got[tooNew]; ok {
		t.Error("an owner created an hour ago was listed")
	}
	if _, ok := got[withComplex]; ok {
		t.Error("an owner with a live complex was listed for create_complex")
	}
	if _, ok := got[f.UserID]; ok {
		t.Error("the fixture owner, who has a complex, was listed")
	}
}

// A complex that is 48 hours old with no live court is due add_courts, and carries
// its name for the email.
func TestAddCourtsIsDueForAComplexWithNoLiveCourtAfter48Hours(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	owner := insertUser(t, f, true, 50*time.Hour)
	complexID := insertComplex(t, f, owner, "Padel Norte", 49*time.Hour)

	c, ok := listFor(t, st, ctx, lifecycle.KindAddCourts)[owner]
	if !ok {
		t.Fatalf("a complex 49 hours old with no courts was not due add_courts (complex %s)", complexID)
	}
	if c.ComplexName != "Padel Norte" {
		t.Fatalf("complex name = %q, want the complex's name for the email", c.ComplexName)
	}

	// A court without any price cannot be booked either, so it still counts as
	// missing.
	unpriced := insertUser(t, f, true, 50*time.Hour)
	insertCourt(t, f, insertComplex(t, f, unpriced, "Sin Precios", 49*time.Hour), false)
	if _, ok := listFor(t, st, ctx, lifecycle.KindAddCourts)[unpriced]; !ok {
		t.Error("a complex whose only court has no price was not due add_courts")
	}

	// A complex with a priced court is not due.
	priced := insertUser(t, f, true, 50*time.Hour)
	insertCourt(t, f, insertComplex(t, f, priced, "Con Precios", 49*time.Hour), true)
	if _, ok := listFor(t, st, ctx, lifecycle.KindAddCourts)[priced]; ok {
		t.Error("a complex with a priced court was listed for add_courts")
	}
}

// Inactive: a live complex, no activity for three days, and no booking from any source
// in the same window. The fixture complex is used because it can take a real booking.
func TestInactiveIsDueUntilABookingOrARecentRequestSaysOtherwise(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	// The fixture owner: created long ago, never active, no bookings yet.
	if _, err := f.DB.Exec(ctx, `UPDATE users SET created_at = NOW() - interval '4 days' WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("backdating the owner: %v", err)
	}
	if _, ok := listFor(t, st, ctx, lifecycle.KindInactive)[f.UserID]; !ok {
		t.Fatal("an owner with a complex, idle for four days and no bookings, was not due inactive")
	}

	// A booking for the complex in the last three days means the complex is alive.
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30", Public: true})
	if _, ok := listFor(t, st, ctx, lifecycle.KindInactive)[f.UserID]; ok {
		t.Fatal("a complex with a booking this week was still listed as inactive")
	}
}

// A recent request from the owner counts as activity, even with an old account.
func TestInactiveIsNotDueWhenTheOwnerWasActiveRecently(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	if _, err := f.DB.Exec(ctx, `UPDATE users SET created_at = NOW() - interval '30 days', last_active_at = NOW() - interval '1 day' WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("setting activity: %v", err)
	}
	if _, ok := listFor(t, st, ctx, lifecycle.KindInactive)[f.UserID]; ok {
		t.Fatal("an owner active yesterday was listed as inactive")
	}
}

// Each nudge is once-only: the first claim wins, a second is refused, and a
// released claim can be taken again. This is what makes "once per kind" a fact of
// the data rather than of the cron's timing.
func TestClaimingANudgeIsOnceOnlyAndReleasable(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	owner := insertUser(t, f, true, 25*time.Hour)

	first, err := st.ClaimOwnerNudge(ctx, owner, lifecycle.KindCreateComplex)
	if err != nil || !first {
		t.Fatalf("first claim = %v, %v; want true, nil", first, err)
	}
	second, err := st.ClaimOwnerNudge(ctx, owner, lifecycle.KindCreateComplex)
	if err != nil || second {
		t.Fatalf("second claim = %v, %v; want false, nil", second, err)
	}
	if _, ok := listFor(t, st, ctx, lifecycle.KindCreateComplex)[owner]; ok {
		t.Fatal("an owner already nudged for this kind is still listed")
	}

	if err := st.ReleaseOwnerNudge(ctx, owner, lifecycle.KindCreateComplex); err != nil {
		t.Fatalf("release: %v", err)
	}
	again, err := st.ClaimOwnerNudge(ctx, owner, lifecycle.KindCreateComplex)
	if err != nil || !again {
		t.Fatalf("claim after release = %v, %v; want true, nil", again, err)
	}
}

// The launch baseline: an account that already holds a nudge row is not listed for
// that kind, whatever its state. The migration writes those rows for every existing
// account, so this is the same rule the cron relies on at launch.
func TestAnAccountWithAnExistingNudgeRowIsNeverListedForThatKind(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	old := insertUser(t, f, true, 25*time.Hour)

	if _, err := f.DB.Exec(ctx, `INSERT INTO owner_nudges (user_id, kind) VALUES ($1, 'create_complex')`, old); err != nil {
		t.Fatalf("seeding the baseline row: %v", err)
	}
	if _, ok := listFor(t, st, ctx, lifecycle.KindCreateComplex)[old]; ok {
		t.Fatal("an existing account with a baseline row was nudged")
	}
}

// Activity is written at most once an hour, by the database's own condition, so the
// throttle holds across instances and not only within one process.
func TestOwnerActivityIsWrittenAtMostOncePerHour(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	wrote, err := st.TouchOwnerLastActive(ctx, f.UserID)
	if err != nil || !wrote {
		t.Fatalf("first touch = %v, %v; want a write", wrote, err)
	}
	wrote, err = st.TouchOwnerLastActive(ctx, f.UserID)
	if err != nil || wrote {
		t.Fatalf("a touch inside the hour = %v, %v; want no write", wrote, err)
	}

	if _, err := f.DB.Exec(ctx, `UPDATE users SET last_active_at = NOW() - interval '61 minutes' WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("backdating activity: %v", err)
	}
	wrote, err = st.TouchOwnerLastActive(ctx, f.UserID)
	if err != nil || !wrote {
		t.Fatalf("a touch after the hour = %v, %v; want a write", wrote, err)
	}
}

// Only owners carry an activity stamp. A superadmin's request is not an owner
// being active, so the write is refused for a non-owner.
func TestOwnerActivityIsNotWrittenForANonOwner(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	var admin uuid.UUID
	if err := f.DB.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name, phone, role, email_verified)
		VALUES ($1, $2, 'Admin', 'Test', '+5491100000007', 'superadmin', true) RETURNING id`,
		"admin-"+uuid.NewString()+"@example.test", []byte("x"),
	).Scan(&admin); err != nil {
		t.Fatalf("inserting superadmin: %v", err)
	}
	wrote, err := st.TouchOwnerLastActive(ctx, admin)
	if err != nil || wrote {
		t.Fatalf("a superadmin's activity = %v, %v; want no write", wrote, err)
	}
}

// Suppression is idempotent: the second opt-out of an address is a no-op.
func TestSuppressionIsIdempotent(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	for range 2 {
		if err := st.Suppress(ctx, "ana@example.com", lifecycle.ReasonUnsubscribe); err != nil {
			t.Fatalf("Suppress: %v", err)
		}
	}
	var n int
	if err := f.DB.QueryRow(ctx, `SELECT count(*) FROM email_suppressions WHERE email = 'ana@example.com'`).Scan(&n); err != nil {
		t.Fatalf("counting: %v", err)
	}
	if n != 1 {
		t.Fatalf("suppression rows = %d, want 1", n)
	}
}

// A lead is due its nudge two hours after capture, once, and only while no account
// has that address and it has not opted out.
func TestLeadFinishSignupIsDueOnceAfterTwoHours(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	insertLead := func(email string, ago time.Duration) {
		t.Helper()
		if _, err := f.DB.Exec(ctx, `
			INSERT INTO registration_leads (email, first_name, created_at) VALUES ($1, 'Lead', NOW() - make_interval(secs => $2))`,
			email, ago.Seconds()); err != nil {
			t.Fatalf("inserting lead %s: %v", email, err)
		}
	}
	insertLead("due@example.com", 3*time.Hour)
	insertLead("fresh@example.com", time.Hour)
	insertLead("signed-up@example.com", 3*time.Hour)
	insertLead("opted-out@example.com", 3*time.Hour)
	if _, err := f.DB.Exec(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name, phone, role, email_verified)
		VALUES ('signed-up@example.com', 'x', 'A', 'B', '+5491100000006', 'owner', false)`); err != nil {
		t.Fatalf("inserting the account: %v", err)
	}
	if err := st.Suppress(ctx, "opted-out@example.com", lifecycle.ReasonUnsubscribe); err != nil {
		t.Fatalf("Suppress: %v", err)
	}

	cs, err := st.ListFinishSignupCandidates(ctx, 1000)
	if err != nil {
		t.Fatalf("ListFinishSignupCandidates: %v", err)
	}
	if len(cs) != 1 || cs[0].Email != "due@example.com" {
		t.Fatalf("due leads = %+v, want only due@example.com", cs)
	}

	claimed, err := st.ClaimLeadNudge(ctx, "due@example.com")
	if err != nil || !claimed {
		t.Fatalf("first lead claim = %v, %v", claimed, err)
	}
	again, err := st.ClaimLeadNudge(ctx, "due@example.com")
	if err != nil || again {
		t.Fatalf("second lead claim = %v, %v; want refused", again, err)
	}
	cs, _ = st.ListFinishSignupCandidates(ctx, 1000)
	if len(cs) != 0 {
		t.Fatalf("a nudged lead is still due: %+v", cs)
	}
}

// connect_mp is due for a complex with a live court and no MercadoPago account, a
// day after the complex was created, and carries its name for the email. It is not
// due once MercadoPago is connected, before the day is up, or with no court yet.
func TestConnectMPIsDueForAComplexWithCourtsAndNoMercadoPagoAfterADay(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	// The fixture complex has a court and no MercadoPago account. With two
	// bookings it has barely used the agenda, and a cancelled one does not count.
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET created_at = NOW() - interval '25 hours' WHERE id = $1`, f.ComplexID); err != nil {
		t.Fatalf("setup: ageing the fixture complex: %v", err)
	}
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "10:00", EndTime: "11:00"})
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "12:00", EndTime: "13:00"})
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "14:00", EndTime: "15:00", Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusUnpaid})
	if _, ok := listFor(t, st, ctx, lifecycle.KindConnectMP)[f.UserID]; ok {
		t.Fatal("a complex with two live bookings was listed for connect_mp before using the agenda")
	}
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "16:00", EndTime: "17:00"})
	c, ok := listFor(t, st, ctx, lifecycle.KindConnectMP)[f.UserID]
	if !ok {
		t.Fatal("a complex with three live bookings and no MercadoPago was not due connect_mp")
	}
	var name string
	if err := f.DB.QueryRow(ctx, `SELECT name FROM complexes WHERE id = $1`, f.ComplexID).Scan(&name); err != nil {
		t.Fatalf("reading the complex name: %v", err)
	}
	if c.ComplexName != name {
		t.Errorf("complex name = %q, want %q for the email", c.ComplexName, name)
	}

	// A complex with no booking at all gets first_bookings instead.
	noBookings := insertUser(t, f, true, 50*time.Hour)
	insertCourt(t, f, insertComplex(t, f, noBookings, "Sin Reservas", 49*time.Hour), true)
	if _, ok := listFor(t, st, ctx, lifecycle.KindConnectMP)[noBookings]; ok {
		t.Error("a complex with no booking was listed for connect_mp")
	}

	// Connecting MercadoPago takes the complex off the list.
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET mp_access_token = 'connected', mp_user_id = '123' WHERE id = $1`, f.ComplexID); err != nil {
		t.Fatalf("setup: connecting MercadoPago: %v", err)
	}
	if _, ok := listFor(t, st, ctx, lifecycle.KindConnectMP)[f.UserID]; ok {
		t.Error("a complex with MercadoPago connected was listed for connect_mp")
	}
}

// first_bookings is due a day after the complex was created when it can be
// booked (a live court with a price) and has no booking that was not cancelled:
// the step 12 of 17 complexes stopped at in production.
func TestFirstBookingsIsDueForABookableComplexWithNoBookingAfterADay(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	owner := insertUser(t, f, true, 30*time.Hour)
	complexID := insertComplex(t, f, owner, "Padel Sur", 25*time.Hour)
	insertCourt(t, f, complexID, true)
	c, ok := listFor(t, st, ctx, lifecycle.KindFirstBookings)[owner]
	if !ok {
		t.Fatal("a bookable complex a day old with no booking was not due first_bookings")
	}
	if c.ComplexName != "Padel Sur" {
		t.Errorf("complex name = %q, want the complex's name for the email", c.ComplexName)
	}

	young := insertUser(t, f, true, 30*time.Hour)
	insertCourt(t, f, insertComplex(t, f, young, "Recién Creado", 2*time.Hour), true)
	unpriced := insertUser(t, f, true, 30*time.Hour)
	insertCourt(t, f, insertComplex(t, f, unpriced, "Sin Precios", 25*time.Hour), false)
	due := listFor(t, st, ctx, lifecycle.KindFirstBookings)
	if _, ok := due[young]; ok {
		t.Error("a complex created two hours ago was listed for first_bookings")
	}
	if _, ok := due[unpriced]; ok {
		t.Error("a complex with no priced court was listed for first_bookings (it is due add_courts)")
	}

	// The fixture complex, aged a day and priced: a cancelled booking does not
	// count as using the agenda, a live one does.
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET created_at = NOW() - interval '25 hours' WHERE id = $1`, f.ComplexID); err != nil {
		t.Fatalf("setup: ageing the fixture complex: %v", err)
	}
	priceCourt(t, f, f.CourtID)
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "10:00", EndTime: "11:00", Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusUnpaid})
	if _, ok := listFor(t, st, ctx, lifecycle.KindFirstBookings)[f.UserID]; !ok {
		t.Error("a complex whose only booking was cancelled was not due first_bookings")
	}
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "12:00", EndTime: "13:00"})
	if _, ok := listFor(t, st, ctx, lifecycle.KindFirstBookings)[f.UserID]; ok {
		t.Error("a complex with a live booking was listed for first_bookings")
	}
}

// insertPanelBookings gives the fixture complex n bookings made from the panel,
// at distinct hours so none overlaps.
func insertPanelBookings(t *testing.T, f *datatest.Fixture, n int) {
	t.Helper()
	hours := []string{"08:00", "10:00", "12:00", "14:00", "16:00", "18:00"}
	for i := range n {
		start := hours[i]
		f.CreateBooking(t, datatest.BookingOptions{StartTime: start, EndTime: addMinutes(start, 90)})
	}
}

func addMinutes(hhmm string, mins int) string {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		panic(err)
	}
	return t.Add(time.Duration(mins) * time.Minute).Format("15:04")
}

func ageFixtureComplex(t *testing.T, f *datatest.Fixture, ctx context.Context, age time.Duration) {
	t.Helper()
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET created_at = NOW() - make_interval(secs => $2) WHERE id = $1`, f.ComplexID, age.Seconds()); err != nil {
		t.Fatalf("setup: ageing the fixture complex: %v", err)
	}
}

// share_link is due for a complex that already loads its own bookings (three or
// more that were not cancelled) and has never taken one from the public page.
func TestShareLinkIsDueForAComplexWithPanelBookingsOnly(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	ageFixtureComplex(t, f, ctx, 4*day)

	// Two live bookings and a cancelled one: not enough yet.
	insertPanelBookings(t, f, 2)
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "20:00", EndTime: "21:30", Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusUnpaid})
	if _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; ok {
		t.Fatal("a complex with two live bookings was listed for share_link")
	}

	f.CreateBooking(t, datatest.BookingOptions{StartTime: "16:00", EndTime: "17:30"})
	c, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]
	if !ok {
		t.Fatal("a complex with three panel bookings and no public one was not due share_link")
	}
	var name, slug string
	if err := f.DB.QueryRow(ctx, `SELECT name, slug FROM complexes WHERE id = $1`, f.ComplexID).Scan(&name, &slug); err != nil {
		t.Fatalf("reading the complex: %v", err)
	}
	if c.ComplexName != name || c.Slug != slug || slug == "" {
		t.Errorf("candidate = %+v, want the complex's name %q and slug %q for the link", c, name, slug)
	}
}

func TestShareLinkIsNotDueOnceAPlayerHasBookedFromThePublicPage(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	ageFixtureComplex(t, f, ctx, 4*day)
	insertPanelBookings(t, f, 3)
	if _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; !ok {
		t.Fatal("setup: the complex should be due before the public booking")
	}

	f.CreateBooking(t, datatest.BookingOptions{StartTime: "20:00", EndTime: "21:30", Public: true})
	if _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; ok {
		t.Fatal("a complex with a public booking was listed for share_link: its link already works")
	}
}

// A visitor's checkout that was cancelled is not a booking the complex has, the
// same reading connect_mp has of "live booking".
func TestShareLinkIgnoresACancelledPublicCheckout(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	ageFixtureComplex(t, f, ctx, 4*day)
	insertPanelBookings(t, f, 3)
	f.CreateBooking(t, datatest.BookingOptions{StartTime: "20:00", EndTime: "21:30", Public: true, Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusUnpaid})
	if _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; !ok {
		t.Fatal("an abandoned, cancelled public checkout hid a complex from share_link")
	}
}

func TestShareLinkWaitsForTheComplexToBeThreeDaysOld(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	insertPanelBookings(t, f, 3)

	ageFixtureComplex(t, f, ctx, 71*time.Hour)
	if _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; ok {
		t.Fatal("a complex under three days old was listed for share_link")
	}
	ageFixtureComplex(t, f, ctx, 73*time.Hour)
	if _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; !ok {
		t.Fatal("a complex over three days old was not due share_link")
	}
}

func TestShareLinkIsOnceOnlySuppressibleAndSkipsInactiveOwnersAndComplexes(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	ageFixtureComplex(t, f, ctx, 4*day)
	insertPanelBookings(t, f, 3)
	due := func() bool { _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; return ok }
	if !due() {
		t.Fatal("setup: the complex should be due")
	}

	// A suppressed address never hears from us again.
	if err := st.Suppress(ctx, emailOf(t, f, f.UserID), "unsubscribe"); err != nil {
		t.Fatalf("suppressing: %v", err)
	}
	if due() {
		t.Error("a suppressed owner was listed for share_link")
	}
	if _, err := f.DB.Exec(ctx, `DELETE FROM email_suppressions`); err != nil {
		t.Fatalf("setup: lifting the suppression: %v", err)
	}

	if _, err := f.DB.Exec(ctx, `UPDATE users SET is_active = false WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("setup: deactivating the owner: %v", err)
	}
	if due() {
		t.Error("an inactive owner was listed for share_link")
	}
	if _, err := f.DB.Exec(ctx, `UPDATE users SET is_active = true WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("setup: reactivating the owner: %v", err)
	}

	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET is_active = false WHERE id = $1`, f.ComplexID); err != nil {
		t.Fatalf("setup: deactivating the complex: %v", err)
	}
	if due() {
		t.Error("a deactivated complex has no public page and was listed for share_link")
	}
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET is_active = true WHERE id = $1`, f.ComplexID); err != nil {
		t.Fatalf("setup: reactivating the complex: %v", err)
	}

	// Once claimed, never again.
	if claimed, err := st.ClaimOwnerNudge(ctx, f.UserID, lifecycle.KindShareLink); err != nil || !claimed {
		t.Fatalf("claiming share_link = %v, %v; the migration must accept the kind", claimed, err)
	}
	if due() {
		t.Error("an owner who already got share_link was listed again")
	}
}

// Any other nudge in the last three days delays share_link, so it does not
// arrive minutes after connect_mp for an owner who is due both.
func TestShareLinkWaitsThreeDaysAfterAnyOtherNudge(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())
	ageFixtureComplex(t, f, ctx, 10*day)
	insertPanelBookings(t, f, 3)
	due := func() bool { _, ok := listFor(t, st, ctx, lifecycle.KindShareLink)[f.UserID]; return ok }

	if claimed, err := st.ClaimOwnerNudge(ctx, f.UserID, lifecycle.KindConnectMP); err != nil || !claimed {
		t.Fatalf("claiming connect_mp = %v, %v", claimed, err)
	}
	if due() {
		t.Fatal("share_link was due the moment connect_mp went out")
	}
	if _, err := f.DB.Exec(ctx, `UPDATE owner_nudges SET sent_at = NOW() - interval '73 hours' WHERE user_id = $1`, f.UserID); err != nil {
		t.Fatalf("setup: ageing the nudge: %v", err)
	}
	if !due() {
		t.Fatal("share_link was still held back three days after the last nudge")
	}
}

// ---------------------------------------------------------------------------
// Weekly summary
// ---------------------------------------------------------------------------

// The week under test: Monday 2026-11-30 through Sunday 2026-12-06.
var (
	weekStart = time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	weekEnd   = time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
)

func weeklyFor(t *testing.T, st *store.Store, ctx context.Context) map[uuid.UUID]lifecycle.WeeklySummaryCandidate {
	t.Helper()
	cs, err := st.ListWeeklySummaryCandidates(ctx, weekStart, weekEnd, 1000)
	if err != nil {
		t.Fatalf("ListWeeklySummaryCandidates: %v", err)
	}
	out := make(map[uuid.UUID]lifecycle.WeeklySummaryCandidate, len(cs))
	for _, c := range cs {
		out[c.UserID] = c
	}
	return out
}

// bookOn creates a panel booking at the given hour and moves it to date.
func bookOn(t *testing.T, f *datatest.Fixture, ctx context.Context, date string, opts datatest.BookingOptions) uuid.UUID {
	t.Helper()
	b := f.CreateBooking(t, opts)
	if _, err := f.DB.Exec(ctx, `UPDATE bookings SET date = $2::date WHERE id = $1`, b.ID, date); err != nil {
		t.Fatalf("setup: dating the booking: %v", err)
	}
	return b.ID
}

// payAt records a payment of amount in status for a booking, stamped at the
// Argentine wall-clock instant at ("2026-12-06 23:30").
func payAt(t *testing.T, f *datatest.Fixture, ctx context.Context, bookingID uuid.UUID, amount int, status, at string) {
	t.Helper()
	p := f.CreatePayment(t, bookingID, amount, 0, nil)
	if _, err := f.DB.Exec(ctx, `UPDATE payments SET status = $2::payment_status,
		created_at = ($3::timestamp AT TIME ZONE 'America/Argentina/Buenos_Aires') WHERE id = $1`, p.ID, status, at); err != nil {
		t.Fatalf("setup: stamping the payment: %v", err)
	}
}

// sellAt records a counter sale of total, voided or not, at the Argentine instant at.
func sellAt(t *testing.T, f *datatest.Fixture, ctx context.Context, total int, voided bool, at string) {
	t.Helper()
	var session, movement, sale uuid.UUID
	if err := f.DB.QueryRow(ctx, `INSERT INTO cash_sessions (complex_id, opened_by, opening_cash) VALUES ($1, $2, 0)
		ON CONFLICT (complex_id) WHERE closed_at IS NULL DO UPDATE SET opening_cash = 0 RETURNING id`, f.ComplexID, f.UserID).Scan(&session); err != nil {
		t.Fatalf("setup: cash session: %v", err)
	}
	if err := f.DB.QueryRow(ctx, `INSERT INTO cash_movements (complex_id, session_id, kind, category, method, amount, created_by)
		VALUES ($1, $2, 'income', 'sale', 'cash', $3, $4) RETURNING id`, f.ComplexID, session, total, f.UserID).Scan(&movement); err != nil {
		t.Fatalf("setup: cash movement: %v", err)
	}
	if err := f.DB.QueryRow(ctx, `INSERT INTO sales (complex_id, session_id, method, total, cash_movement_id, created_by, created_at)
		VALUES ($1, $2, 'cash', $3, $4, $5, ($6::timestamp AT TIME ZONE 'America/Argentina/Buenos_Aires')) RETURNING id`,
		f.ComplexID, session, total, movement, f.UserID, at).Scan(&sale); err != nil {
		t.Fatalf("setup: sale: %v", err)
	}
	if voided {
		var voidMovement uuid.UUID
		if err := f.DB.QueryRow(ctx, `INSERT INTO cash_movements (complex_id, session_id, kind, category, method, amount, voids_movement_id, created_by)
			VALUES ($1, $2, 'expense', 'sale', 'cash', $3, $4, $5) RETURNING id`, f.ComplexID, session, total, movement, f.UserID).Scan(&voidMovement); err != nil {
			t.Fatalf("setup: void movement: %v", err)
		}
		if _, err := f.DB.Exec(ctx, `UPDATE sales SET voided_at = NOW(), voided_by = $2, void_cash_movement_id = $3 WHERE id = $1`, sale, f.UserID, voidMovement); err != nil {
			t.Fatalf("setup: voiding the sale: %v", err)
		}
	}
}

// The count is the dashboard's reading of "a booking the owner has": it must be
// dated in the week, and neither released (cancelled, no_show) nor a visitor's
// unpaid checkout. Both ends of the week are inclusive; the day after is not.
func TestWeeklySummaryCountsOnlyTheBookingsOfThePreviousWeekThatTookTheCourt(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	bookOn(t, f, ctx, "2026-11-30", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30"})                      // Monday: counts
	bookOn(t, f, ctx, "2026-12-06", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30", Status: "completed"}) // Sunday: counts
	bookOn(t, f, ctx, "2026-12-03", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30", Status: "pending"})   // still pending, panel: counts
	bookOn(t, f, ctx, "2026-12-02", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30", Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusUnpaid})
	bookOn(t, f, ctx, "2026-12-02", datatest.BookingOptions{StartTime: "12:00", EndTime: "13:30", Status: "no_show"})
	bookOn(t, f, ctx, "2026-12-04", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30", Status: "pending", Public: true, CollectionStatus: bookingstore.CollectionStatusUnpaid})
	bookOn(t, f, ctx, "2026-11-29", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30"}) // the Sunday before
	bookOn(t, f, ctx, "2026-12-07", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30"}) // the Monday after

	c, ok := weeklyFor(t, st, ctx)[f.UserID]
	if !ok {
		t.Fatal("an owner with bookings in the week was not listed")
	}
	if c.Bookings != 3 {
		t.Errorf("bookings = %d, want 3 (Monday, Sunday and the pending panel booking)", c.Bookings)
	}
	if c.ComplexID != f.ComplexID || c.Slug == "" || c.ComplexName == "" || c.Email == "" {
		t.Errorf("candidate = %+v, want the complex and owner details the email needs", c)
	}
}

func TestWeeklySummaryExcludesOwnersWithoutBookingsThatWeekOrWhoOptedOut(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	// Only a cancelled booking in the week, and a live one outside it.
	bookOn(t, f, ctx, "2026-12-02", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30", Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusUnpaid})
	bookOn(t, f, ctx, "2026-12-09", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30"})
	if _, ok := weeklyFor(t, st, ctx)[f.UserID]; ok {
		t.Fatal("an owner with no live booking in the week was listed")
	}

	bookOn(t, f, ctx, "2026-12-02", datatest.BookingOptions{StartTime: "14:00", EndTime: "15:30"})
	if _, ok := weeklyFor(t, st, ctx)[f.UserID]; !ok {
		t.Fatal("setup: the owner should be listed with a live booking")
	}

	if err := st.Suppress(ctx, emailOf(t, f, f.UserID), "unsubscribe"); err != nil {
		t.Fatalf("suppressing: %v", err)
	}
	if _, ok := weeklyFor(t, st, ctx)[f.UserID]; ok {
		t.Error("a suppressed owner was listed")
	}
	if _, err := f.DB.Exec(ctx, `DELETE FROM email_suppressions`); err != nil {
		t.Fatalf("setup: lifting the suppression: %v", err)
	}

	if _, err := f.DB.Exec(ctx, `UPDATE users SET is_active = false WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("setup: deactivating the owner: %v", err)
	}
	if _, ok := weeklyFor(t, st, ctx)[f.UserID]; ok {
		t.Error("an inactive owner was listed")
	}
	if _, err := f.DB.Exec(ctx, `UPDATE users SET is_active = true WHERE id = $1`, f.UserID); err != nil {
		t.Fatalf("setup: reactivating the owner: %v", err)
	}
	if _, err := f.DB.Exec(ctx, `UPDATE complexes SET deleted_at = NOW() WHERE id = $1`, f.ComplexID); err != nil {
		t.Fatalf("setup: deleting the complex: %v", err)
	}
	if _, ok := weeklyFor(t, st, ctx)[f.UserID]; ok {
		t.Error("an owner whose complex was deleted was listed")
	}
}

// Collected is booking payments in a collected status plus the products of sales
// that were not voided, by the Argentine calendar day of the record.
func TestWeeklySummaryCollectedAddsCollectedPaymentsAndLiveSalesInTheArgentineWeek(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	booking := bookOn(t, f, ctx, "2026-12-01", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30"})
	payAt(t, f, ctx, booking, 100_000, "deposit_paid", "2026-12-01 10:00") // counts
	payAt(t, f, ctx, booking, 50_000, "fully_paid", "2026-12-06 23:30")    // Sunday 23:30 ART is already Monday in UTC: counts
	payAt(t, f, ctx, booking, 7_000, "partial_refund", "2026-12-02 10:00") // collected, partly returned: counted as the dashboard does
	payAt(t, f, ctx, booking, 900_000, "unpaid", "2026-12-02 10:00")       // an abandoned checkout: no
	payAt(t, f, ctx, booking, 800_000, "refunded", "2026-12-02 10:00")     // returned in full: no
	payAt(t, f, ctx, booking, 700_000, "deposit_paid", "2026-12-07 00:30") // Monday 00:30 ART: next week
	payAt(t, f, ctx, booking, 600_000, "deposit_paid", "2026-11-29 23:59") // Sunday before
	sellAt(t, f, ctx, 20_000, false, "2026-12-03 18:00")                   // counts
	sellAt(t, f, ctx, 30_000, true, "2026-12-03 19:00")                    // voided: no
	sellAt(t, f, ctx, 40_000, false, "2026-12-08 12:00")                   // next week

	c, ok := weeklyFor(t, st, ctx)[f.UserID]
	if !ok {
		t.Fatal("an owner with a booking in the week was not listed")
	}
	if want := int64(100_000 + 50_000 + 7_000 + 20_000); c.CollectedCentavos != want {
		t.Errorf("collected = %d, want %d centavos", c.CollectedCentavos, want)
	}
	if c.Bookings != 1 {
		t.Errorf("bookings = %d, want 1", c.Bookings)
	}
}

// Money alone never makes an owner due: the summary is for owners with bookings.
// And one owner's money is never added to another's.
func TestWeeklySummaryNeverCountsAnotherComplexsMoneyOrSendsOnMoneyAlone(t *testing.T) {
	f := datatest.Isolated(t)
	st := newLifecycleStore(f)
	ctx := f.Scoped(context.Background())

	sellAt(t, f, ctx, 20_000, false, "2026-12-03 18:00")
	if _, ok := weeklyFor(t, st, ctx)[f.UserID]; ok {
		t.Fatal("an owner with sales and no booking in the week was listed")
	}

	other := insertUser(t, f, true, 10*day)
	otherComplex := insertComplex(t, f, other, "Otro Complejo", 10*day)
	insertCourt(t, f, otherComplex, true)
	bookOn(t, f, ctx, "2026-12-01", datatest.BookingOptions{StartTime: "10:00", EndTime: "11:30"})
	got := weeklyFor(t, st, ctx)
	if _, ok := got[other]; ok {
		t.Error("an owner with no booking was listed because of another complex's activity")
	}
	if c := got[f.UserID]; c.CollectedCentavos != 20_000 {
		t.Errorf("collected = %d, want only this complex's own 20000", c.CollectedCentavos)
	}
}
