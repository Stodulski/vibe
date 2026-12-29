package mp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIsInvalidGrant(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"invalid_grant, wrapped":  {fmt.Errorf("refreshing: %w", &APIError{StatusCode: 400, Body: `{"error":"invalid_grant","message":"x","status":400}`}), true},
		"our client credentials":  {&APIError{StatusCode: 400, Body: `{"error":"invalid_client"}`}, false},
		"a body that is not JSON": {&APIError{StatusCode: 400, Body: `<html>invalid_grant</html>`}, false},
		"an outage":               {&APIError{StatusCode: 503, Body: `{"error":"invalid_grant"}`}, false},
		"not an API error":        {errors.New("invalid_grant"), false},
	} {
		if got := IsInvalidGrant(tc.err); got != tc.want {
			t.Errorf("%s: IsInvalidGrant = %v, want %v", name, got, tc.want)
		}
	}
}

func TestIsUnauthorized(t *testing.T) {
	t.Run("401 error", func(t *testing.T) {
		err := &APIError{StatusCode: 401, Body: "unauthorized"}
		if !IsUnauthorized(err) {
			t.Error("expected IsUnauthorized to return true for 401")
		}
	})

	t.Run("400 error", func(t *testing.T) {
		err := &APIError{StatusCode: 400, Body: "bad request"}
		if IsUnauthorized(err) {
			t.Error("expected IsUnauthorized to return false for 400")
		}
	})

	t.Run("non-API error", func(t *testing.T) {
		err := fmt.Errorf("some other error")
		if IsUnauthorized(err) {
			t.Error("expected IsUnauthorized to return false for non-APIError")
		}
	})
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "test-webhook-secret"
	client := NewMPClient("token", secret, "app-id", "client-secret", nil)

	t.Run("valid signature", func(t *testing.T) {
		dataID := "12345"
		requestID := "req-abc"
		ts := fmt.Sprintf("%d", time.Now().Unix())

		signedStr := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", dataID, requestID, ts)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(signedStr))
		v1 := hex.EncodeToString(mac.Sum(nil))

		xSignature := fmt.Sprintf("ts=%s,v1=%s", ts, v1)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", xSignature)
		req.Header.Set("X-Request-Id", requestID)

		err := client.VerifyWebhookSignature(req, dataID)
		if err != nil {
			t.Errorf("expected no error; got %v", err)
		}
	})

	// Mercado Pago documents ts in milliseconds (ts=1742505638683); a value in
	// seconds is still accepted. Either way the signed string carries ts as sent.
	signed := func(dataID, requestID, ts string) *http.Request {
		mac := hmac.New(sha256.New, []byte(secret))
		fmt.Fprintf(mac, "id:%s;request-id:%s;ts:%s;", dataID, requestID, ts)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", fmt.Sprintf("ts=%s,v1=%s", ts, hex.EncodeToString(mac.Sum(nil))))
		req.Header.Set("X-Request-Id", requestID)
		return req
	}

	t.Run("valid signature with ts in milliseconds", func(t *testing.T) {
		ts := fmt.Sprintf("%d", time.Now().UnixMilli())
		if err := client.VerifyWebhookSignature(signed("12345", "req-ms", ts), "12345"); err != nil {
			t.Errorf("expected a millisecond timestamp to verify; got %v", err)
		}
	})

	t.Run("stale ts in milliseconds", func(t *testing.T) {
		ts := fmt.Sprintf("%d", time.Now().Add(-10*time.Minute).UnixMilli())
		if err := client.VerifyWebhookSignature(signed("12345", "req-ms", ts), "12345"); err == nil {
			t.Error("expected a ten-minute-old millisecond timestamp to be refused")
		}
	})

	t.Run("timestamps that are neither now in seconds nor now in milliseconds", func(t *testing.T) {
		for _, ts := range []string{"999999999999", "1000000000000", "-1", "0", "9223372036854775807",
			fmt.Sprintf("%d", time.Now().Add(10*time.Minute).UnixMilli())} {
			if err := client.VerifyWebhookSignature(signed("12345", "req-edge", ts), "12345"); err == nil {
				t.Errorf("ts=%s: expected a refusal", ts)
			}
		}
	})

	t.Run("missing X-Signature header", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		err := client.VerifyWebhookSignature(req, "12345")
		if err == nil {
			t.Error("expected error for missing X-Signature")
		}
	})

	t.Run("invalid signature format", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", "invalid-format")
		err := client.VerifyWebhookSignature(req, "12345")
		if err == nil {
			t.Error("expected error for invalid X-Signature format")
		}
	})

	t.Run("wrong signature value", func(t *testing.T) {
		ts := fmt.Sprintf("%d", time.Now().Unix())
		xSignature := fmt.Sprintf("ts=%s,v1=wrong-hash", ts)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", xSignature)
		req.Header.Set("X-Request-Id", "req-abc")

		err := client.VerifyWebhookSignature(req, "12345")
		if err == nil {
			t.Error("expected error for wrong signature")
		}
	})

	// A deployment that never set MP_WEBHOOK_SECRET has no trust boundary: the key
	// is the empty string, and anyone on the internet can compute HMAC-SHA256 over
	// it. The old code signed with that key and reported the forgery as verified,
	// so every caller's "the signature was checked" was true and meaningless at the
	// same time. The signature is what stands between a stranger and a confirmed
	// booking against captured money, so a missing secret has to refuse, not pass.
	t.Run("no webhook secret configured", func(t *testing.T) {
		unconfigured := NewMPClient("token", "", "app-id", "client-secret", nil)

		dataID := "12345"
		requestID := "req-abc"
		ts := fmt.Sprintf("%d", time.Now().Unix())

		// Exactly what a forger does: sign with the empty key.
		signedStr := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", dataID, requestID, ts)
		mac := hmac.New(sha256.New, []byte(""))
		mac.Write([]byte(signedStr))
		v1 := hex.EncodeToString(mac.Sum(nil))

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", fmt.Sprintf("ts=%s,v1=%s", ts, v1))
		req.Header.Set("X-Request-Id", requestID)

		if err := unconfigured.VerifyWebhookSignature(req, dataID); err == nil {
			t.Error("a client with no webhook secret must refuse to verify anything; it accepted a signature computed with the empty key")
		}
	})

	t.Run("expired timestamp", func(t *testing.T) {
		dataID := "12345"
		requestID := "req-abc"
		ts := fmt.Sprintf("%d", time.Now().Add(-10*time.Minute).Unix())

		signedStr := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", dataID, requestID, ts)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(signedStr))
		v1 := hex.EncodeToString(mac.Sum(nil))

		xSignature := fmt.Sprintf("ts=%s,v1=%s", ts, v1)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", xSignature)
		req.Header.Set("X-Request-Id", requestID)

		err := client.VerifyWebhookSignature(req, dataID)
		if err == nil {
			t.Error("expected error for expired timestamp")
		}
	})

	// Hardcoded vectors computed independently of the Go implementation via:
	//   printf 'id:<id>;request-id:<request-id>;ts:<ts>;' | \
	//     openssl dgst -sha256 -hmac 'test-webhook-secret'
	// This proves the manifest format against a source other than the code
	// under test, and (second vector) proves the data.id lowercasing rule
	// MercadoPago documents for alphanumeric ids.
	t.Run("pinned vector: numeric data.id", func(t *testing.T) {
		pinned := NewMPClient("token", secret, "app-id", "client-secret", nil)
		pinnedNow := time.Unix(1700000000, 0)
		pinned.now = func() time.Time { return pinnedNow }

		dataID := "123456789"
		requestID := "11111111-1111-1111-1111-111111111111"
		ts := "1700000000"
		const wantV1 = "87e0ae38aa39a07d8466b3aa5a6a43f3ed47e09c971bf77e428d99f3273f1c8c"

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", fmt.Sprintf("ts=%s,v1=%s", ts, wantV1))
		req.Header.Set("X-Request-Id", requestID)

		if err := pinned.VerifyWebhookSignature(req, dataID); err != nil {
			t.Errorf("expected pinned numeric-id vector to verify; got %v", err)
		}
	})

	t.Run("pinned vector: uppercase alphanumeric data.id is lowercased", func(t *testing.T) {
		pinned := NewMPClient("token", secret, "app-id", "client-secret", nil)
		pinnedNow := time.Unix(1700000000, 0)
		pinned.now = func() time.Time { return pinnedNow }

		// The raw data.id as MP would send it, uppercase.
		dataID := "ORD01JQ4S"
		requestID := "11111111-1111-1111-1111-111111111111"
		ts := "1700000000"
		// Computed over the LOWERCASED id ("ord01jq4s"), proving the rule.
		const wantV1 = "d9bd32d55d8dfb9cb11bd6a5d96c0c5b45c8b5daba3f9b4801f3fa8aa7fe2759"

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
		req.Header.Set("X-Signature", fmt.Sprintf("ts=%s,v1=%s", ts, wantV1))
		req.Header.Set("X-Request-Id", requestID)

		if err := pinned.VerifyWebhookSignature(req, dataID); err != nil {
			t.Errorf("expected pinned uppercase-id vector (lowercased before HMAC) to verify; got %v", err)
		}
	})
}

