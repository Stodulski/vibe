package mp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/stodulski/vibe-server/internal/circuitbreaker"
)

// APIError is returned when the MercadoPago API responds with a non-success status.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mp: API error %d: %s", e.StatusCode, e.Body)
}

// IsInvalidGrant reports whether err is the token endpoint refusing the grant
// itself: revoked by the seller, expired or already used. MercadoPago answers
// 400 for that and for our own wrong client credentials (invalid_client), so
// the code in the body tells them apart, never the status.
func IsInvalidGrant(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode < 400 || apiErr.StatusCode >= 500 {
		return false
	}
	var body struct {
		Error string `json:"error"`
	}
	return json.Unmarshal([]byte(apiErr.Body), &body) == nil && body.Error == "invalid_grant"
}

// IsUnauthorized returns true if the error is a 401 from MercadoPago.
func IsUnauthorized(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusUnauthorized
	}
	return false
}

// IsNotFoundOrForbidden reports whether MercadoPago answered 403 or 404: the
// resource does not exist for the account that asked, which no retry changes.
func IsNotFoundOrForbidden(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusForbidden
	}
	return false
}

// statusError keeps the message a caller logs and stores while letting
// errors.As reach the APIError underneath. Stored failure messages are matched
// by their text, so the text of an error that already had one stays the same.
type statusError struct {
	msg string
	api *APIError
}

func (e *statusError) Error() string { return e.msg }
func (e *statusError) Unwrap() error { return e.api }

// ErrNoSellerToken is returned by AsSeller when handed an empty token, and by
// every MPClient method handed the zero Caller that an ignored AsSeller error
// leaves behind.
//
// The empty string used to be a second, unwritten way of saying "the
// platform": UpdatePreferenceExpired, GetPayment and RefundPayment each read
// an empty seller token as permission to authenticate with the marketplace's
// own credentials, so a credential that failed to load turned a per-seller
// call into a platform call with nothing at the call site to show for it.
// Naming the caller is now the only way to reach either account, and the zero
// Caller names neither.
var ErrNoSellerToken = errors.New("mp: no seller access token; say mp.AsPlatform() to call as the marketplace")

// ErrPlatformCannotSell is returned by CreatePreference when handed
// AsPlatform.
//
// Every other method may legitimately run as either party, but MercadoPago
// answers a preference created under the marketplace's own credentials by
// settling the money into the marketplace's account. It is a wrong-payee
// error rather than a retryable one, and the only one of these calls the
// platform must never be allowed to make.
var ErrPlatformCannotSell = errors.New("mp: a checkout preference must be created as the seller, not as the platform")

// ErrRefundWithoutIdempotencyKey is RefundPayment refusing a refund that names
// no attempt: MercadoPago could not tell its retry from a second refund.
var ErrRefundWithoutIdempotencyKey = errors.New("mp: a refund must carry the idempotency key of its attempt")

// Caller names which MercadoPago account a request is made as. Its zero value
// names nobody and every method refuses it.
//
// The type exists so that calling as the platform is something a call site
// writes down (see AsPlatform) rather than something it falls into by handing
// over a token that happened to be empty.
type Caller struct {
	sellerToken string
	platform    bool
}

// AsSeller names the seller whose OAuth access token authorizes the call.
//
// An empty token is the bug this package spent a release chasing, not a
// request for the marketplace's credentials, so it comes back as
// ErrNoSellerToken. A caller that means the platform says so with AsPlatform.
func AsSeller(token string) (Caller, error) {
	if token == "" {
		return Caller{}, ErrNoSellerToken
	}
	return Caller{sellerToken: token}, nil
}

// AsPlatform names the marketplace application itself.
//
// MercadoPago answers the application owner for anything created under its own
// app_id, which is the only reason internal/payments' webhook can read a
// payment before it knows which seller collected it. Everywhere else this is a
// last resort: a call made as the platform against a seller's resource is
// rejected by MercadoPago, and arrives back looking like an ordinary outage.
func AsPlatform() Caller {
	return Caller{platform: true}
}

// bearer resolves a caller to the access token that authorizes it.
func (c *MPClient) bearer(caller Caller) (string, error) {
	switch {
	case caller.platform:
		return c.accessToken, nil
	case caller.sellerToken != "":
		return caller.sellerToken, nil
	default:
		return "", ErrNoSellerToken
	}
}

