package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// publicRoutes is the allowlist of endpoints that are reachable without a
// session, each with the reason it is public. Every other registered route
// must reject an anonymous request.
//
// This map is the point of the whole test: adding an endpoint forces a choice
// between guarding it and writing down here, in review, why it is open. The
// previous arrangement relied on someone remembering to write a 401 test per
// handler, which is how the Places proxy briefly shipped unguarded.
var publicRoutes = map[string]string{
	"GET /api/v1/healthcheck":                                                                       "readiness probe for the platform",
	"GET /api/v1/livez":                                                                             "liveness probe: a restart policy has no session",
	"GET /api/v1/sitemap.xml":                                                                       "crawled by search engines",
	"GET /api/sitemap.xml":                                                                          "the 301 to the line above, for indexes that still hold the old path",
	"GET /api/v1/public/hubs":                                                                       "city hub index as JSON, read anonymously by the public site's server render",
	"GET /api/v1/public/hubs/{city}/data":                                                           "one city hub as JSON, read anonymously by the public site's server render",
	"GET /api/v1/public/complexes/{slug}":                                                           "the public booking page for a complex",
	"GET /api/v1/public/complexes/{slug}/availability":                                              "slot grid on the public booking page",
	"GET /api/v1/public/complexes/{slug}/next-available":                                            "looks past a full day for the next one with room on the storefront",
	"POST /api/v1/public/complexes/{slug}/waitlist":                                                 "adds an email to the waitlist for a fully booked day, from the storefront without an account",
	"POST /api/v1/public/complexes/{slug}/waitlist/places":                                          "adds an email to the waitlist for one full event, tournament category or court slot, from the storefront without an account",
	"GET /api/v1/public/complexes/{slug}/events":                                                    "the open-play events a visitor can sign up for, on the complex's public page",
	"GET /api/v1/public/complexes/{slug}/events/{eventID}":                                          "one open-play event, for its shareable sign-up page",
	"POST /api/v1/public/complexes/{slug}/events/{eventID}/registrations":                           "a person signs up for an open-play event and pays, with no account",
	"GET /api/v1/public/event-registrations/status":                                                 "a person reads their own event spot, authenticated by the registration token",
	"POST /api/v1/public/event-registrations/cancel":                                                "a person cancels their own event spot, authenticated by the registration token",
	"POST /api/v1/public/event-registrations/checkout":                                              "a person goes back to pay their own held event spot, authenticated by the registration token",
	"GET /api/v1/public/complexes/{slug}/tournaments":                                               "the tournaments a visitor can follow or sign up for, on the complex's public page",
	"GET /api/v1/public/complexes/{slug}/tournaments/{tournamentID}":                                "one tournament with its draw and schedule, for its shareable page",
	"POST /api/v1/public/complexes/{slug}/tournaments/{tournamentID}/categories/{categoryID}/pairs": "a person signs up a pair for a tournament category and pays, with no account",
	"GET /api/v1/public/tournament-registrations/status":                                            "a person reads their own pair's spot, authenticated by the registration token",
	"POST /api/v1/public/tournament-registrations/cancel":                                           "a person withdraws their own pair, authenticated by the registration token",
	"POST /api/v1/public/tournament-registrations/checkout":                                         "a person goes back to pay their own held pair, authenticated by the registration token",
	"PUT /api/v1/social/posts/{id}":                                                                 "public: the content sync authenticates with a GitHub Actions OIDC token, not a session",
	"PUT /api/v1/social/posts/{id}/media/{name}":                                                    "public: the content sync uploads media with its GitHub Actions OIDC token, not a session",
	"POST /api/v1/social/reconcile":                                                                 "public: the content sync reconciles with its GitHub Actions OIDC token, not a session",
	"POST /api/v1/instagram/uninstall":                                                              "public: Meta posts the deauthorize callback with no session; the signed_request HMAC, keyed by the app secret, is the authentication",
	"POST /api/v1/instagram/delete":                                                                 "public: Meta posts the data-deletion callback with no session; the signed_request HMAC, keyed by the app secret, is the authentication",
	"GET /api/v1/instagram/callback":                                                                "public: Meta redirects the owner's browser here; the state cookie set by connect and the single-use attempt it names are the check, and the complex comes from that attempt",
	"GET /api/v1/social/threads/callback":                                                           "public: Meta redirects the owner's browser here; the state cookie set by connect is the check, and the code is exchanged server-side",
	"POST /api/v1/social/threads/uninstall":                                                         "public: Meta posts the uninstall callback with no session; the signed_request HMAC, keyed by the app secret, is the authentication",
	"POST /api/v1/social/threads/delete":                                                            "public: Meta posts the data-deletion callback with no session; the signed_request HMAC, keyed by the app secret, is the authentication",
	"POST /api/v1/public/email/unsubscribe": "reached from the link in a lifecycle email, before any session " +
		"exists; the signed token is the whole authentication",
	"POST /api/v1/public/leads/abandoned-registration": "captures an email left on the register form " +
		"or the Google sign-up before an account exists, so there is no session yet",

	"POST /api/v1/auth/register":        "creates the account, so there is no session yet",
	"POST /api/v1/auth/login":           "establishes the session",
	"POST /api/v1/auth/google/complete": "creates the account from a profile token; there is no session yet",
	"GET /api/v1/auth/google/start": "sends the browser to Google's own consent screen; there is no " +
		"session yet, and its own defence is the state cookie it sets, not one",
	"POST /api/v1/auth/google/finish": "completes the OIDC code exchange the callback page started; " +
		"the session it establishes is the one that did not exist yet",
	"POST /api/v1/auth/refresh":             "runs on an expired access token by design",
	"POST /api/v1/auth/logout":              "must succeed even with an already-invalid session",
	"POST /api/v1/auth/verify-email":        "reached from an emailed link, before first login",
	"POST /api/v1/auth/resend-verification": "reached before the account can log in",
	"POST /api/v1/auth/forgot-password":     "the user cannot log in, that is the point",
	"POST /api/v1/auth/reset-password":      "authenticated by the emailed token, not a session",
	"POST /api/v1/auth/confirm-email-change": "authenticated by the emailed token, not a session, " +
		"the same posture as /auth/reset-password",

	"POST /api/v1/book":                       "public booking: clients book without an account",
	"GET /api/v1/book/status":                 "clients check their booking by token, without an account",
	"GET /api/v1/book/cancel-info":            "same, before cancelling",
	"POST /api/v1/book/cancel":                "clients cancel their own booking without an account",
	"POST /api/v1/book/checkout/retry":        "a visitor whose payment failed pays again, authenticated by the booking's link token",
	"POST /api/v1/book/checkout/release":      "a visitor whose payment failed gives the slot back, authenticated by the booking's link token",
	"POST /api/v1/book/holds":                 "the storefront holds the slot a visitor picked, before they have an account or a booking",
	"POST /api/v1/book/holds/{token}/release": "the visitor lets their slot hold go, authenticated by the hold's own token",
	"POST /api/v1/book/holds/{token}/leave":   "the visitor left the confirm page; the hold goes a minute later, authenticated by the hold's own token",
	"POST /api/v1/book/holds/{token}/reclaim": "the visitor came back to the confirm page and takes the hold back, authenticated by the hold's own token",

	"POST /api/v1/webhooks/mercadopago": "authenticated by MercadoPago's signature, not a session",

	"GET /api/v1/openapi.json": "this API's own machine-readable contract, read by tooling before any session exists",
	"GET /api/v1/openapi.yaml": "same document, raw bytes",
	"GET /api/v1/docs":         "the interactive reference built from the document above",

	"GET /.well-known/api-catalog": "RFC 9727 discovery document, read by an agent before any session exists",
}

