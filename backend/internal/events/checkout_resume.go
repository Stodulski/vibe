package events

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/checkout"
	"github.com/stodulski/vibe-server/internal/data"
	eventstore "github.com/stodulski/vibe-server/internal/events/store"
	"github.com/stodulski/vibe-server/internal/mp"
)

// Reasons an unpaid sign-up cannot be paid on its own checkout again. The
// tournaments domain maps the same ones.
var (
	// ErrRegistrationPaid reports a spot that is paid: recorded, or found
	// approved at MercadoPago and confirmed by its processing just now.
	ErrRegistrationPaid = errors.New("events: the registration is paid")
	// ErrRegistrationPaymentInProcess reports a spot MercadoPago is still
	// processing a payment on, or whose approved payment is being confirmed:
	// paying again could charge twice.
	ErrRegistrationPaymentInProcess = errors.New("events: a payment on the registration is in process")
	// ErrRegistrationNotPayable reports a spot that can no longer be paid: its
	// hold ended, it was cancelled, or its checkout closed.
	ErrRegistrationNotPayable = errors.New("events: the registration can no longer be paid")
	// ErrRegistrationPaymentUnknown reports that MercadoPago could not be asked
	// about the spot's payments, so no link is handed out blind.
	ErrRegistrationPaymentUnknown = errors.New("events: the registration's payments could not be checked")
)

// The details those reasons are answered with, shown to the person as they are.
const (
	RegistrationPaidMessage           = "La inscripción ya está pagada."
	RegistrationInProcessMessage      = "Mercado Pago todavía está procesando el pago. Esperar unos minutos antes de volver a intentar."
	RegistrationNotPayableMessage     = "El tiempo para pagar esta inscripción terminó."
	RegistrationPaymentUnknownMessage = "No se pudo consultar el pago en Mercado Pago. Intentar de nuevo en unos minutos."
)

// ResumedCheckout is the checkout a held spot is paid on, and when it closes.
type ResumedCheckout struct {
	InitPoint string
	ExpiresAt time.Time
}

// ResumeCheckout hands a person who left without paying the same MercadoPago
// checkout again, while their spot is held. It never creates a checkout nor
// extends the hold.
//
// MercadoPago is asked first: a payment it is still processing is not paid a
// second time, and an approved one no webhook delivered is processed instead.
func (s *Service) ResumeCheckout(ctx context.Context, token string) (*ResumedCheckout, error) {
	view, err := s.resolve(ctx, token)
	if err != nil {
		return nil, err
	}
	reg := view.Registration
	if err := payable(view); err != nil {
		return nil, err
	}
	preferenceID, err := s.checkoutOf(ctx, reg.ID)
	if err != nil {
		return nil, err
	}
	seller, err := checkout.Seller(ctx, s.logger, view.Complex)
	if err != nil {
		return nil, ErrMercadoPagoNotConnected
	}
	if err := s.settlePayments(ctx, reg.ID, seller); err != nil {
		return nil, err
	}
	pref, err := s.checkout.GetPreference(ctx, preferenceID, seller)
	if err != nil || pref.InitPoint == "" {
		s.logger.Error("event checkout: the checkout link could not be read", "error", err, "registration_id", reg.ID)
		return nil, ErrCheckoutUnavailable
	}
	// The hold is asked about again: MercadoPago may have taken its time.
	if now := time.Now(); pref.ClosedAt(now) || !now.Before(reg.HeldUntil) {
		return nil, ErrRegistrationNotPayable
	}
	return &ResumedCheckout{InitPoint: pref.InitPoint, ExpiresAt: reg.HeldUntil}, nil
}

// releaseCheckout closes a held spot's checkout and then asks MercadoPago for
// its payments, before the spot is let go. Nothing asks about a cancelled
// registration later, so a payment whose webhook was late or lost would stay
// captured for a spot given up. Closing comes first: asking before it leaves a
// moment in which the checkout is paid after the answer.
//
// A checkout that was never saved has no link to close, and is still asked about.
func (s *Service) releaseCheckout(ctx context.Context, view *View) error {
	reg := view.Registration
	seller, err := checkout.Seller(ctx, s.logger, view.Complex)
	if err != nil {
		return ErrRegistrationPaymentUnknown
	}
	preferenceID, err := s.checkoutOf(ctx, reg.ID)
	switch {
	case err == nil:
		if err := s.checkout.UpdatePreferenceExpired(ctx, preferenceID, seller); err != nil {
			s.logger.Error("event checkout: the checkout link could not be closed, so the spot is not let go",
				"error", err, "registration_id", reg.ID)
			return ErrRegistrationPaymentUnknown
		}
	case !errors.Is(err, ErrCheckoutUnavailable):
		return err
	}
	return s.settlePayments(ctx, reg.ID, seller)
}

