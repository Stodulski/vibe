package notifications

import (
	"context"
	"fmt"

	"github.com/stodulski/vibe-server/internal/jobs"
	"github.com/stodulski/vibe-server/internal/mailer"
)

// TaskEmailLifecycleNudge is one owner or lead nudge: the reminder that an account
// stalled before taking bookings. The lifecycle package decides who is due; this
// task only delivers the email.
const TaskEmailLifecycleNudge = "email:lifecycle_nudge"

// shareLinkKind is the nudge whose email carries the complex's public link, and so
// has its own mailer method; every other kind is plain copy from SendLifecycleNudge.
const shareLinkKind = "share_link"

// LifecycleNudgeEmail is one nudge, fully resolved before it is queued: the
// recipient, the copy's variables and the two opt-out links. The links are signed
// at enqueue time, so a queued email still unsubscribes whatever the address
// happens to be called by delivery.
type LifecycleNudgeEmail struct {
	Kind        string `json:"kind"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	ComplexName string `json:"complex_name"`
	// CTAURL is the button's target: the verification link, the onboarding page,
	// the courts page, the panel, or the register page.
	CTAURL string `json:"cta_url"`
	// PublicURL is the complex's public page, set only on the share_link nudge,
	// which tells the owner what to share.
	PublicURL string `json:"public_url,omitempty"`
	// UnsubscribeURL is the API one-click endpoint, sent as the List-Unsubscribe
	// header.
	UnsubscribeURL string `json:"unsubscribe_url"`
	// OptOutURL is the /baja page, linked from the footer.
	OptOutURL string `json:"opt_out_url"`
}

// LifecycleNudge queues one nudge. subjectID is what the nudge is about, the owner
// id or a lead's address; with the kind it forms the deduplication key, so one
// owner gets one nudge of each kind even if the task is redelivered.
func (s *Service) LifecycleNudge(e LifecycleNudgeEmail, subjectID string) {
	key := jobs.DedupKey(TaskEmailLifecycleNudge, "nudge:"+e.Kind+":"+subjectID)
	s.queue.Enqueue(TaskEmailLifecycleNudge, e, key)
}

// registerLifecycleWorkers wires the delivery of a nudge. RegisterWorkers calls it.
func (s *Service) registerLifecycleWorkers() {
	s.queue.RegisterHandler(handle(TaskEmailOwnerWeeklySummary, func(ctx context.Context, p OwnerWeeklySummaryEmail) error {
		return s.mailer.SendWeeklySummary(ctx, p.Email, p.Summary, p.CTAURL, p.UnsubscribeURL, p.OptOutURL)
	}))
	s.queue.RegisterHandler(handle(TaskEmailLifecycleNudge, func(ctx context.Context, p LifecycleNudgeEmail) error {
		if p.Kind == shareLinkKind {
			return s.mailer.SendShareLinkNudge(ctx, p.Email, p.FirstName, p.ComplexName, p.PublicURL,
				p.CTAURL, p.UnsubscribeURL, p.OptOutURL)
		}
		return s.mailer.SendLifecycleNudge(ctx, p.Email, p.Kind, p.FirstName, p.ComplexName,
			p.CTAURL, p.UnsubscribeURL, p.OptOutURL)
	}))
}

// TaskEmailOwnerWeeklySummary is the Monday summary of an owner's week.
const TaskEmailOwnerWeeklySummary = "email:owner_weekly_summary"

// OwnerWeeklySummaryEmail is one summary, fully resolved before it is queued: the
// numbers are the ones that were true when the lifecycle sweep read them, and the
// opt-out links are signed at enqueue time, like a nudge's.
type OwnerWeeklySummaryEmail struct {
	Email   string               `json:"email"`
	Summary mailer.WeeklySummary `json:"summary"`
	// CTAURL is the panel.
	CTAURL string `json:"cta_url"`
	// UnsubscribeURL is the API one-click endpoint, sent as the List-Unsubscribe
	// header; OptOutURL is the /baja page linked from the footer.
	UnsubscribeURL string `json:"unsubscribe_url"`
	OptOutURL      string `json:"opt_out_url"`
}

// WeeklySummaryDedupKey is the queue key of one owner's summary for one ISO week.
// The sweep may run several times inside the Monday window and after a restart; the
// queue accepts the first and drops the rest, so an owner gets one a week.
func WeeklySummaryDedupKey(subjectID string, isoYear, isoWeek int) string {
	return jobs.DedupKey(TaskEmailOwnerWeeklySummary, "weekly:"+subjectID+":"+fmt.Sprintf("%d-W%02d", isoYear, isoWeek))
}

// OwnerWeeklySummary queues one owner's weekly summary. subjectID is the owner id.
func (s *Service) OwnerWeeklySummary(e OwnerWeeklySummaryEmail, subjectID string, isoYear, isoWeek int) {
	s.queue.Enqueue(TaskEmailOwnerWeeklySummary, e, WeeklySummaryDedupKey(subjectID, isoYear, isoWeek))
}
