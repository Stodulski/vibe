package lifecycle

import (
	"context"
	"log/slog"
	"time"

	"github.com/stodulski/vibe-server/internal/mailer"
	"github.com/stodulski/vibe-server/internal/notifications"
	"github.com/stodulski/vibe-server/internal/timezone"
)

// The weekly summary goes out on Monday morning, Buenos Aires time. The sweep is
// scheduled hourly and answers only inside this window, which opens at 09:00 and
// stays open until the end of the 11:00 hour: a tick missed to a deploy or a
// restart is retried by the next one, and the queue's deduplication key (one per
// owner and ISO week) keeps the week to one email however many ticks run.
const (
	weeklySummaryFirstHour = 9
	weeklySummaryLastHour  = 11
	// weeklySummaryLimit bounds one tick's candidates. The tick is idempotent, so
	// it is a ceiling on work, not a quota; a pass that reaches it logs a warning.
	weeklySummaryLimit = 5000
)

// WeeklyOutcome says why one sweep queued emails or did not.
type WeeklyOutcome string

// The outcomes of one sweep.
const (
	WeeklyNotDue WeeklyOutcome = "not_due"
	WeeklyRan    WeeklyOutcome = "ran"
)

// SummarySender queues one weekly summary. notifications.Service satisfies it.
type SummarySender interface {
	OwnerWeeklySummary(e notifications.OwnerWeeklySummaryEmail, subjectID string, isoYear, isoWeek int)
}

// FreeSlotReader answers which start times a complex still has free on a day.
// CourtsFreeSlots satisfies it with the storefront's own availability grid.
type FreeSlotReader interface {
	FreeSlots(ctx context.Context, slug string, day time.Time) ([]mailer.CourtFreeSlots, error)
}

// WeeklySummarizer queues the Monday summary of every owner whose complex had
// bookings the week before.
type WeeklySummarizer struct {
	store  WeeklySummaryStore
	free   FreeSlotReader
	notify SummarySender
	signer *Signer
	cfg    NudgeConfig
	now    func() time.Time
	logger *slog.Logger
}

// NewWeeklySummarizer returns the summarizer. now is the clock; nil means time.Now.
func NewWeeklySummarizer(store WeeklySummaryStore, free FreeSlotReader, notify SummarySender, signer *Signer,
	cfg NudgeConfig, now func() time.Time, logger *slog.Logger,
) *WeeklySummarizer {
	if now == nil {
		now = time.Now
	}
	return &WeeklySummarizer{store: store, free: free, notify: notify, signer: signer, cfg: cfg, now: now, logger: logger}
}

// weeklySummaryDue is true on Monday between 09:00 and 11:59 in Buenos Aires.
func weeklySummaryDue(now time.Time) bool {
	return now.Weekday() == time.Monday && now.Hour() >= weeklySummaryFirstHour && now.Hour() <= weeklySummaryLastHour
}

// Run does one tick and reports how many summaries it handed to the queue (the
// queue drops the ones it already has). Outside the Monday window it does nothing.
func (w *WeeklySummarizer) Run(ctx context.Context) (WeeklyOutcome, int) {
	now := w.now().In(timezone.Argentina)
	if !weeklySummaryDue(now) {
		return WeeklyNotDue, 0
	}

	// The week that just ended: the Monday seven days back through yesterday.
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, timezone.Argentina)
	weekStart, weekEnd := today.AddDate(0, 0, -7), today.AddDate(0, 0, -1)
	isoYear, isoWeek := now.ISOWeek()

	candidates, err := w.store.ListWeeklySummaryCandidates(ctx, weekStart, weekEnd, weeklySummaryLimit)
	if err != nil {
		w.logger.Error("lifecycle: listing weekly summary candidates failed", "error", err)
		return WeeklyRan, 0
	}
	if len(candidates) == weeklySummaryLimit {
		w.logger.Warn("lifecycle: weekly summary candidates reached the limit, the rest are skipped", "limit", weeklySummaryLimit)
	}

	queued := 0
	for _, c := range candidates {
		w.notify.OwnerWeeklySummary(w.email(ctx, c, today, weekStart, weekEnd), c.UserID.String(), isoYear, isoWeek)
		queued++
	}
	return WeeklyRan, queued
}

// email assembles one summary. The free hours are a courtesy: if the grid cannot
// be read, the email goes without them.
func (w *WeeklySummarizer) email(ctx context.Context, c WeeklySummaryCandidate, today, weekStart, weekEnd time.Time) notifications.OwnerWeeklySummaryEmail {
	free, err := w.free.FreeSlots(ctx, c.Slug, today)
	if err != nil {
		w.logger.Warn("lifecycle: weekly summary goes without free hours", "complex_id", c.ComplexID, "error", err)
		free = nil
	}

	summary := mailer.WeeklySummary{
		FirstName:   c.FirstName,
		ComplexName: c.ComplexName,
		WeekStart:   weekStart.Format(time.DateOnly),
		WeekEnd:     weekEnd.Format(time.DateOnly),
		Bookings:    c.Bookings,
		FreeToday:   free,
	}
	if c.Slug != "" {
		summary.PublicURL = publicComplexURL(w.cfg.PublicBaseURL, c.Slug)
	}
	if c.CollectedCentavos > 0 {
		summary.Collected = notifications.FormatARS(int(c.CollectedCentavos))
	}
	unsubscribeURL, optOutURL := optOutLinks(w.signer, w.cfg, c.Email)
	return notifications.OwnerWeeklySummaryEmail{
		Email:          c.Email,
		Summary:        summary,
		CTAURL:         w.cfg.FrontendURL + "/bookings",
		UnsubscribeURL: unsubscribeURL,
		OptOutURL:      optOutURL,
	}
}