func TestGetPayment(t *testing.T) {
	t.Run("successful payment fetch", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/payments/999" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if r.Header.Get("Authorization") != "Bearer test-token" {
				t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
			}

			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(Payment{
				ID:                999,
				Status:            "approved",
				TransactionAmount: 5000,
				ExternalReference: "booking-123",
			}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("test-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		payment, err := client.GetPayment(t.Context(), "999", AsPlatform())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if payment.ID != 999 {
			t.Errorf("want payment ID 999; got %d", payment.ID)
		}
		if payment.Status != "approved" {
			t.Errorf("want status approved; got %s", payment.Status)
		}
	})

	t.Run("uses seller token when provided", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer seller-token" {
				t.Errorf("expected seller-token; got %s", r.Header.Get("Authorization"))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(Payment{ID: 1}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		_, err := client.GetPayment(t.Context(), "1", mustSeller(t, "seller-token"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("non-200 response returns error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			if _, err := w.Write([]byte("not found")); err != nil {
				t.Errorf("w.Write: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		_, err := client.GetPayment(t.Context(), "999", AsPlatform())
		if err == nil {
			t.Error("expected error for 404 response")
		}
	})
}

func TestRefundPayment(t *testing.T) {
	t.Run("successful refund", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/payments/999/refunds" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Errorf("expected POST; got %s", r.Method)
			}

			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("Decode: %v", err)
			}
			if body["amount"] != 50.0 {
				t.Errorf("expected amount 50; got %v", body["amount"])
			}

			w.WriteHeader(http.StatusCreated)
			if err := json.NewEncoder(w).Encode(Refund{ID: 1, Amount: 50, Status: "approved"}); err != nil {
				t.Errorf("Encode: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		refund, err := client.RefundPayment(t.Context(), "999", 50.0, "attempt-1", AsPlatform())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if refund.Status != "approved" {
			t.Errorf("want refund status approved; got %s", refund.Status)
		}
	})

	t.Run("failed refund returns error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			if _, err := w.Write([]byte("cannot refund")); err != nil {
				t.Errorf("w.Write: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		_, err := client.RefundPayment(t.Context(), "999", 50.0, "attempt-1", AsPlatform())
		if err == nil {
			t.Error("expected error for 400 response")
		}
	})
}

// TestCreatePreference_RefusesEveryCallerButASeller is the guard that replaces
// mp.go's platform-token fallback for CreatePreference specifically (see the
// four-site fallback table in design.md — this is the one site where
// MercadoPago accepts the marketplace's own credentials and settles the money
// into the marketplace's account, so unlike GetPayment/
// UpdatePreferenceExpired/RefundPayment, this method must refuse rather than
// fall back).
//
// Both refusals matter, and they are not the same one. The zero Caller is what
// an ignored AsSeller error leaves on the floor; AsPlatform is a call site
// asking for the wrong thing in so many words. Neither may reach MercadoPago.
func TestCreatePreference_RefusesEveryCallerButASeller(t *testing.T) {
	tests := map[string]struct {
		caller  Caller
		wantErr error
	}{
		"no caller named at all":      {caller: Caller{}, wantErr: ErrNoSellerToken},
		"the caller named AsPlatform": {caller: AsPlatform(), wantErr: ErrPlatformCannotSell},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			called := false
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusCreated)
			}))
			defer ts.Close()

			client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
			client.baseURL = ts.URL

			_, err := client.CreatePreference(t.Context(), CreatePreferenceInput{
				BookingID: uuid.New(),
				Caller:    tt.caller,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("want %v; got %v", tt.wantErr, err)
			}
			if called {
				t.Error("CreatePreference must not reach MercadoPago — the marketplace's own credentials settle real money into the wrong account")
			}
		})
	}
}

