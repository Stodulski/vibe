package payments

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/mpcred"
)

// sellerAccess is a venue's MercadoPago account as one piece of work calls it:
// a refund and the payment reads around it share one, so the token is renewed
// at most once and every call after that uses the new one.
type sellerAccess struct {
	complexID uuid.UUID
	token     string
	caller    mp.Caller
	// renewed says the one renewal was spent, whatever came of it.
	renewed bool
	// refusal is why the renewal failed; no later call is made with it set.
	refusal error
}

// sellerCredential names the complex as the MercadoPago caller a refund is
// issued as, or returns the arm of failure internal/mpcred already
// distinguishes as a typed sentinel: a wrapped GetByID failure (the complex
// could not be fetched — a transient database read), mpcred.ErrMPNotConnected
// (the venue never connected MercadoPago, or disconnected it), or
// mpcred.ErrMPCredentialUnreadable (a stored credential exists but will not
// decrypt).
//
// It used to collapse all three into "", and callers fell back to the
// marketplace token — a refund issued against the platform token is a refund
// from the wrong account, and MercadoPago answering "no" to it arrives as an
// ordinary provider rejection indistinguishable from a network blip. No
// caller may call the provider when the returned error is non-nil;
// refuseForCredential is what turns each arm into the right alert and
// retry-budget treatment instead. mp.AsSeller is a second floor under that
// rule: there is no token this can hand back that reaches MercadoPago as the
// platform.
func (s *Service) sellerCredential(ctx context.Context, complexID uuid.UUID) (*sellerAccess, error) {
	complex, err := s.complexes.GetByID(ctx, complexID)
	if err != nil {
		return nil, fmt.Errorf("fetch complex %s for its seller credential: %w", complexID, err)
	}
	return sellerOf(complex)
}

// sellerOf is sellerCredential for a caller that already read the complex.
func sellerOf(complex *complexstore.Complex) (*sellerAccess, error) {
	token, err := complex.SellerAccessToken()
	if err != nil {
		return nil, err
	}
	caller, err := mp.AsSeller(token)
	if err != nil {
		return nil, err
	}
	return &sellerAccess{complexID: complex.ID, token: token, caller: caller}, nil
}

// callAsSeller makes one MercadoPago call as the venue, renewing its access
// token and calling again when MercadoPago answers 401. Repeating the call is
// safe for a refund: a 401 did nothing, and both carry the attempt's
// idempotency key.
//
// A renewal that fails is the answer to this call and to every later one: it is
// kept in seller.refusal, so the reason survives a caller that only logs it.
// When the venue itself has to act (MercadoPago dropped the connection, the
// venue disconnected it, or its credential will not decrypt) that is the mpcred
// sentinel. Anything else is an outage: the 401 worded as "seller credential
// unavailable", the marker that keeps it from spending a retry.
func (s *Service) callAsSeller(ctx context.Context, seller *sellerAccess, call func(mp.Caller) error) error {
	if seller.refusal != nil {
		return seller.refusal
	}
	err := call(seller.caller)
	if seller.renewed || !mp.IsUnauthorized(err) {
		return err
	}
	seller.renewed = true

	s.logger.Info("payments: seller token expired, refreshing", "complex_id", seller.complexID)
	token, refreshErr := s.complexes.RefreshMPCredentials(ctx, seller.complexID, seller.token)
	// ErrMPRefreshNotPersisted comes with a token that works for this call, and
	// the refresh has already alerted.
	if refreshErr != nil && !errors.Is(refreshErr, mpcred.ErrMPRefreshNotPersisted) {
		for _, final := range []error{mpcred.ErrMPReconnectRequired, mpcred.ErrMPNotConnected, mpcred.ErrMPCredentialUnreadable} {
			if errors.Is(refreshErr, final) {
				// The token endpoint's own status is dropped from the chain: a
				// caller reading a 403 there would take it as the payment's.
				seller.refusal = fmt.Errorf("%w (%s)", final, refreshErr.Error())
				return seller.refusal
			}
		}
		seller.refusal = fmt.Errorf("%w; seller credential unavailable: %s", err, refreshErr.Error())
		return seller.refusal
	}
	caller, callerErr := mp.AsSeller(token)
	if callerErr != nil {
		seller.refusal = fmt.Errorf("%w; seller credential unavailable: %s", err, callerErr.Error())
		return seller.refusal
	}
	seller.token, seller.caller = token, caller
	return call(caller)
}

// getPaymentAsSeller reads a payment as the venue that collected it.
func (s *Service) getPaymentAsSeller(ctx context.Context, mpPaymentID string, seller *sellerAccess) (*mp.Payment, error) {
	var payment *mp.Payment
	err := s.callAsSeller(ctx, seller, func(caller mp.Caller) (err error) {
		payment, err = s.provider.GetPayment(ctx, mpPaymentID, caller)
		return err
	})
	return payment, err
}