// payable refuses a spot that is not waiting for its payment. A pair whose
// category was drawn without it has no place left to pay for.
func payable(view *View) error {
	reg := view.Registration
	switch {
	case reg.Status == eventstore.RegistrationConfirmed:
		return ErrRegistrationPaid
	case reg.Status != eventstore.RegistrationHeld,
		!time.Now().Before(reg.HeldUntil),
		view.Event.Status != eventstore.EventActive,
		!view.Complex.IsActive,
		view.Cancellation.Walkover:
		return ErrRegistrationNotPayable
	}
	return nil
}

// checkoutOf is the MercadoPago preference the sign-up opened, from the payment
// row still waiting on it. ErrCheckoutUnavailable when that row was not saved.
func (s *Service) checkoutOf(ctx context.Context, regID uuid.UUID) (string, error) {
	rows, err := s.payments.ListByRegistrationID(ctx, regID)
	if err != nil {
		return "", err
	}
	for _, p := range rows {
		if p.Status == "unpaid" && p.MPPreferenceID != nil && *p.MPPreferenceID != "" {
			return *p.MPPreferenceID, nil
		}
	}
	return "", ErrCheckoutUnavailable
}

// settlePayments asks MercadoPago for the payments made on a held spot's
// checkout and answers nil only when none is approved or in process. An
// approved one the ledger does not hold is handed to the payment processing,
// as the hold sweep does.
func (s *Service) settlePayments(ctx context.Context, regID uuid.UUID, seller mp.Caller) error {
	reference := regID.String()
	found, err := s.checkout.SearchPaymentsByReference(ctx, reference, seller)
	if err != nil {
		s.logger.Error("event checkout: MercadoPago could not be asked about the payments", "error", err, "registration_id", regID)
		return ErrRegistrationPaymentUnknown
	}
	approved, inProcess := false, false
	for _, p := range found {
		if p.ExternalReference != reference {
			continue
		}
		switch p.Status {
		case "approved":
			approved = true
			if err := s.takeApproved(ctx, strconv.FormatInt(p.ID, 10)); err != nil {
				s.logger.Error("event checkout: an approved payment could not be handed over; the hold sweep retries it",
					"error", err, "registration_id", regID, "mp_payment_id", p.ID)
				return ErrRegistrationPaymentUnknown
			}
		case "pending", "in_process", "authorized":
			inProcess = true
		}
	}
	switch {
	case approved:
		return s.approvedOutcome(ctx, regID)
	case inProcess:
		return ErrRegistrationPaymentInProcess
	}
	return nil
}

// takeApproved hands an approved payment to its processing unless the ledger
// already holds it.
func (s *Service) takeApproved(ctx context.Context, mpPaymentID string) error {
	_, err := s.payments.GetByMPPaymentID(ctx, mpPaymentID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, data.ErrRecordNotFound) {
		return err
	}
	return s.reconciler.ReconcileApprovedPayment(ctx, mpPaymentID)
}

// approvedOutcome answers a spot whose approved payment was handed over, from
// the registration as it reads now: a hand-over records the payment, and its
// processing may still be running.
func (s *Service) approvedOutcome(ctx context.Context, regID uuid.UUID) error {
	current, err := s.store.GetRegistration(ctx, regID)
	if err != nil {
		s.logger.Error("event checkout: the registration could not be read after its payment was handed over", "error", err, "registration_id", regID)
		return ErrRegistrationPaymentUnknown
	}
	switch current.Status {
	case eventstore.RegistrationConfirmed:
		return ErrRegistrationPaid
	case eventstore.RegistrationHeld:
		return ErrRegistrationPaymentInProcess
	}
	return ErrRegistrationNotPayable
}