// mustSeller is AsSeller for the tokens a test hard-codes and knows are
// non-empty. It fails the test rather than returning a Caller the client would
// refuse, so a test never silently exercises the refusal path it did not mean
// to.
func mustSeller(t *testing.T, token string) Caller {
	t.Helper()
	caller, err := AsSeller(token)
	if err != nil {
		t.Fatalf("AsSeller(%q): %v", token, err)
	}
	return caller
}

// TestAnEmptySellerTokenNeverBecomesThePlatform is the whole reason Caller
// exists.
//
// Before it, "" was a second and unwritten way of saying "the marketplace":
// UpdatePreferenceExpired, GetPayment and RefundPayment each read an empty
// seller token as permission to authenticate with the platform's own
// credentials, so a credential that failed to load turned a per-seller call
// into a platform call with nothing at the call site to show for it.
//
// Two claims, and the mutations that break each: make AsSeller accept the
// empty token and the first half fails; make bearer's unnamed-caller arm
// return c.accessToken and the second half fails, because the request reaches
// the server carrying the platform's token.
func TestAnEmptySellerTokenNeverBecomesThePlatform(t *testing.T) {
	unnamed, err := AsSeller("")
	if !errors.Is(err, ErrNoSellerToken) {
		t.Fatalf("AsSeller(\"\") must refuse; got caller %+v, err %v", unnamed, err)
	}

	// The caller a call site is left holding when it ignores that error. Every
	// method must refuse it rather than reach for the platform's credentials.
	var reached []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = append(reached, r.URL.Path+" "+r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := NewMPClient("platform-token", "secret", "app", "client", nil)
	client.baseURL = ts.URL

	calls := map[string]func() error{
		"CreatePreference": func() error {
			_, e := client.CreatePreference(t.Context(), CreatePreferenceInput{BookingID: uuid.New(), Caller: unnamed})
			return e
		},
		"UpdatePreferenceExpired": func() error {
			return client.UpdatePreferenceExpired(t.Context(), "pref-1", unnamed)
		},
		"GetPayment": func() error {
			_, e := client.GetPayment(t.Context(), "999", unnamed)
			return e
		},
		"RefundPayment": func() error {
			_, e := client.RefundPayment(t.Context(), "999", 50.0, "attempt-1", unnamed)
			return e
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if e := call(); !errors.Is(e, ErrNoSellerToken) {
				t.Errorf("%s with an unnamed caller: want ErrNoSellerToken; got %v", name, e)
			}
		})
	}
	if len(reached) != 0 {
		t.Errorf("nothing may reach MercadoPago on a caller built from an empty seller token; got %v", reached)
	}
}