// MPClient is a circuit-breaker-wrapped HTTP client for the MercadoPago API.
//
//nolint:revive // stutters as mp.MPClient, but renaming touches ~25 call sites outside this doc-comment remediation's scope; matches the existing WAClient/R2Client naming convention.
type MPClient struct {
	accessToken   string
	webhookSecret string
	appID         string
	clientSecret  string
	httpClient    *http.Client
	baseURL       string
	cb            *circuitbreaker.CircuitBreaker
	// now returns the current time. Defaults to time.Now; overridable in
	// tests to pin the webhook signature freshness check to a fixed clock.
	now func() time.Time
}

// DefaultBaseURL is MercadoPago's real API, used whenever no override is given.
const DefaultBaseURL = "https://api.mercadopago.com"

// Option customizes an MPClient at construction.
type Option func(*MPClient)

// WithBaseURL points every API and OAuth call at baseURL instead of
// DefaultBaseURL. It exists for the end-to-end suite's fake MercadoPago; an
// empty value keeps the default. cmd/api refuses to boot in production with
// an override configured, so this is never the real money path.
func WithBaseURL(baseURL string) Option {
	return func(c *MPClient) {
		if baseURL != "" {
			c.baseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

// NewMPClient builds an MPClient authenticated with the given MercadoPago credentials.
func NewMPClient(accessToken, webhookSecret, appID, clientSecret string, cb *circuitbreaker.CircuitBreaker, opts ...Option) *MPClient {
	c := &MPClient{
		accessToken:   accessToken,
		webhookSecret: webhookSecret,
		appID:         appID,
		clientSecret:  clientSecret,
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
		baseURL: DefaultBaseURL,
		cb:      cb,
		now:     time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// doRequest executes an HTTP request through the circuit breaker.
// Network errors and 5xx responses count as failures; 2xx-4xx count as successes.
func (c *MPClient) doRequest(req *http.Request) (*http.Response, error) {
	if err := c.cb.AllowRequest(); err != nil {
		return nil, fmt.Errorf("mp: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.cb.RecordFailure()
		return nil, fmt.Errorf("mp: request failed: %w", err)
	}

	if resp.StatusCode >= 500 {
		c.cb.RecordFailure()
	} else {
		c.cb.RecordSuccess()
	}

	return resp, nil
}

// OAuthTokens holds tokens from MercadoPago OAuth exchange.
type OAuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserID       int64  `json:"user_id"`
	ExpiresIn    int    `json:"expires_in"`
}

// ErrOAuthRejected is what ExchangeOAuthCode returns when MercadoPago's token
// endpoint refuses the exchange itself: the authorization code is expired or
// already used, or the redirect_uri or PKCE verifier does not match what the
// authorization was issued for. It is the owner's to retry from the start, not
// a fault of ours, and the error it wraps (an *APIError, so errors.As reaches
// the status and body) is for the log only.
var ErrOAuthRejected = errors.New("mp: oauth authorization rejected")

// ErrOAuthUnavailable is what ExchangeOAuthCode returns when no verdict on the
// code could be had: MercadoPago could not be reached, answered 5xx, throttled
// us, or refused our own client credentials (a 401/403 is our configuration
// being wrong, which the owner cannot fix and must not be told to retry). It
// carries no response body.
var ErrOAuthUnavailable = errors.New("mp: oauth exchange unavailable")

// oauthRejectedStatus reports whether a token-endpoint status means "this
// authorization code will not work", as opposed to anything about us or them.
// 400 is MercadoPago's answer for invalid_grant and invalid_request; 404 and
// 422 are accepted for the same family of refusals.
func oauthRejectedStatus(status int) bool {
	switch status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity:
		return true
	}
	return false
}

// ExchangeOAuthCode exchanges an authorization code for access/refresh tokens (MP Marketplace OAuth).
// If codeVerifier is non-empty, it is sent for PKCE validation.
//
// Every failure is either ErrOAuthRejected (MercadoPago refused this code) or
// ErrOAuthUnavailable (no verdict), so a caller can answer an owner's mistake
// as one and an outage as the other.
func (c *MPClient) ExchangeOAuthCode(ctx context.Context, code, redirectURI, codeVerifier string) (*OAuthTokens, error) {
	body := map[string]string{
		"grant_type":    "authorization_code",
		"client_id":     c.appID,
		"client_secret": c.clientSecret,
		"code":          code,
		"redirect_uri":  redirectURI,
	}
	if codeVerifier != "" {
		body["code_verifier"] = codeVerifier
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to marshal oauth body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/oauth/token", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create oauth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOAuthUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		if !oauthRejectedStatus(resp.StatusCode) {
			// No body: this is logged at error level, and what MercadoPago
			// said to an unexpected status is not worth more than the status.
			return nil, fmt.Errorf("%w: status %d", ErrOAuthUnavailable, resp.StatusCode)
		}
		// Bounded: the body goes to a warn line, and an endpoint answering a
		// rejection has no business sending more than a short JSON error.
		respBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		if readErr != nil {
			respBody = nil
		}
		return nil, fmt.Errorf("%w: %w", ErrOAuthRejected, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)})
	}

	var tokens OAuthTokens
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		return nil, fmt.Errorf("%w: failed to decode oauth response: %w", ErrOAuthUnavailable, err)
	}

	return &tokens, nil
}