type recordedRoute struct {
	method string
	path   string
}

// routeRecorder captures the route table instead of serving it.
type routeRecorder struct {
	routes []recordedRoute
}

func (rr *routeRecorder) HandlerFunc(method, path string, _ http.HandlerFunc) {
	rr.routes = append(rr.routes, recordedRoute{method, path})
}

func (rr *routeRecorder) Handler(method, path string, _ http.Handler) {
	rr.routes = append(rr.routes, recordedRoute{method, path})
}

// recordRoutes returns every route the application registers.
func recordRoutes(t *testing.T, app *application) []recordedRoute {
	t.Helper()

	rr := &routeRecorder{}
	app.registerRoutes(rr)
	if len(rr.routes) == 0 {
		t.Fatal("no routes were registered; the audit would pass vacuously")
	}
	return rr.routes
}

// concretePath substitutes router wildcards with values that parse, so the
// request reaches the guard rather than failing earlier on a malformed id.
func concretePath(path string) string {
	segments := strings.Split(path, "/")
	for i, s := range segments {
		if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
			continue
		}
		if s == "{slug}" {
			segments[i] = "some-complex"
			continue
		}
		segments[i] = uuid.New().String()
	}
	return strings.Join(segments, "/")
}

// TestEveryRouteIsGuarded walks the registered route table and asserts that
// every endpoint outside publicRoutes rejects a request carrying no
// credentials.
//
// It replaces the per-handler 401 tests, which only covered the endpoints
// somebody remembered to write one for.
func TestEveryRouteIsGuarded(t *testing.T) {
	app := newTestApplication(t)
	routes := recordRoutes(t, app)
	ts := newTestServer(t, app)

	for _, rt := range routes {
		key := rt.method + " " + rt.path
		if _, public := publicRoutes[key]; public {
			continue
		}
		if strings.HasPrefix(rt.path, "/debug/") {
			continue // registered only when pprof is explicitly enabled
		}

		t.Run(key, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), rt.method, ts.URL+concretePath(rt.path), nil)
			if err != nil {
				t.Fatal(err)
			}

			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()

			// 401 is the expected rejection. A state-changing method may be
			// stopped one layer earlier by CSRF, which is also a rejection.
			if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
				return
			}
			t.Errorf("anonymous request was not rejected: want 401 or 403; got %d\n"+
				"either guard this route, or add %q to publicRoutes with the reason it is open",
				resp.StatusCode, key)
		})
	}
}

// TestPublicRouteAllowlistIsCurrent fails when publicRoutes names an endpoint
// that no longer exists, so a deleted route cannot leave a stale exemption
// behind for a future route with the same path to inherit.
func TestPublicRouteAllowlistIsCurrent(t *testing.T) {
	app := newTestApplication(t)

	registered := make(map[string]bool)
	for _, rt := range recordRoutes(t, app) {
		registered[rt.method+" "+rt.path] = true
	}

	for key := range publicRoutes {
		if !registered[key] {
			t.Errorf("publicRoutes exempts %q, which is not a registered route; remove it", key)
		}
	}
}