// TestEachMethodSendsTheTokenItsCallerNames crosses the wires on purpose: the
// platform's token and the seller's are different strings, and each method is
// asked for one while the server refuses the other. Swap the two arms of
// bearer and every subtest fails.
func TestEachMethodSendsTheTokenItsCallerNames(t *testing.T) {
	const (
		platformToken = "platform-token"
		sellerToken   = "seller-token"
	)

	tests := map[string]struct {
		call      func(*MPClient, Caller) error
		asSeller  bool
		wantToken string
	}{
		"UpdatePreferenceExpired as the seller": {
			call:      func(c *MPClient, caller Caller) error { return c.UpdatePreferenceExpired(t.Context(), "p", caller) },
			asSeller:  true,
			wantToken: sellerToken,
		},
		"UpdatePreferenceExpired as the platform": {
			call:      func(c *MPClient, caller Caller) error { return c.UpdatePreferenceExpired(t.Context(), "p", caller) },
			wantToken: platformToken,
		},
		"GetPayment as the seller": {
			call:      func(c *MPClient, caller Caller) error { _, e := c.GetPayment(t.Context(), "9", caller); return e },
			asSeller:  true,
			wantToken: sellerToken,
		},
		"GetPayment as the platform": {
			call:      func(c *MPClient, caller Caller) error { _, e := c.GetPayment(t.Context(), "9", caller); return e },
			wantToken: platformToken,
		},
		"RefundPayment as the seller": {
			call: func(c *MPClient, caller Caller) error {
				_, e := c.RefundPayment(t.Context(), "9", 1, "attempt-1", caller)
				return e
			},
			asSeller:  true,
			wantToken: sellerToken,
		},
		"RefundPayment as the platform": {
			call: func(c *MPClient, caller Caller) error {
				_, e := c.RefundPayment(t.Context(), "9", 1, "attempt-1", caller)
				return e
			},
			wantToken: platformToken,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var got string
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{}`)); err != nil {
					t.Errorf("w.Write: %v", err)
				}
			}))
			defer ts.Close()

			client := NewMPClient(platformToken, "secret", "app", "client", nil)
			client.baseURL = ts.URL

			caller := AsPlatform()
			if tt.asSeller {
				caller = mustSeller(t, sellerToken)
			}
			if err := tt.call(client, caller); err != nil {
				t.Fatalf("call: %v", err)
			}
			if got != "Bearer "+tt.wantToken {
				t.Errorf("want %q; got %q", "Bearer "+tt.wantToken, got)
			}
		})
	}
}

// TestFallbackAsymmetryIsPreserved guards the three MPClient methods that
// MUST keep accepting AsPlatform, deliberately, unlike CreatePreference
// above:
//
//   - GetPayment: internal/payments' processPaymentWebhook calls it as the
//     platform on every webhook, because MercadoPago's marketplace API lets
//     the app owner read any payment under its own app_id and the seller who
//     collected the money is not known until the payment says so. Refusing
//     here breaks webhook payment confirmation — the step that marks a
//     booking paid.
//   - UpdatePreferenceExpired and RefundPayment: MercadoPago rejects both
//     against the wrong account, so trying as the platform is safe
//     (loud-but-continue is the design), and cron.go / cancel.go rely on the
//     call still going out rather than being refused.
//
// Caller made the choice explicit; it did not remove it. If a future edit
// "makes the four consistent" with CreatePreference's refusal, this test is
// the one that must fail — see design.md's apply-time warning.
func TestFallbackAsymmetryIsPreserved(t *testing.T) {
	t.Run("GetPayment as the platform still works", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer platform-token" {
				t.Errorf("want the platform token; got %s", r.Header.Get("Authorization"))
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(Payment{ID: 1}); err != nil {
				t.Fatalf("Encode: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("platform-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		if _, err := client.GetPayment(t.Context(), "1", AsPlatform()); err != nil {
			t.Fatalf("GetPayment(ctx, id, AsPlatform()) must still succeed against the platform token; got %v", err)
		}
	})

	t.Run("UpdatePreferenceExpired as the platform still works", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer platform-token" {
				t.Errorf("want the platform token; got %s", r.Header.Get("Authorization"))
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer ts.Close()

		client := NewMPClient("platform-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		if err := client.UpdatePreferenceExpired(t.Context(), "pref-1", AsPlatform()); err != nil {
			t.Fatalf("UpdatePreferenceExpired(ctx, id, AsPlatform()) must still succeed against the platform token; got %v", err)
		}
	})

	t.Run("RefundPayment as the platform still works", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer platform-token" {
				t.Errorf("want the platform token; got %s", r.Header.Get("Authorization"))
			}
			w.WriteHeader(http.StatusCreated)
			if err := json.NewEncoder(w).Encode(Refund{ID: 1, Amount: 50, Status: "approved"}); err != nil {
				t.Fatalf("Encode: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("platform-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		if _, err := client.RefundPayment(t.Context(), "999", 50.0, "attempt-1", AsPlatform()); err != nil {
			t.Fatalf("RefundPayment(ctx, id, amount, key, AsPlatform()) must still succeed against the platform token; got %v", err)
		}
	})
}

// TestCreatePreferenceBuildsBackURLsFromInput pins design.md Decision 3:
// internal/mp builds no client-facing URL at all — back_urls comes straight
// from input.BackURLs, which the caller (internal/booklink, through
// internal/bookings/public.go) already built.
func TestCreatePreferenceBuildsBackURLsFromInput(t *testing.T) {
	var captured map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(Preference{ID: "pref-1"}); err != nil {
			t.Fatalf("Encode: %v", err)
		}
	}))
	defer ts.Close()

	client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
	client.baseURL = ts.URL

	input := CreatePreferenceInput{
		BookingID:   uuid.New(),
		ComplexName: "Acme Padel",
		CourtName:   "Court 1",
		Date:        "2025-06-15",
		StartTime:   "18:00",
		Amount:      10000,
		Caller:      mustSeller(t, "seller-token"),
		BackURLs: BackURLs{
			Success: "https://vibe.test/c/acme/book/success?booking_id=abc",
			Failure: "https://vibe.test/c/acme/book?error=payment_failed",
			Pending: "https://vibe.test/c/acme/book/success?booking_id=abc&status=pending",
		},
		BackendURL: "https://api.vibe.test",
	}

	if _, err := client.CreatePreference(t.Context(), input); err != nil {
		t.Fatalf("CreatePreference: %v", err)
	}

	backURLs, ok := captured["back_urls"].(map[string]any)
	if !ok {
		t.Fatalf("captured request has no back_urls object: %v", captured)
	}
	if backURLs["success"] != input.BackURLs.Success {
		t.Errorf("back_urls.success = %v, want %v", backURLs["success"], input.BackURLs.Success)
	}
	if backURLs["failure"] != input.BackURLs.Failure {
		t.Errorf("back_urls.failure = %v, want %v", backURLs["failure"], input.BackURLs.Failure)
	}
	if backURLs["pending"] != input.BackURLs.Pending {
		t.Errorf("back_urls.pending = %v, want %v", backURLs["pending"], input.BackURLs.Pending)
	}
}

// TestTitleDateReadsAsADateAfterMercadoPagoStripsPunctuation pins the checkout
// title date format: MercadoPago renders "04/09" as "0409", so the title uses a
// month abbreviation instead.
func TestTitleDateReadsAsADateAfterMercadoPagoStripsPunctuation(t *testing.T) {
	cases := map[string]string{
		"2026-09-04": "4 sep",
		"2026-12-25": "25 dic",
		"2026-01-01": "1 ene",
		"not-a-date": "not-a-date",
	}
	for in, want := range cases {
		if got := titleDate(in); got != want {
			t.Errorf("titleDate(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCreatePreferenceDescribesTheBookingWithoutASport pins what the payer
// reads: the item description names no sport, since a complex can run any of
// seven, and the card statement carries the neutral "VIBE RESERVA".
func TestCreatePreferenceDescribesTheBookingWithoutASport(t *testing.T) {
	var captured map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(Preference{ID: "pref-1"}); err != nil {
			t.Errorf("Encode: %v", err)
		}
	}))
	defer ts.Close()

	client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
	client.baseURL = ts.URL

	input := CreatePreferenceInput{
		BookingID:   uuid.New(),
		ComplexName: "Acme",
		CourtName:   "Cancha 1",
		Date:        "2025-06-15",
		StartTime:   "18:00",
		Amount:      10000,
		Caller:      mustSeller(t, "seller-token"),
		BackendURL:  "https://api.vibe.test",
	}
	if _, err := client.CreatePreference(t.Context(), input); err != nil {
		t.Fatalf("CreatePreference: %v", err)
	}

	items, ok := captured["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("captured request has no single item: %v", captured["items"])
	}
	item, _ := items[0].(map[string]any)
	if want := "Acme - Cancha 1 - 15 jun 18:00 hs"; item["title"] != want {
		t.Errorf("title = %q, want %q", item["title"], want)
	}
	if want := "Seña para reserva en Acme. Cancha 1, 15 jun a las 18:00 hs."; item["description"] != want {
		t.Errorf("description = %q, want %q", item["description"], want)
	}
	if captured["statement_descriptor"] != "VIBE RESERVA" {
		t.Errorf("statement_descriptor = %v, want VIBE RESERVA", captured["statement_descriptor"])
	}
}

func TestExchangeOAuthCode(t *testing.T) {
	serve := func(t *testing.T, status int, body string) *MPClient {
		t.Helper()
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/oauth/token" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(ts.Close)

		client := NewMPClient("platform", "secret", "app", "client", nil)
		client.baseURL = ts.URL
		return client
	}

	t.Run("returns the tokens on 200", func(t *testing.T) {
		client := serve(t, http.StatusOK, `{"access_token":"AT","refresh_token":"RT","user_id":42,"expires_in":15552000}`)

		tokens, err := client.ExchangeOAuthCode(t.Context(), "code", "https://x/cb", "verifier")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tokens.AccessToken != "AT" || tokens.RefreshToken != "RT" || tokens.UserID != 42 {
			t.Errorf("wrong tokens: %+v", tokens)
		}
	})

	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity} {
		t.Run(fmt.Sprintf("a %d is a rejected code", status), func(t *testing.T) {
			client := serve(t, status, `{"error":"invalid_grant","message":"Invalid authorization code"}`)

			_, err := client.ExchangeOAuthCode(t.Context(), "code", "https://x/cb", "verifier")
			if !errors.Is(err, ErrOAuthRejected) {
				t.Fatalf("want ErrOAuthRejected; got %v", err)
			}
			if errors.Is(err, ErrOAuthUnavailable) {
				t.Error("a rejected code must not also read as an outage")
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
				t.Errorf("the status must stay reachable for the log; got %v", err)
			}
		})
	}

	for _, status := range []int{
		http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestTimeout,
		http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
	} {
		t.Run(fmt.Sprintf("a %d is no verdict on the code", status), func(t *testing.T) {
			client := serve(t, status, `{"error":"secret-body-detail"}`)

			_, err := client.ExchangeOAuthCode(t.Context(), "code", "https://x/cb", "verifier")
			if !errors.Is(err, ErrOAuthUnavailable) {
				t.Fatalf("want ErrOAuthUnavailable; got %v", err)
			}
			if errors.Is(err, ErrOAuthRejected) {
				t.Error("an outage must not read as a rejected code")
			}
			if strings.Contains(err.Error(), "secret-body-detail") {
				t.Errorf("the response body must not be in an error that is logged at error level; got %v", err)
			}
		})
	}

	t.Run("a transport failure is no verdict on the code", func(t *testing.T) {
		client := NewMPClient("platform", "secret", "app", "client", nil)
		client.baseURL = "http://127.0.0.1:1" // nothing listens here

		_, err := client.ExchangeOAuthCode(t.Context(), "code", "https://x/cb", "verifier")
		if !errors.Is(err, ErrOAuthUnavailable) {
			t.Errorf("want ErrOAuthUnavailable; got %v", err)
		}
	})

	t.Run("an unreadable 200 is no verdict on the code", func(t *testing.T) {
		client := serve(t, http.StatusOK, `not json`)

		_, err := client.ExchangeOAuthCode(t.Context(), "code", "https://x/cb", "verifier")
		if !errors.Is(err, ErrOAuthUnavailable) {
			t.Errorf("want ErrOAuthUnavailable; got %v", err)
		}
	})
}

// TestWithBaseURLRoutesPreferencesAndOAuth pins the end-to-end suite's seam:
// an override reaches both the checkout preference and the OAuth exchange, so
// a fake MercadoPago sees every call the backend makes.
func TestWithBaseURLRoutesPreferencesAndOAuth(t *testing.T) {
	var paths []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/checkout/preferences":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"pref-1","init_point":"http://fake/checkout/pref-1"}`)
		case "/oauth/token":
			_, _ = io.WriteString(w, `{"access_token":"a","refresh_token":"r","user_id":42,"expires_in":60}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	client := NewMPClient("token", "secret", "app", "client", nil, WithBaseURL(ts.URL+"/"))

	seller, err := AsSeller("seller-token")
	if err != nil {
		t.Fatalf("AsSeller: %v", err)
	}
	pref, err := client.CreatePreference(t.Context(), CreatePreferenceInput{
		BookingID: uuid.New(), Amount: 1000, Caller: seller, BackendURL: "http://localhost:8080",
	})
	if err != nil {
		t.Fatalf("CreatePreference: %v", err)
	}
	if pref.ID != "pref-1" {
		t.Errorf("preference id = %q, want pref-1", pref.ID)
	}

	tokens, err := client.ExchangeOAuthCode(t.Context(), "code", "http://localhost/cb", "")
	if err != nil {
		t.Fatalf("ExchangeOAuthCode: %v", err)
	}
	if tokens.UserID != 42 {
		t.Errorf("user id = %d, want 42", tokens.UserID)
	}

	want := []string{"POST /checkout/preferences", "POST /oauth/token"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("fake saw %v, want %v", paths, want)
	}
}

// TestWithBaseURLEmptyKeepsTheRealAPI keeps an unset override from pointing
// the client at nothing.
func TestWithBaseURLEmptyKeepsTheRealAPI(t *testing.T) {
	client := NewMPClient("token", "secret", "app", "client", nil, WithBaseURL(""))
	if client.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want %q", client.baseURL, DefaultBaseURL)
	}
}

// GetPreference reads back a checkout link the seller already created, as the
// seller: a visitor whose card was rejected pays again on the same link.
func TestGetPreference(t *testing.T) {
	t.Run("reads the link as the seller", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/checkout/preferences/pref-1" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("Authorization") != "Bearer seller-token" {
				t.Errorf("want the seller's token; got %s", r.Header.Get("Authorization"))
			}
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{"id":"pref-1","init_point":"https://mp.test/checkout?pref_id=pref-1"}`)); err != nil {
				t.Errorf("w.Write: %v", err)
			}
		}))
		defer ts.Close()

		client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		pref, err := client.GetPreference(t.Context(), "pref-1", mustSeller(t, "seller-token"))
		if err != nil {
			t.Fatalf("GetPreference: %v", err)
		}
		if pref.ID != "pref-1" || pref.InitPoint != "https://mp.test/checkout?pref_id=pref-1" {
			t.Errorf("got %+v", pref)
		}
	})

	t.Run("a refusal is an APIError", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer ts.Close()

		client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
		client.baseURL = ts.URL

		_, err := client.GetPreference(t.Context(), "pref-1", mustSeller(t, "seller-token"))
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
			t.Errorf("want a 404 APIError; got %v", err)
		}
	})

	t.Run("the platform cannot read a seller's link", func(t *testing.T) {
		client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
		if _, err := client.GetPreference(t.Context(), "pref-1", AsPlatform()); !errors.Is(err, ErrPlatformCannotSell) {
			t.Errorf("want ErrPlatformCannotSell; got %v", err)
		}
	})
}