// RefreshOAuthToken refreshes an expired access token.
func (c *MPClient) RefreshOAuthToken(ctx context.Context, refreshToken string) (*OAuthTokens, error) {
	body := map[string]string{
		"grant_type":    "refresh_token",
		"client_id":     c.appID,
		"client_secret": c.clientSecret,
		"refresh_token": refreshToken,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to marshal refresh body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/oauth/token", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("mp: refresh request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("mp: refresh failed with status %d (failed to read body: %w)", resp.StatusCode, readErr)
		}
		// Typed so callers (cronRefreshMPTokens) can tell a 4xx invalid_grant
		// rejection — the seller revoked access, or the refresh token itself
		// expired — apart from an outage.
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var tokens OAuthTokens
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		return nil, fmt.Errorf("mp: failed to decode refresh response: %w", err)
	}

	return &tokens, nil
}

// BackURLs holds the three redirects MercadoPago sends the client's browser to
// after checkout. The caller builds these — internal/booklink, today always
// through internal/bookings/public.go's PublicBook — so internal/mp never
// constructs a client-facing URL itself and never needs to import
// internal/booklink or internal/bookings to do it.
type BackURLs struct {
	Success string
	Failure string
	Pending string
}

// CreatePreferenceInput holds the data needed to create a MercadoPago checkout preference.
type CreatePreferenceInput struct {
	BookingID uuid.UUID
	// RegistrationID marks the preference as an open-play event sign-up's rather
	// than a booking's. When set it replaces BookingID everywhere MercadoPago
	// keeps it (item id, external_reference, idempotency key), the metadata
	// carries it as registration_id, and Title and Description are the item's
	// copy, since the booking copy names a court and a deposit. The webhook
	// reads registration_id to route the payment.
	RegistrationID uuid.UUID
	Title          string
	Description    string
	ComplexName    string
	CourtName      string
	Date           string
	StartTime      string
	Amount         int // total amount client pays in centavos (deposit + service fee)
	// FullPayment says the booking's checkout charges its whole price rather
	// than a deposit, so the item is described as the booking's payment and
	// not as a seña. Ignored for a registration, whose copy is its own.
	FullPayment    bool
	MarketplaceFee int // service fee in centavos retained by marketplace
	// Caller is the seller the preference is created for, and it decides who
	// gets paid: MercadoPago settles into whichever account authorized the
	// call. Only AsSeller is accepted here.
	Caller Caller
	// BackURLs are the three redirects MercadoPago sends the client's browser
	// to. BookingID stays separate from these — it is still sent as
	// external_reference and metadata.booking_id below, which is correlation
	// for a signature-authenticated webhook, not a credential.
	BackURLs   BackURLs
	BackendURL string
	ExpiresIn  time.Duration // how long until the preference expires (default 15m)
	// Payer info (improves approval rate).
	PayerEmail         string
	PayerFirstName     string
	PayerLastName      string
	PayerPhone         string
	PayerPhoneAreaCode string
}

// Preference represents the relevant fields from MercadoPago's preference response.
type Preference struct {
	ID        string `json:"id"`
	InitPoint string `json:"init_point"`
	// Expires and ExpirationDateTo are the link's own expiry, as read back:
	// ExpirePreference closes a link by moving ExpirationDateTo into the past.
	Expires          bool   `json:"expires"`
	ExpirationDateTo string `json:"expiration_date_to"`
}

