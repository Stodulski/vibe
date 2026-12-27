package complexes

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/httpx"
)

func igSignedRequest(secret, userID string, issuedAt time.Time) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(
		`{"algorithm":"HMAC-SHA256","issued_at":` + strconv.FormatInt(issuedAt.Unix(), 10) + `,"user_id":"` + userID + `"}`))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) + "." + payload
}

func postSigned(t *testing.T, handler http.HandlerFunc, signed string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"signed_request": {signed}}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

// Meta's callback removes the named account's connection from every complex,
// whichever of the two ids it uses, and leaves other accounts and a connection
// made after it was signed alone. A forged one removes nothing.
func TestInstagramDeauthRemovesOnlyTheSignedAccountsConnections(t *testing.T) {
	signedAt := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, secret, userID string
		removed              int
		status               int
	}{
		{"professional account id", igAppSecret, "1784", 2, http.StatusOK},
		{"app-scoped id", igAppSecret, "1020", 2, http.StatusOK},
		{"an account nobody connected", igAppSecret, "999", 0, http.StatusOK},
		{"signed with another secret", "not-the-secret", "1784", 0, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, recorder, logger := newMemIGStore(), &stubRecorder{}, slog.New(slog.DiscardHandler)
			later, other := uuid.New(), uuid.New()
			for id, c := range map[uuid.UUID]complexstore.InstagramConnection{
				uuid.New(): {InstagramUserID: "1784", AppScopedUserID: "1020", ConnectedAt: signedAt.Add(-time.Hour)},
				uuid.New(): {InstagramUserID: "1784", AppScopedUserID: "1020", ConnectedAt: signedAt.Add(-48 * time.Hour)},
				later:      {InstagramUserID: "1784", AppScopedUserID: "1020", ConnectedAt: signedAt.Add(time.Minute)},
				other:      {InstagramUserID: "5555", AppScopedUserID: "6666", ConnectedAt: signedAt.Add(-time.Hour)},
			} {
				store.conns[id] = &c
			}
			d := NewInstagramDeauth(store, recorder, InstagramDeauthConfig{AppSecret: igAppSecret, StatusURL: "https://vibe.test/p"},
				httpx.NewResponder(logger), logger)

			w := postSigned(t, d.Delete, igSignedRequest(tc.secret, tc.userID, signedAt))
			if w.Code != tc.status {
				t.Fatalf("status = %d (%s), want %d", w.Code, w.Body.String(), tc.status)
			}
			if got := 4 - len(store.conns); got != tc.removed {
				t.Fatalf("%d connections removed, want %d", got, tc.removed)
			}
			if store.conns[later] == nil || store.conns[other] == nil {
				t.Fatal("a newer or another account's connection was removed")
			}
			if tc.status == http.StatusOK {
				var body map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["url"] == "" || body["confirmation_code"] == "" {
					t.Fatalf("body = %s, want the url and the confirmation code", w.Body.String())
				}
			}
		})
	}
}
