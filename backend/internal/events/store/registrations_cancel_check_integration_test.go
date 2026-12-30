//go:build integration

package store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/data/datatest"
	eventstore "github.com/stodulski/vibe-server/internal/events/store"
)

// checkDueAfterHold reads how many seconds after its hold's own end a
// registration's payment check is due, nil when it has none.
func checkDueAfterHold(t *testing.T, f *datatest.Fixture, id uuid.UUID) *float64 {
	t.Helper()
	var secs *float64
	if err := f.DB.QueryRow(context.Background(), `
		SELECT EXTRACT(EPOCH FROM payment_check_due_at - GREATEST(held_until, cancelled_at))::float8
		FROM open_play_registrations WHERE id = $1`, id).Scan(&secs); err != nil {
		t.Fatal(err)
	}
	return secs
}

// A spot let go while it was still being paid can be paid until its checkout
// closes with the hold, so MercadoPago is asked about it once that time passed,
// silently: a cancelled person is never told their spot expired. One that was
// paid has its money in the ledger already and is not asked about.
func TestCancellingAHeldSpotMarksItDueAPaymentCheck(t *testing.T) {
	cancels := map[string]func(context.Context, *datatest.Fixture, *eventstore.Event, uuid.UUID) error{
		"owner withdraws the person": func(ctx context.Context, f *datatest.Fixture, _ *eventstore.Event, id uuid.UUID) error {
			_, err := f.Stores.Events.CancelByOwner(ctx, id)
			return err
		},
		"owner cancels the event": func(ctx context.Context, f *datatest.Fixture, ev *eventstore.Event, _ uuid.UUID) error {
			_, _, err := f.Stores.Events.CancelEvent(ctx, ev.ID, f.UserID, nil)
			return err
		},
		"the person leaves": func(ctx context.Context, f *datatest.Fixture, _ *eventstore.Event, id uuid.UUID) error {
			_, err := f.Stores.Events.CancelByParticipant(ctx, id, false)
			return err
		},
	}
	for name, cancel := range cancels {
		t.Run(name, func(t *testing.T) {
			f := datatest.Isolated(t)
			ctx := f.Scoped(context.Background())
			ev := eventWithCapacity(t, f, 4)
			held, err := signUp(f, ev, "+5491100000051")
			if err != nil {
				t.Fatal(err)
			}
			if err := cancel(ctx, f, ev, held.ID); err != nil {
				t.Fatal(err)
			}

			secs := checkDueAfterHold(t, f, held.ID)
			if secs == nil || *secs < 175 || *secs > 185 {
				t.Fatalf("check due %v seconds after the hold ends; want about three minutes", secs)
			}
			if due := dueChecks(t, f); len(due) != 0 {
				t.Fatalf("due = %+v; want nothing asked while the checkout can still be paid", due)
			}
			if _, err := f.DB.Exec(context.Background(), `
				UPDATE open_play_registrations SET payment_check_due_at = NOW() - interval '1 second' WHERE id = $1`, held.ID); err != nil {
				t.Fatal(err)
			}
			if due := dueChecks(t, f); len(due) != 1 || due[0].RegistrationID != held.ID || due[0].Notify {
				t.Fatalf("due = %+v; want the cancelled spot, silent", due)
			}
		})
	}
}

// A spot confirmed by a late payment keeps the check its expiry opened;
// cancelling it must not bring that check back to life.
func TestCancellingAPaidSpotLeavesNoPaymentCheck(t *testing.T) {
	for name, whole := range map[string]bool{"one person": false, "whole event": true} {
		t.Run(name, func(t *testing.T) {
			f := datatest.Isolated(t)
			ctx := f.Scoped(context.Background())
			ev := eventWithCapacity(t, f, 4)
			reg, err := signUp(f, ev, "+5491100000052")
			if err != nil {
				t.Fatal(err)
			}
			expireHold(t, f, reg.ID)
			if _, err := f.Stores.Events.ExpireHolds(ctx); err != nil {
				t.Fatal(err)
			}
			if err := pay(f, reg, "mp-late-"+reg.ID.String()); err != nil {
				t.Fatal(err)
			}
			if whole {
				_, _, err = f.Stores.Events.CancelEvent(ctx, ev.ID, f.UserID, nil)
			} else {
				_, err = f.Stores.Events.CancelByOwner(ctx, reg.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			if secs := checkDueAfterHold(t, f, reg.ID); secs != nil {
				t.Errorf("check due %v; want none for a paid spot", *secs)
			}
		})
	}
}

// A sign-up whose checkout MercadoPago refused never had a link to pay, so
// giving its spot back asks nothing.
func TestASpotGivenBackWithoutACheckoutIsNotCheckedForPayments(t *testing.T) {
	f := datatest.Isolated(t)
	ev := eventWithCapacity(t, f, 4)
	reg, err := signUp(f, ev, "+5491100000053")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Stores.Events.CancelRegistration(f.Scoped(context.Background()), reg.ID, eventstore.CancelledByParticipant); err != nil {
		t.Fatal(err)
	}
	if secs := checkDueAfterHold(t, f, reg.ID); secs != nil {
		t.Errorf("check due %v; want none", *secs)
	}
}

// A spot a late payment confirmed and that was cancelled before cancelling closed
// its check still carries it open; its money is in the ledger, so it is not asked
// about.
func TestAPaidSpotCancelledWithAnOpenCheckIsNotDue(t *testing.T) {
	f := datatest.Isolated(t)
	ev := eventWithCapacity(t, f, 4)
	reg, err := signUp(f, ev, "+5491100000054")
	if err != nil {
		t.Fatal(err)
	}
	if err := pay(f, reg, "mp-paid-then-cancelled"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Stores.Events.CancelByOwner(f.Scoped(context.Background()), reg.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.DB.Exec(context.Background(), `
		UPDATE open_play_registrations SET payment_check_due_at = NOW() - interval '1 minute' WHERE id = $1`, reg.ID); err != nil {
		t.Fatal(err)
	}
	if due := dueChecks(t, f); len(due) != 0 {
		t.Errorf("due = %+v; want none for a spot that was paid", due)
	}
}