// ClosedAt reports whether the link no longer takes payments at now: it
// expires, and its expiry has passed. An expiry MercadoPago wrote in a form
// that does not parse answers false, leaving MercadoPago to refuse the payment.
func (p *Preference) ClosedAt(now time.Time) bool {
	if !p.Expires || p.ExpirationDateTo == "" {
		return false
	}
	to, err := time.Parse(time.RFC3339, p.ExpirationDateTo)
	if err != nil {
		return false
	}
	return !now.Before(to)
}

// FeeDetail represents a single fee entry from a MercadoPago payment.
type FeeDetail struct {
	Type     string  `json:"type"`
	Amount   float64 `json:"amount"`
	FeePayer string  `json:"fee_payer"`
}

// Payment represents a MercadoPago payment fetched via the API.
type Payment struct {
	ID                        int64   `json:"id"`
	Status                    string  `json:"status"`
	StatusDetail              string  `json:"status_detail"`
	TransactionAmount         float64 `json:"transaction_amount"`
	TransactionAmountRefunded float64 `json:"transaction_amount_refunded"`
	// NetReceivedAmount is what the seller received after MercadoPago's fees.
	// MercadoPago sends it inside transaction_details; GetPayment copies it here
	// from there, and the top-level field is only read when that one is absent.
	NetReceivedAmount  float64                    `json:"net_received_amount"`
	TransactionDetails *PaymentTransactionDetails `json:"transaction_details,omitempty"`
	FeeDetails         []FeeDetail                `json:"fee_details"`
	Metadata           map[string]any             `json:"metadata"`
	ExternalReference  string                     `json:"external_reference"`
	// DateCreated is when the payment attempt was started; zero when absent.
	DateCreated time.Time `json:"date_created"`
	// CollectorID is the MercadoPago user id of the seller who received the money.
	// It must be checked against the complex's own MP user id: external_reference
	// alone does not prove the payment was collected by the right seller.
	CollectorID int64 `json:"collector_id"`
	// Collector is the same seller as an object. GetPayment copies its id into
	// CollectorID when collector_id itself is missing.
	Collector *PaymentCollector `json:"collector,omitempty"`
}

// PaymentTransactionDetails is the transaction_details object of a payment.
type PaymentTransactionDetails struct {
	NetReceivedAmount float64 `json:"net_received_amount"`
}

// PaymentCollector is the collector object of a payment.
type PaymentCollector struct {
	ID int64 `json:"id"`
}

