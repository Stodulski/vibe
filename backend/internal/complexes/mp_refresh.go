package complexes

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/mpcred"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

const (
	// mpRefreshLockPoll is how often a refresh waiting on another one retries
	// the lock. A refresh is one MercadoPago round trip, so the holder is
	// usually done within a second or two.
	mpRefreshLockPoll = 250 * time.Millisecond
	// mpRefreshLockWait bounds that wait. Past it the caller is told the
	// refresh is busy rather than left hanging: checkout is a person waiting.
	mpRefreshLockWait = 15 * time.Second
)

// ErrMPRefreshBusy reports that another refresh of the same venue's credentials
// held the lock for longer than this one was willing to wait.
var ErrMPRefreshBusy = errors.New("another refresh of this venue's MercadoPago credentials is still running")

// RefreshMPCredentials renews a venue's MercadoPago seller credentials and
// returns the access token to use. It is the only place that spends a venue's
// refresh token: the 12-hour sweep and the checkout retry both come through
// here, exported for bookings.
//
// staleAccessToken is the access token the caller found unusable (or, for the
// sweep, the one it read when it listed the venue). The refresh runs under a
// per-venue lock and re-reads the venue first: when the stored access token no
// longer matches the caller's, somebody refreshed in the meantime, and the
// stored token is returned without calling MercadoPago. That matters because
// MercadoPago rotates the refresh token on use — a second caller spending the
// refresh token it loaded earlier gets invalid_grant, or worse overwrites the
// newer tokens with older ones. An empty staleAccessToken skips the comparison
// and always refreshes.
//
// The lock is a lease row, not a session lock, so it costs no pooled
// connection while MercadoPago is being called (see data.LockModel).
//
// Errors the caller may need to tell apart, with errors.Is / errors.As:
//   - mpcred.ErrMPNotConnected, mpcred.ErrMPCredentialUnreadable: there is no
//     refresh token to spend.
//   - mpcred.ErrMPReconnectRequired, wrapping the *mp.APIError: MercadoPago's
//     invalid_grant. The grant was revoked or the refresh token expired, and
//     only reconnecting recovers. The end of the connection is recorded and the
//     owner told. Any other refusal, such as our own client secret being wrong, is not about
//     the venue and leaves it alone.
//   - ErrMPRefreshBusy: the lock was not won in time; nothing was refreshed.
//   - mpcred.ErrMPRefreshNotPersisted: MercadoPago issued new tokens and the
//     write failed. The access token is returned alongside the error so
//     checkout can finish the request in hand; the failure has already been
//     logged and sent to Sentry.
//
// The caller holds an access token MercadoPago just refused; a caller that does
// not know that uses refreshMPCredentials.
func (s *Service) RefreshMPCredentials(ctx context.Context, complexID uuid.UUID, staleAccessToken string) (string, error) {
	return s.refreshMPCredentials(ctx, complexID, staleAccessToken, true)
}

// refreshMPCredentials is RefreshMPCredentials for a caller that says whether
// MercadoPago already refused the access token. A dead refresh token alone does
// not stop payments: until the access token dies too, the venue keeps charging.
func (s *Service) refreshMPCredentials(ctx context.Context, complexID uuid.UUID, staleAccessToken string, accessRefused bool) (string, error) {
	release, err := s.lockMPRefresh(ctx, complexID)
	if err != nil {
		return "", err
	}
	defer release()

	c, err := s.venues.GetByID(ctx, complexID)
	if err != nil {
		return "", fmt.Errorf("reloading the venue before refreshing its MercadoPago token: %w", err)
	}

	if current, accessErr := c.SellerAccessToken(); accessErr == nil && staleAccessToken != "" && current != staleAccessToken {
		s.logger.Info("mp refresh: credentials were already refreshed by another caller", "complex_id", complexID)
		return current, nil
	}

	refreshTok, err := c.SellerRefreshToken()
	if err != nil {
		return "", fmt.Errorf("reading the stored MercadoPago refresh token: %w", err)
	}

	newTokens, err := s.oauth.RefreshOAuthToken(ctx, refreshTok)
	if err != nil {
		if IsMPRefreshRejected(err) {
			return s.mpGrantRefused(ctx, c, refreshTok, accessRefused, err)
		}
		return "", fmt.Errorf("refreshing the MercadoPago token: %w", err)
	}

	// The new tokens exist only in memory until this write lands, and the old
	// refresh token is already spent, so the write must not die with the
	// caller's request: it is detached from its cancellation, still bounded.
	persistCtx, cancel := data.DetachedQueryContext(ctx)
	defer cancel()
	mpUserID := s.refreshedMPUserID(ctx, c, newTokens.UserID)
	if err := s.credentials.UpdateMPCredentials(persistCtx, complexID, newTokens.AccessToken, newTokens.RefreshToken, mpUserID, newTokens.ExpiresIn); err != nil {
		sentryx.Alert(ctx, s.logger, "mp refresh: failed to persist refreshed credentials; the stored refresh token is now dead",
			"MP OAuth refreshed-credential persist FAILED",
			"error", err, "complex_id", complexID, "complex_name", c.Name)
		return newTokens.AccessToken, fmt.Errorf("%w: %w", mpcred.ErrMPRefreshNotPersisted, err)
	}

	return newTokens.AccessToken, nil
}