// A preference read back says whether its link still takes payments: the
// failure page must not hand back a link the expiry sweep already closed.
func TestPreferenceClosedAt(t *testing.T) {
	now := time.Date(2026, 11, 21, 21, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		body string
		want bool
	}{
		{"closed by ExpirePreference", `{"id":"p","expires":true,"expiration_date_to":"2026-11-21T17:59:00.000-03:00"}`, true},
		{"still open", `{"id":"p","expires":true,"expiration_date_to":"2026-11-21T18:05:00.000-03:00"}`, false},
		{"never expires", `{"id":"p","expires":false,"expiration_date_to":"2026-11-21T17:59:00.000-03:00"}`, false},
		{"no expiry", `{"id":"p"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p Preference
			if err := json.Unmarshal([]byte(tc.body), &p); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got := p.ClosedAt(now); got != tc.want {
				t.Errorf("ClosedAt = %v, want %v", got, tc.want)
			}
		})
	}
}

// L19: the payer reads what they are paying for. A checkout that charges the
// whole price is the booking's payment, not a seña.
func TestCreatePreferenceNamesAFullPaymentAsThePayment(t *testing.T) {
	var captured map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decoding request body: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(Preference{ID: "pref-1"}); err != nil {
			t.Errorf("Encode: %v", err)
		}
	}))
	defer ts.Close()

	client := NewMPClient("marketplace-token", "secret", "app", "client", nil)
	client.baseURL = ts.URL

	input := CreatePreferenceInput{
		BookingID: uuid.New(), ComplexName: "Acme", CourtName: "Cancha 1",
		Date: "2025-06-15", StartTime: "18:00", Amount: 10000, FullPayment: true,
		Caller: mustSeller(t, "seller-token"), BackendURL: "https://api.vibe.test",
	}
	if _, err := client.CreatePreference(t.Context(), input); err != nil {
		t.Fatalf("CreatePreference: %v", err)
	}
	items, _ := captured["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("captured request has no single item: %v", captured["items"])
	}
	item, _ := items[0].(map[string]any)
	if want := "Pago de la reserva en Acme. Cancha 1, 15 jun a las 18:00 hs."; item["description"] != want {
		t.Errorf("description = %q, want %q", item["description"], want)
	}
}

// The idempotency key MercadoPago deduplicates a refund by is the caller's
// attempt, not the payment and the amount: two refunds of the same sum on one
// payment are two refunds, and a refund with no attempt named is not sent.
func TestRefundPaymentSendsTheAttemptsIdempotencyKey(t *testing.T) {
	var keys []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("X-Idempotency-Key"))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":1,"amount":50,"status":"approved"}`))
	}))
	defer ts.Close()
	client := NewMPClient("token", "secret", "app", "client", nil)
	client.baseURL = ts.URL

	for _, key := range []string{"refund-attempt-a", "refund-attempt-b"} {
		if _, err := client.RefundPayment(t.Context(), "999", 50.0, key, AsPlatform()); err != nil {
			t.Fatalf("RefundPayment(%q): %v", key, err)
		}
	}
	if len(keys) != 2 || keys[0] != "refund-attempt-a" || keys[1] != "refund-attempt-b" {
		t.Errorf("each refund must carry its own attempt's key; MercadoPago saw %q", keys)
	}

	if _, err := client.RefundPayment(t.Context(), "999", 50.0, "", AsPlatform()); !errors.Is(err, ErrRefundWithoutIdempotencyKey) {
		t.Errorf("a refund with no key must be refused; got %v", err)
	}
	if len(keys) != 2 {
		t.Errorf("a refund with no key must never reach MercadoPago; it saw %d calls", len(keys))
	}
}