// Refund represents a MercadoPago refund response.
type Refund struct {
	ID     int64   `json:"id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

// spanishMonths are the abbreviations titleDate uses, indexed by time.Month.
var spanishMonths = [...]string{"", "ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}

// titleDate renders a booking date (YYYY-MM-DD) for the checkout item title
// and description as "4 sep". The title used to carry "04/09", and
// MercadoPago's checkout strips the slash, so the payer saw "0409 21:00 hs"
// right before paying. A month abbreviation survives that rendering and reads
// as a date in Argentina. An unparseable input is returned unchanged.
func titleDate(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%d %s", t.Day(), spanishMonths[t.Month()])
}

// checkoutIdentity is what names a preference to MercadoPago and, through the
// webhook, back to us: the reference everything is keyed on, the metadata, and
// the item's copy. A booking's is unchanged from before registrations existed.
func (in CreatePreferenceInput) checkoutIdentity() (reference string, metadata map[string]string, title, description string) {
	if in.RegistrationID != uuid.Nil {
		return in.RegistrationID.String(),
			map[string]string{"registration_id": in.RegistrationID.String(), "event_date": in.Date},
			in.Title, in.Description
	}
	dateDisplay := titleDate(in.Date)
	what := "Seña para reserva"
	if in.FullPayment {
		what = "Pago de la reserva"
	}
	return in.BookingID.String(),
		map[string]string{"booking_id": in.BookingID.String(), "booking_date": in.Date},
		fmt.Sprintf("%s - %s - %s %s hs", in.ComplexName, in.CourtName, dateDisplay, in.StartTime),
		fmt.Sprintf("%s en %s. %s, %s a las %s hs.", what, in.ComplexName, in.CourtName, dateDisplay, in.StartTime)
}

// CreatePreference creates a MercadoPago checkout preference.
// operation (build payload, call circuit-breaker-wrapped request, decode response); extraction
// would fragment this into a chain of internal-only helpers each called exactly once.
//
//nolint:funlen // single cohesive request-building-and-execution flow for one MercadoPago API
func (c *MPClient) CreatePreference(ctx context.Context, input CreatePreferenceInput) (*Preference, error) {
	if input.Caller.platform {
		return nil, ErrPlatformCannotSell
	}
	sellerToken, err := c.bearer(input.Caller)
	if err != nil {
		return nil, err
	}

	unitPrice := float64(input.Amount) / 100.0
	reference, metadata, title, description := input.checkoutIdentity()

	// Preference expires after the configured payment expiry window.
	expiry := input.ExpiresIn
	if expiry <= 0 {
		expiry = 15 * time.Minute
	}
	now := time.Now()
	expirationFrom := now.Format(time.RFC3339)
	expirationTo := now.Add(expiry).Format(time.RFC3339)

	body := map[string]any{
		"items": []map[string]any{
			{
				"id":          reference,
				"title":       title,
				"description": description,
				"quantity":    1,
				"currency_id": "ARS",
				"unit_price":  unitPrice,
				"category_id": "services",
			},
		},
		"back_urls": map[string]string{
			"success": input.BackURLs.Success,
			"failure": input.BackURLs.Failure,
			"pending": input.BackURLs.Pending,
		},
		"payment_methods": map[string]any{
			"excluded_payment_types": []map[string]string{
				{"id": "ticket"},
				{"id": "atm"},
			},
			"installments": 1,
		},
		"notification_url":     fmt.Sprintf("%s/api/v1/webhooks/mercadopago?source_news=webhooks", input.BackendURL),
		"auto_return":          "approved",
		"binary_mode":          true,
		"expires":              true,
		"expiration_date_from": expirationFrom,
		"expiration_date_to":   expirationTo,
		"statement_descriptor": "VIBE RESERVA",
		"external_reference":   reference,
		"metadata":             metadata,
	}

	// Payer info improves approval rate.
	if input.PayerEmail != "" {
		payer := map[string]any{
			"email": input.PayerEmail,
		}
		if input.PayerFirstName != "" {
			payer["name"] = input.PayerFirstName
		}
		if input.PayerLastName != "" {
			payer["surname"] = input.PayerLastName
		}
		if input.PayerPhone != "" {
			phone := map[string]any{
				"number": input.PayerPhone,
			}
			if input.PayerPhoneAreaCode != "" {
				phone["area_code"] = input.PayerPhoneAreaCode
			} else {
				phone["area_code"] = "54"
			}
			payer["phone"] = phone
		}
		body["payer"] = payer
	}

	// Marketplace split: seller's token identifies the collector; we retain MarketplaceFee.
	if input.MarketplaceFee > 0 {
		body["marketplace_fee"] = float64(input.MarketplaceFee) / 100.0
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to marshal preference body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/checkout/preferences", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create preference request: %w", err)
	}
	// Use the seller's access token (OAuth) so the preference is created on
	// their behalf. Refused above if the caller is anyone else.
	req.Header.Set("Authorization", "Bearer "+sellerToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Idempotency-Key", reference)

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("mp: preference request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body) //nolint:errcheck // the status is the error; a truncated body only makes it less legible
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var pref Preference
	if err := json.NewDecoder(resp.Body).Decode(&pref); err != nil {
		return nil, fmt.Errorf("mp: failed to decode preference response: %w", err)
	}

	return &pref, nil
}

// UpdatePreferenceExpired updates a preference to expire immediately, preventing further payments.
//
// caller may be AsPlatform: MercadoPago rejects a marketplace-authenticated
// expiry of a seller's preference, so the worst case is a checkout link that
// stays open and alerts, which is what cmd/api's cron and internal/bookings'
// cancellation both prefer to not trying at all.
func (c *MPClient) UpdatePreferenceExpired(ctx context.Context, preferenceID string, caller Caller) error {
	token, err := c.bearer(caller)
	if err != nil {
		return err
	}

	body := map[string]any{
		"expires":            true,
		"expiration_date_to": time.Now().Add(-1 * time.Minute).Format(time.RFC3339),
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("mp: failed to marshal preference update body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.baseURL+"/checkout/preferences/"+preferenceID, bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("mp: failed to create preference update request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.doRequest(req)
	if err != nil {
		return fmt.Errorf("mp: preference update request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body) //nolint:errcheck // the status is the error; a truncated body only makes it less legible
		return &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	return nil
}

// GetPreference reads back a checkout preference the seller created, for its
// payment link (init_point). A visitor whose card was rejected pays again on
// the same link while it is still open: a preference takes any number of
// attempts until its expiration, and reusing it keeps one checkout per
// booking for the webhook, the expiry sweep and the reconciliation to reason
// about. Like CreatePreference it is only ever made as the seller.
func (c *MPClient) GetPreference(ctx context.Context, preferenceID string, caller Caller) (*Preference, error) {
	if caller.platform {
		return nil, ErrPlatformCannotSell
	}
	token, err := c.bearer(caller)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/checkout/preferences/"+url.PathEscape(preferenceID), nil)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create preference read request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("mp: preference read request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body) //nolint:errcheck // the status is the error; a truncated body only makes it less legible
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var pref Preference
	if err := json.NewDecoder(resp.Body).Decode(&pref); err != nil {
		return nil, fmt.Errorf("mp: failed to decode preference: %w", err)
	}
	return &pref, nil
}

// GetPayment fetches a payment from MercadoPago by ID.
//
// AsPlatform is load-bearing here and must keep working: internal/payments'
// processPaymentWebhook reads every payment as the marketplace, because
// MercadoPago lets the app owner read anything under its own app_id and the
// webhook does not yet know which seller collected the money. That is the only
// way this method is called in production. Refusing the platform here — the
// way CreatePreference does — would break payment confirmation, the step that
// marks a booking paid. See TestFallbackAsymmetryIsPreserved in mp_test.go,
// which fails the moment it stops working.
func (c *MPClient) GetPayment(ctx context.Context, paymentID string, caller Caller) (*Payment, error) {
	token, err := c.bearer(caller)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/payments/"+paymentID, nil)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create get payment request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("mp: get payment request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("mp: get payment failed with status %d (failed to read body: %w)", resp.StatusCode, readErr)
		}
		return nil, &statusError{
			msg: fmt.Sprintf("mp: get payment failed with status %d: %s", resp.StatusCode, string(respBody)),
			api: &APIError{StatusCode: resp.StatusCode, Body: string(respBody)},
		}
	}

	var payment Payment
	if err := json.NewDecoder(resp.Body).Decode(&payment); err != nil {
		return nil, fmt.Errorf("mp: failed to decode payment response: %w", err)
	}
	payment.flatten()

	return &payment, nil
}

// paymentSearchLimit bounds one page of SearchPaymentsByReference. A checkout
// reference is one booking, and the attempts made against one checkout link
// are a handful, so a single page holds every one of them.
const paymentSearchLimit = 50

// SearchPaymentsByReference lists the payments MercadoPago holds under an
// external reference (the booking or registration id a preference was created
// with), newest first.
//
// It is what lets a sweep ask MercadoPago itself before giving up on an unpaid
// checkout: a webhook that never arrived leaves an approved payment nobody
// recorded, and expiring its booking would sell paid hours to somebody else.
// The caller is the seller whose checkout it was, since the search answers
// with the payments that seller collected.
func (c *MPClient) SearchPaymentsByReference(ctx context.Context, reference string, caller Caller) ([]Payment, error) {
	token, err := c.bearer(caller)
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("external_reference", reference)
	q.Set("sort", "date_created")
	q.Set("criteria", "desc")
	q.Set("limit", strconv.Itoa(paymentSearchLimit))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/payments/search?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create payment search request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("mp: payment search request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body) //nolint:errcheck // the status is the error; a truncated body only makes it less legible
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var page struct {
		Results []Payment `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, fmt.Errorf("mp: failed to decode payment search response: %w", err)
	}
	for i := range page.Results {
		page.Results[i].flatten()
	}
	return page.Results, nil
}