// mpAccessTokenLifetime is how long MercadoPago issues an access token for. It
// stands in for an expiry that was never recorded.
const mpAccessTokenLifetime = 180 * 24 * time.Hour

// mpGrantRefused handles MercadoPago refusing to renew the connection c was
// read with. It is final, and the owner is the one who can fix it: the end of
// the connection is recorded and they are told. Connecting and disconnecting do
// not take the refresh lock, so when the stored credentials are no longer the
// refused ones the refusal says nothing about them, and they are the answer.
func (s *Service) mpGrantRefused(ctx context.Context, c *complexstore.Complex, refreshTok string, accessRefused bool, refusal error) (string, error) {
	// The refusal stands whether or not the caller is still waiting.
	detached, cancel := data.DetachedQueryContext(ctx)
	defer cancel()

	if latest, err := s.venues.GetByID(detached, c.ID); err != nil {
		s.logger.Error("mp refresh: could not reload the venue after the refusal", "error", err, "complex_id", c.ID)
	} else {
		if stored, err := latest.SellerRefreshToken(); err != nil || stored != refreshTok {
			return latest.SellerAccessToken()
		}
		c = latest
	}

	// A refresh token can die weeks before the access token, which keeps
	// charging until its own expiry.
	endsAt := time.Now()
	if !accessRefused {
		endsAt = endsAt.Add(mpAccessTokenLifetime)
		if c.MPTokenExpiresAt != nil {
			endsAt = *c.MPTokenExpiresAt
		}
	}
	switch recorded, err := s.credentials.RecordMPConnectionEnd(detached, c.ID, c.Version, endsAt); {
	case err != nil:
		// The next refused checkout, or the next sweep, records it.
		s.logger.Error("mp refresh: could not record the end of the venue's connection", "error", err, "complex_id", c.ID)
	case recorded:
		s.logger.Warn("mp refresh: MercadoPago refused to renew the venue's connection", "complex_id", c.ID, "ends_at", endsAt)
	}

	s.mpRefreshRefused(ctx, c, refreshTok)
	return "", fmt.Errorf("%w: %w", mpcred.ErrMPReconnectRequired, refusal)
}

// lockMPRefresh takes the venue's refresh lock, waiting for a holder to finish
// for at most refreshLockWait. TryAdvisory only ever answers "taken or not", so
// the wait is a poll. The returned release is safe to defer.
func (s *Service) lockMPRefresh(ctx context.Context, complexID uuid.UUID) (func(), error) {
	if s.locks == nil {
		return nil, errors.New("no lock is configured for the MercadoPago credential refresh")
	}

	key := "mp_refresh:" + complexID.String()
	giveUp := time.NewTimer(s.refreshLockWait)
	defer giveUp.Stop()
	poll := time.NewTicker(s.refreshLockPoll)
	defer poll.Stop()

	for {
		acquired, release, err := s.locks.TryAdvisory(ctx, key)
		if err != nil {
			return nil, err
		}
		if acquired {
			return release, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-giveUp.C:
			return nil, ErrMPRefreshBusy
		case <-poll.C:
		}
	}
}

// refreshedMPUserID is the seller id to store with refreshed tokens, "" to keep
// the one stored (UpdateMPCredentials). A refresh answer without user_id
// decodes to 0, and storing "0" made every later payment fail the collector
// check as a mismatch, so it is never written: the stored id is kept and the
// answer is alerted on. The tokens themselves are still stored, since the old
// refresh token is already spent. A real id replaces whatever was stored,
// which is how a "0" written before this check heals.
func (s *Service) refreshedMPUserID(ctx context.Context, c *complexstore.Complex, userID int64) string {
	if userID > 0 {
		return strconv.FormatInt(userID, 10)
	}
	stored := ""
	if c.MPUserID != nil {
		stored = *c.MPUserID
	}
	sentryx.Alert(ctx, s.logger, "mp refresh: MercadoPago answered without user_id; keeping the stored seller id",
		"MP OAuth refresh answered without user_id, kept the stored seller id",
		"complex_id", c.ID, "complex_name", c.Name, "stored_mp_user_id", stored)
	return ""
}
