package lifecycle

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/mailer"
	"github.com/stodulski/vibe-server/internal/notifications"
	"github.com/stodulski/vibe-server/internal/timezone"
)

type fakeWeeklyStore struct {
	candidates []WeeklySummaryCandidate
	err        error
	gotStart   time.Time
	gotEnd     time.Time
	calls      int
}

func (f *fakeWeeklyStore) ListWeeklySummaryCandidates(_ context.Context, start, end time.Time, _ int32) ([]WeeklySummaryCandidate, error) {
	f.calls++
	f.gotStart, f.gotEnd = start, end
	return f.candidates, f.err
}

type fakeFree struct {
	slots []mailer.CourtFreeSlots
	err   error
	slug  string
	day   time.Time
}

func (f *fakeFree) FreeSlots(_ context.Context, slug string, day time.Time) ([]mailer.CourtFreeSlots, error) {
	f.slug, f.day = slug, day
	return f.slots, f.err
}

type queuedSummary struct {
	email   notifications.OwnerWeeklySummaryEmail
	subject string
	year    int
	week    int
}

type fakeSummarySender struct{ queued []queuedSummary }

func (f *fakeSummarySender) OwnerWeeklySummary(e notifications.OwnerWeeklySummaryEmail, subjectID string, y, w int) {
	f.queued = append(f.queued, queuedSummary{e, subjectID, y, w})
}

func art(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, timezone.Argentina)
}

func newTestSummarizer(store WeeklySummaryStore, free FreeSlotReader, sender SummarySender, now time.Time) *WeeklySummarizer {
	return NewWeeklySummarizer(store, free, sender, NewSigner(testSecretForNudges, ""), NudgeConfig{
		FrontendURL: "https://app.vibe.test", PublicBaseURL: "https://vibe.test", BackendURL: "https://api.vibe.test",
	}, func() time.Time { return now }, discardLogger())
}

// 2026-12-07 is a Monday.
func TestWeeklySummaryAnswersOnlyOnMondayMorningInBuenosAires(t *testing.T) {
	cases := []struct {
		name string
		at   time.Time
		due  bool
	}{
		{"monday 09:00 ART", art(2026, 12, 7, 9, 0), true},
		{"monday 11:59 ART", art(2026, 12, 7, 11, 59), true},
		{"monday 08:59 ART", art(2026, 12, 7, 8, 59), false},
		{"monday 12:00 ART", art(2026, 12, 7, 12, 0), false},
		{"sunday 09:30 ART", art(2026, 12, 6, 9, 30), false},
		{"tuesday 09:30 ART", art(2026, 12, 8, 9, 30), false},
		// 09:30 ART is 12:30 UTC: the same instant read in UTC is still Monday, but
		// Monday 02:00 UTC is Sunday 23:00 ART and must not count.
		{"monday 02:00 UTC is sunday night ART", time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC), false},
		{"monday 12:30 UTC is 09:30 ART", time.Date(2026, 12, 7, 12, 30, 0, 0, time.UTC), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWeeklyStore{candidates: []WeeklySummaryCandidate{{UserID: uuid.New(), Email: "a@b.test", Bookings: 3}}}
			sender := &fakeSummarySender{}
			outcome, queued := newTestSummarizer(store, &fakeFree{}, sender, tc.at).Run(context.Background())
			if tc.due {
				if outcome != WeeklyRan || queued != 1 || len(sender.queued) != 1 {
					t.Fatalf("outcome %q queued %d, want ran and 1", outcome, queued)
				}
				return
			}
			if outcome != WeeklyNotDue || store.calls != 0 || len(sender.queued) != 0 {
				t.Fatalf("outcome %q, store calls %d, queued %d: outside the window nothing may run", outcome, store.calls, len(sender.queued))
			}
		})
	}
}