// flatten copies the figures MercadoPago nests inside objects onto the flat
// fields every caller reads: the collector's id when collector_id itself is
// missing, and the net received amount, which lives under transaction_details.
func (p *Payment) flatten() {
	if p.CollectorID == 0 && p.Collector != nil {
		p.CollectorID = p.Collector.ID
	}
	if p.TransactionDetails != nil && p.TransactionDetails.NetReceivedAmount != 0 {
		p.NetReceivedAmount = p.TransactionDetails.NetReceivedAmount
	}
}

// RefundPayment creates a refund for a MercadoPago payment.
//
// The money comes back out of whichever account authorized the call, so
// internal/payments refuses to reach this at all when the seller's credential
// will not load rather than letting the marketplace pay for a seller's refund.
// AsPlatform stays representable because MercadoPago rejects it against a
// seller's payment; the type is what keeps it from being chosen by accident.
//
// idempotencyKey names the one refund being made, and MercadoPago answers a
// repeat of it with the refund it already made instead of moving money again.
// It used to be derived from the payment and the amount, which collapsed two
// legitimate refunds of the same sum on one payment into the first; a caller
// now passes one key per refund attempt, the same on every retry of it. An
// empty key is refused rather than sent: without one, a retried refund could
// pay the client twice.
func (c *MPClient) RefundPayment(ctx context.Context, paymentID string, amount float64, idempotencyKey string, caller Caller) (*Refund, error) {
	if idempotencyKey == "" {
		return nil, ErrRefundWithoutIdempotencyKey
	}
	token, err := c.bearer(caller)
	if err != nil {
		return nil, err
	}

	body := map[string]any{
		"amount": amount,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("mp: failed to marshal refund body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/payments/"+paymentID+"/refunds", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("mp: failed to create refund request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Idempotency-Key", idempotencyKey)

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, fmt.Errorf("mp: refund request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		respBody, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("mp: refund failed with status %d (failed to read body: %w)", resp.StatusCode, readErr)
		}
		// Typed so callers can distinguish a rejection (4xx: the provider
		// looked at the request and said no) from an outage (5xx/timeout),
		// which need different treatment — see issueRefund.
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var refund Refund
	if err := json.NewDecoder(resp.Body).Decode(&refund); err != nil {
		return nil, fmt.Errorf("mp: failed to decode refund response: %w", err)
	}

	return &refund, nil
}

// VerifyWebhookSignature verifies the X-Signature header from MercadoPago webhooks.
// MercadoPago sends: X-Signature: ts={ts},v1={hash}
// The signed string is: "id:{data.id};request-id:{x-request-id};ts:{ts};"
func (c *MPClient) VerifyWebhookSignature(r *http.Request, dataID string) error {
	// Without a secret there is no boundary to enforce. HMAC-SHA256 keyed on the
	// empty string is something any caller on the internet can compute, so an
	// unconfigured deployment would have accepted every forged webhook and
	// reported it as verified — the callers' whole trust decision, silently
	// inverted by a missing environment variable rather than by any code they
	// can see. Refusing here is what makes "the signature was checked" mean the
	// same thing on every path that calls this.
	if c.webhookSecret == "" {
		return fmt.Errorf("mp: no webhook secret is configured, refusing to verify a signature")
	}

	xSignature := r.Header.Get("X-Signature")
	xRequestID := r.Header.Get("X-Request-Id")

	if xSignature == "" {
		return fmt.Errorf("mp: missing X-Signature header")
	}

	// Parse ts and v1 from X-Signature header.
	var ts, v1 string
	parts := strings.SplitSeq(xSignature, ",")
	for part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "ts":
			ts = kv[1]
		case "v1":
			v1 = kv[1]
		}
	}

	if ts == "" || v1 == "" {
		return fmt.Errorf("mp: invalid X-Signature format")
	}

	// Validate timestamp to prevent replay attacks (allow 5 minute tolerance).
	tsInt, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return fmt.Errorf("mp: invalid timestamp in X-Signature: %w", err)
	}
	now := c.now
	if now == nil {
		now = time.Now
	}
	// Mercado Pago documents ts in milliseconds (ts=1742505638683). A value
	// below 1e12 is read as seconds, which is any date before 2001 in
	// milliseconds and so never a real notification of either kind.
	tsTime := time.Unix(tsInt, 0)
	if tsInt >= 1e12 {
		tsTime = time.UnixMilli(tsInt)
	}
	if now().Sub(tsTime).Abs() > 5*time.Minute {
		return fmt.Errorf("mp: webhook timestamp too old or in the future (ts=%s)", ts)
	}

	// MP docs: when data.id is alphanumeric it must be lowercased before
	// computing the signature (numeric ids are unaffected). Build the signed
	// string with the lowercased id.
	signedStr := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", strings.ToLower(dataID), xRequestID, ts)

	// Compute HMAC-SHA256.
	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	mac.Write([]byte(signedStr))
	expectedMAC := mac.Sum(nil)
	expectedHex := hex.EncodeToString(expectedMAC)

	// Constant-time comparison.
	if !hmac.Equal([]byte(expectedHex), []byte(v1)) {
		return fmt.Errorf("mp: webhook signature verification failed")
	}

	return nil
}