func TestWeeklySummaryReadsThePreviousMondayToSundayAndKeysTheISOWeekOfTheSend(t *testing.T) {
	store := &fakeWeeklyStore{candidates: []WeeklySummaryCandidate{{
		UserID: uuid.New(), Email: "ana@example.com", FirstName: "Ana", ComplexName: "Padel Norte", Slug: "padel-norte",
		Bookings: 12, CollectedCentavos: 45_000_050,
	}}}
	free := &fakeFree{slots: []mailer.CourtFreeSlots{{Court: "Cancha 1", Starts: []string{"18:00"}}}}
	sender := &fakeSummarySender{}

	newTestSummarizer(store, free, sender, art(2026, 12, 7, 9, 5)).Run(context.Background())

	if want := art(2026, 11, 30, 0, 0); !store.gotStart.Equal(want) {
		t.Errorf("week start = %v, want the Monday %v", store.gotStart, want)
	}
	if want := art(2026, 12, 6, 0, 0); !store.gotEnd.Equal(want) {
		t.Errorf("week end = %v, want the Sunday %v", store.gotEnd, want)
	}
	if free.slug != "padel-norte" || !free.day.Equal(art(2026, 12, 7, 0, 0)) {
		t.Errorf("free hours asked for %q on %v, want today's grid of the complex", free.slug, free.day)
	}
	got := sender.queued[0]
	if got.year != 2026 || got.week != 50 {
		t.Errorf("ISO week = %d-W%d, want 2026-W50", got.year, got.week)
	}
	if got.subject != store.candidates[0].UserID.String() {
		t.Errorf("subject id = %q, want the owner id", got.subject)
	}
	s := got.email.Summary
	if s.Bookings != 12 || s.Collected != "$450.000,50" {
		t.Errorf("summary = %+v, want 12 bookings and $450.000,50", s)
	}
	if len(s.FreeToday) != 1 {
		t.Errorf("free hours = %v, want them on the email", s.FreeToday)
	}
	if got.email.CTAURL != "https://app.vibe.test/bookings" || got.email.UnsubscribeURL == "" || got.email.OptOutURL == "" {
		t.Errorf("links = %+v", got.email)
	}
}

func TestWeeklySummaryWithNothingCollectedLeavesTheAmountOut(t *testing.T) {
	store := &fakeWeeklyStore{candidates: []WeeklySummaryCandidate{{UserID: uuid.New(), Email: "a@b.test", Bookings: 2}}}
	sender := &fakeSummarySender{}
	newTestSummarizer(store, &fakeFree{}, sender, art(2026, 12, 7, 9, 0)).Run(context.Background())
	if got := sender.queued[0].email.Summary.Collected; got != "" {
		t.Fatalf("collected = %q, want empty when nothing was collected", got)
	}
}

func TestWeeklySummaryGoesWithoutFreeHoursWhenTheGridCannotBeRead(t *testing.T) {
	store := &fakeWeeklyStore{candidates: []WeeklySummaryCandidate{{UserID: uuid.New(), Email: "a@b.test", Bookings: 2}}}
	sender := &fakeSummarySender{}
	free := &fakeFree{slots: []mailer.CourtFreeSlots{{Court: "x", Starts: []string{"10:00"}}}, err: errors.New("db down")}

	_, queued := newTestSummarizer(store, free, sender, art(2026, 12, 7, 9, 0)).Run(context.Background())

	if queued != 1 || len(sender.queued[0].email.Summary.FreeToday) != 0 {
		t.Fatalf("queued %d with free %v, want the email sent without free hours", queued, sender.queued[0].email.Summary.FreeToday)
	}
}

func TestWeeklySummaryListingFailureQueuesNothing(t *testing.T) {
	store := &fakeWeeklyStore{err: errors.New("boom")}
	sender := &fakeSummarySender{}
	_, queued := newTestSummarizer(store, &fakeFree{}, sender, art(2026, 12, 7, 9, 0)).Run(context.Background())
	if queued != 0 || len(sender.queued) != 0 {
		t.Fatalf("queued %d, want 0", queued)
	}
}
