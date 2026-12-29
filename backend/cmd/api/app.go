package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/stodulski/vibe-server/internal/audit"
	"github.com/stodulski/vibe-server/internal/auth"
	"github.com/stodulski/vibe-server/internal/bookings"
	"github.com/stodulski/vibe-server/internal/campaign"
	"github.com/stodulski/vibe-server/internal/cashbox"
	"github.com/stodulski/vibe-server/internal/circuitbreaker"
	"github.com/stodulski/vibe-server/internal/clients"
	"github.com/stodulski/vibe-server/internal/complexes"
	"github.com/stodulski/vibe-server/internal/courts"
	"github.com/stodulski/vibe-server/internal/crypto"
	"github.com/stodulski/vibe-server/internal/data"
	openplay "github.com/stodulski/vibe-server/internal/events"
	"github.com/stodulski/vibe-server/internal/googleid"
	"github.com/stodulski/vibe-server/internal/health"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/indexnow"
	"github.com/stodulski/vibe-server/internal/instagram"
	"github.com/stodulski/vibe-server/internal/jobs"
	"github.com/stodulski/vibe-server/internal/leads"
	"github.com/stodulski/vibe-server/internal/lifecycle"
	"github.com/stodulski/vibe-server/internal/mailer"
	"github.com/stodulski/vibe-server/internal/middleware"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/notifications"
	"github.com/stodulski/vibe-server/internal/openapi"
	"github.com/stodulski/vibe-server/internal/payments"
	"github.com/stodulski/vibe-server/internal/places"
	"github.com/stodulski/vibe-server/internal/platform/config"
	platformdb "github.com/stodulski/vibe-server/internal/platform/db"
	platformredis "github.com/stodulski/vibe-server/internal/platform/redis"
	"github.com/stodulski/vibe-server/internal/products"
	"github.com/stodulski/vibe-server/internal/publicsite"
	"github.com/stodulski/vibe-server/internal/realtime"
	"github.com/stodulski/vibe-server/internal/reporting"
	"github.com/stodulski/vibe-server/internal/sales"
	"github.com/stodulski/vibe-server/internal/scheduler"
	"github.com/stodulski/vibe-server/internal/social"
	socialmeta "github.com/stodulski/vibe-server/internal/social/meta"
	socialstore "github.com/stodulski/vibe-server/internal/social/store"
	socialthreads "github.com/stodulski/vibe-server/internal/social/threads"
	"github.com/stodulski/vibe-server/internal/storage"
	"github.com/stodulski/vibe-server/internal/stores"
	"github.com/stodulski/vibe-server/internal/tournaments"
	"github.com/stodulski/vibe-server/internal/turnstile"
	"github.com/stodulski/vibe-server/internal/waitlist"
)

// deps holds the values newApplication cannot derive from cfg: the
// substitution boundary between a real deployment and a test. Everything
// else the application needs is built inside the constructor from cfg alone.
type deps struct {
	logger *slog.Logger
	// models is the full set of stores. All 18 are required — see
	// validateDeps.
	models stores.Stores
	// db backs the database health probe only; it MAY be nil (health then
	// reports "not configured" instead of failing).
	db *platformdb.Pool
	// rdb backs Redis-dependent features; a nil value falls back to the
	// in-memory blacklist, hub, rate limiter and notification queue.
	rdb *platformredis.Client
	// storage MAY be nil (no R2 configured).
	storage storage.ObjectStorage
	// privateStorage is the bucket no public domain serves, read only through
	// presigned GETs. It MAY be nil (no R2_PRIVATE_BUCKET_NAME), and the
	// payments-export endpoints then answer 501.
	privateStorage storage.ObjectStorage
	// socialMedia stores the media of Vibe's own posts. It MAY be nil (no R2), and
	// the sync's media uploads then answer 501.
	socialMedia social.MediaStorage
	// keys seals the Threads token at rest. It is the credential keyring, the
	// same one that seals MercadoPago credentials. Nil makes Threads refuse to store.
	keys *crypto.Keyring
	// trustedProxies is the parsed -trusted-proxies/TRUSTED_PROXIES set: the
	// peers allowed to rewrite the client address. It arrives through deps
	// rather than through cfg because parsing it produces an internal/httpx
	// type, and the configuration package holds no domain types.
	trustedProxies httpx.TrustedProxies
}

// validateDeps checks that every store stores.Stores composes is present,
// naming the ones that are not.
//
// This runs before any constructor below is called — the gap the checklist
// it replaces (application.unwiredDependencies, cmd/api/main.go) could not
// close: that guard ran after eight handlers were already built, so it could
// not cover a store a handler captures before the guard's own call site. A
// store is a leaf dependency with nothing upstream of it in this
// constructor, so checking it first has no such gap.
func validateDeps(d deps) error {
	stores := []struct {
		name    string
		present bool
	}{
		{"models.Users", d.models.Users != nil},
		{"models.UserIdentities", d.models.UserIdentities != nil},
		{"models.Complexes", d.models.Complexes != nil},
		{"models.Instagram", d.models.Instagram != nil},
		{"models.InstagramStories", d.models.InstagramStories != nil},
		{"models.Courts", d.models.Courts != nil},
		{"models.Bookings", d.models.Bookings != nil},
		{"models.Events", d.models.Events != nil},
		{"models.Tournaments", d.models.Tournaments != nil},
		{"models.Waitlist", d.models.Waitlist != nil},
		{"models.PlaceWaitlist", d.models.PlaceWaitlist != nil},
		{"models.Leads", d.models.Leads != nil},
		{"models.Lifecycle", d.models.Lifecycle != nil},
		{"models.BookingLinkTokens", d.models.BookingLinkTokens != nil},
		{"models.Tokens", d.models.Tokens != nil},
		{"models.Clients", d.models.Clients != nil},
		{"models.Payments", d.models.Payments != nil},
		{"models.EmailVerification", d.models.EmailVerification != nil},
		{"models.PasswordReset", d.models.PasswordReset != nil},
		{"models.EmailChange", d.models.EmailChange != nil},
		{"models.FailedRefunds", d.models.FailedRefunds != nil},
		{"models.WebhookEvents", d.models.WebhookEvents != nil},
		{"models.SlotLocks", d.models.SlotLocks != nil},
		{"models.Audit", d.models.Audit != nil},
		{"models.Reports", d.models.Reports != nil},
		{"models.Locks", d.models.Locks != nil},
	}

	var missing []string
	for _, s := range stores {
		if !s.present {
			missing = append(missing, s.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("newApplication: missing required store(s): %s", strings.Join(missing, ", "))
	}
	return nil
}

// newApplication assembles an *application from cfg and deps.
//
// Assembly runs in three phases under one rule: phase 1 (above, via
// validateDeps) validates before anything is built. Phase 2 constructs every
// component into a local variable; a dependent takes the local (`paymentsHandler`),
// never a field of app (`app.payments`). Phase 3 is a write-only block that
// publishes those locals into the struct.
//
// That is what turns the wrong-order mistake this constructor exists to
// remove into a compile error: reorder the bookings block above the payments
// block it depends on, and `paymentsHandler` is undefined at that point in
// the file, so `go build` fails. A field of app can be read in the wrong
// order and still compile — a local cannot be referenced before its `:=`.
//
// One exception captures app itself, not one of its fields, and is safe by
// construction: app.background (a method value — only wg and logger, which
// are set on the shell below before anything else runs).
//
// newApplication launches no goroutine, opens no connection and registers no
// process-global. It can be called more than once in the same process.
//
// Splitting it into helpers would either move the ordering guarantee out of
// this function's own compiler-checked scope, or reintroduce the
// grouped-sub-struct blind spot design.md's "Alternatives rejected" section
// already rules out as the primary safeguard. main() carries the same funlen
// exemption for the same reason.
//
//nolint:funlen // flat sequential locals-then-publish wiring, see above.
func newApplication(cfg config.Config, d deps) (*application, error) {
	if err := validateDeps(d); err != nil {
		return nil, err
	}

	// The phase-0 shell. Only fields with no construction-order dependency —
	// raw inputs, not values this function builds — are set here, so that
	// app.background can be taken as a method value below without depending
	// on anything phase 2 constructs.
	app := &application{
		config:   cfg,
		logger:   d.logger,
		db:       d.db,
		rdb:      d.rdb,
		models:   d.models,
		storage:  d.storage,
		shutdown: make(chan struct{}),
	}

	// --- phase 2: construct into locals -------------------------------------

	respond := httpx.NewResponder(d.logger)

	// The embedded OpenAPI document is parsed and schema-validated here, once,
	// rather than per request. A broken document is a deploy-time mistake, not
	// a runtime one, so it fails the boot instead of serving nothing (or
	// garbage) on the first request to reach /api/v1/openapi.json.
	openapiHandler, err := openapi.NewHandler(respond)
	if err != nil {
		return nil, fmt.Errorf("newApplication: %w", err)
	}

	// Request validation against that same document, for the environments
	// where a mismatch should stop in front of the person who can fix it.
	// Production is deliberately excluded: the conformance suite in CI runs
	// the same check at no runtime cost (API-03).
	var specValidator *middleware.SpecValidator
	if cfg.Env != "production" && cfg.OpenAPIValidateRequests {
		specValidator, err = middleware.NewSpecValidator(openapiHandler.Document(), respond, d.logger)
		if err != nil {
			return nil, fmt.Errorf("newApplication: %w", err)
		}
		d.logger.Info("openapi: validating every request against the embedded document", "env", cfg.Env)
	}

	cbStateChange := func(name string, from, to circuitbreaker.State) {
		d.logger.Warn("circuit breaker state change", "service", name, "from", from.String(), "to", to.String())
	}
	mpCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "mercadopago",
		MaxFailures:     5,
		ResetTimeout:    30 * time.Second,
		HalfOpenMaxReqs: 2,
		OnStateChange:   cbStateChange,
	})
	// The bulk OAuth refresh gets its own breaker, and that separation is the
	// point rather than tidiness.
	//
	// cronRefreshMPTokens walks every connected complex on one client. Five
	// venues with a stale or unreadable refresh token are enough to spend
	// mpCB's failure budget — and mpCB gates CreatePreference, GetPayment and
	// RefundPayment, so a sweep over other people's expired credentials would
	// take checkout down for every tenant at once, twelve hours after anybody
	// last touched it. The symptom an operator sees first is checkout 503s with
	// no payment-side cause.
	//
	// Same platform credentials, same provider, different blast radius.
	mpOAuthCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "mercadopago-oauth",
		MaxFailures:     5,
		ResetTimeout:    30 * time.Second,
		HalfOpenMaxReqs: 2,
		OnStateChange:   cbStateChange,
	})
	mailerCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "mailer",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	turnstileCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "turnstile",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	googleCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "googleid",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	// A breaker of its own, matching mpOAuthCB's reasoning above: this one
	// gates a different outbound call (Google's token endpoint rather than
	// its JWKS) with a different failure mode, and mixing the two into one
	// breaker would let a JWKS outage look like a token-endpoint outage or
	// the reverse.
	googleTokenCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "google-oauth-token",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	indexNowCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "indexnow",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})

	blacklist := auth.NewTokenBlacklist(d.rdb, d.logger, cfg.Env)
	events := realtime.NewHub(d.rdb, d.logger, cfg.Env)

	mpBaseURL := mp.WithBaseURL(cfg.MP.APIBaseURL)
	mpClient := mp.NewMPClient(cfg.MP.AccessToken, cfg.MP.WebhookSecret, cfg.MP.AppID, cfg.MP.ClientSecret, mpCB, mpBaseURL)
	mpOAuthClient := mp.NewMPClient(cfg.MP.AccessToken, cfg.MP.WebhookSecret, cfg.MP.AppID, cfg.MP.ClientSecret, mpOAuthCB, mpBaseURL)
	mailerClient := mailer.New(mailer.Config{
		BrevoAPIKey: cfg.Brevo.APIKey,
		Sender:      cfg.Brevo.Sender,
		LogoURL:     cfg.FrontendURL + "/logo.png",
		AppURL:      cfg.FrontendURL,
		PublicURL:   cfg.PublicBaseURL(),
		CB:          mailerCB,
		Logger:      d.logger,
	})
	turnstileClient := turnstile.New(turnstile.Config{
		SecretKey: cfg.Turnstile.SecretKey,
		CB:        turnstileCB,
	})
	googleVerifier := googleid.NewVerifier(googleid.Config{
		ClientID: cfg.Google.OAuthClientID,
		CB:       googleCB,
	})
	googleCodeExchanger := googleid.NewCodeExchanger(googleid.ExchangeConfig{
		ClientID:     cfg.Google.OAuthClientID,
		ClientSecret: cfg.Google.OAuthClientSecret,
		CB:           googleTokenCB,
	})

	// The queue is the jobs table, so it is built from the store rather than
	// from the Redis client. A nil Jobs store is the unit suite, which builds
	// stores.Stores by hand with no database behind it: it gets the recording
	// memoryQueue instead. stores.New always builds a real one, so a
	// deployment cannot reach that branch.
	//
	// The expvar map is created here and injected (CON-07). It used to be a
	// package-level expvar.NewMap inside the queue, which registers into the
	// process's global namespace as an import side effect — so a second queue
	// in one process panicked on the duplicate name, and a test binary that
	// merely imported the package published counters. The name is unchanged:
	// /debug/vars still reads "notifier".
	var pool *jobs.Pool
	var queue notifications.Queue
	var enqueuer *jobs.Enqueuer
	var jobRetention jobRetentionStore
	if d.models.Jobs != nil {
		jobRetention = d.models.Jobs
		metrics := queueMetrics()
		pool = jobs.NewPool(d.models.Jobs, jobs.Config{
			Workers:    4,
			JobTimeout: 10 * time.Second,
			// Every enqueue in this process goes through d.models.Jobs, the
			// pool's own store, and wakes a worker at once. The poll only
			// finds retries coming due and jobs another instance enqueued
			// during a rolling deploy, so it can be slow: at 1s the four
			// idle workers were most of the database's work.
			PollInterval: 15 * time.Second,
			// The payments export gets its own ceiling instead of running
			// under the shared 10s JobTimeout above: it does everything the
			// synchronous route does (see exportBudgetFor) plus an R2
			// upload the synchronous route never has to do. See
			// exportUploadAllowance and reporting.RegisterExportWorker.
			Timeouts: map[string]time.Duration{
				reporting.TaskExportPayments: exportBudgetFor(cfg.HTTP.WriteTimeout) + exportUploadAllowance,
			},
			Metrics: metrics,
			Logger:  d.logger,
			// Notification payloads carry single-use cancel and reset links, so
			// they are emptied once their job is done or dead-lettered. Other
			// queues keep theirs: the payments export reads its payload back.
			ScrubPayload: notifications.ScrubsPayload,
		})
		enqueuer = &jobs.Enqueuer{
			Store:   d.models.Jobs,
			Logger:  d.logger,
			Metrics: metrics,
		}
		queue = taskQueue{pool: pool, enqueuer: enqueuer}
	} else {
		queue = &memoryQueue{}
	}

	auditor := audit.NewRecorder(d.models.Audit, d.logger, app.background)
	auditService := audit.NewService(d.models.Audit, auditor)
	auditTrailHandler := audit.NewHandler(auditService, respond, d.trustedProxies)

	tokens := auth.NewTokenService(auth.TokenServiceConfig{
		JWTSecret:         cfg.JWT.Secret,
		JWTKeyID:          cfg.JWT.KeyID,
		JWTSecretPrevious: cfg.JWT.SecretPrevious,
		JWTKeyIDPrevious:  cfg.JWT.KeyIDPrevious,
		CookieDomain:      cfg.CookieDomain,
		Environment:       cfg.Env,
	})
	// Owner activity feeds the inactive nudge. The tracker writes on the background
	// runner, so an authenticated request never waits on the database for it.
	activity := lifecycle.NewActivityTracker(d.models.Lifecycle, app.background, d.logger)
	mw := middleware.New(middleware.Dependencies{
		Users:     d.models.Users,
		Complexes: d.models.Complexes,
		Tokens:    tokens,
		Blacklist: blacklist,
		Redis:     d.rdb,
		Respond:   respond,
		Logger:    d.logger,
		Shutdown:  app.shutdown,
		Activity:  activity,
	}, middleware.Config{
		TrustedProxies:   d.trustedProxies,
		RateLimitEnabled: cfg.Limiter.Enabled,
		RateLimitRPS:     cfg.Limiter.RPS,
		RateLimitBurst:   cfg.Limiter.Burst,

		RateLimitUserRPS:   cfg.Limiter.UserRPS,
		RateLimitUserBurst: cfg.Limiter.UserBurst,
		RequestLogSample:   cfg.RequestLogSample,
		Env:                cfg.Env,
	})
	cache := userCache{mw: mw}

	placesHandler := places.NewHandler(places.Config{APIKey: cfg.Google.PlacesAPIKey}, respond)

	// The booking domain's cross-domain entry point, built over the booking
	// store alone and therefore available here, before any domain service
	// exists. Every domain that reads bookings — clients, complexes, courts,
	// auth, reporting, payments — takes this instead of d.models.Bookings, so
	// no domain outside internal/bookings holds a booking store. The booking
	// service still has to be built last, because it depends on those domains;
	// it embeds this same facade (see bookings.Dependencies.Facade below).
	bookingsFacade := bookings.NewFacade(d.models.Bookings)

	clientsService := clients.NewService(d.models.Clients, bookingsFacade)
	clientsHandler := clients.NewHandler(clientsService, respond)
	// The stream re-authorizes through the same chain that admitted it: see
	// streamAuthorizer. Its cadence and lifetime are the package's defaults.
	realtimeHandler := realtime.NewHandler(events, streamAuthorizer{mw: mw, tokens: tokens}, respond, d.logger,
		app.shutdown, realtime.Config{})
	leadsHandler := leads.NewHandler(respond, leads.Config{
		WebhookURL: cfg.Leads.AbandonedWebhookURL,
		Token:      cfg.Leads.AbandonedWebhookToken,
	}, d.models.Leads)
	var queues health.QueueReporter
	if d.db != nil {
		queues = queueProbe{pool: d.db}
	}
	database, dbCache := healthProbes(d.db, d.rdb)
	healthHandler := health.NewHandler(health.Dependencies{
		Database: database,
		Cache:    dbCache,
		// Without these the check is blind to the payment stack: with
		// MercadoPago down, no client on any tenant can pay and the endpoint
		// still answered "available".
		Breakers: []health.Breaker{
			breakerProbe{cb: mpCB, blocksRevenue: true},
			breakerProbe{cb: mailerCB},
		},
		Respond: respond,
	}, health.Config{Version: version})

	// Domain services hold the rules; their handlers only decode, validate and
	// map errors. A service is passed wherever another domain reads this one,
	// so the entry point into a domain is its service rather than its store —
	// which is what lets a rule added later (authorization, caching) land in
	// one place.
	//
	// The order below follows the dependency edges, and the locals-then-publish
	// rule above makes a wrong order a compile error rather than a runtime
	// surprise. Two domains read each other, so the edges cannot all be
	// construction arguments:
	//
	//   - courts and complexes: complexes is built with no court port, courts
	//     takes the complexes service, and SetCourts closes the loop below —
	//     once, here, before the router exists.
	//   - bookings and payments: bookings takes the payments service, and
	//     payments takes bookingsFacade. The booking service cannot exist yet
	//     — it takes payments — so the facade is what stands in for it.
	//
	// Everything upstream of bookings (clients, complexes, courts, auth,
	// reporting) reads bookings through bookingsFacade for the same reason:
	// the booking service is built last, because it depends on all of them.
	//
	// IndexNow tells search engines about a complex's public pages. Its jobs go
	// through the same durable queue as the notifications, and it does nothing
	// outside production (see indexnow.Enabled). Without a durable queue the
	// interface stays nil, which is the disabled case; a typed nil would not be.
	var indexNowQueue indexnow.Queue
	if enqueuer != nil {
		indexNowQueue = enqueuer
	}
	indexNow := indexnow.NewService(cfg.Env, cfg.PublicBaseURL(), indexNowQueue,
		indexnow.NewClient(cfg.PublicBaseURL(), indexNowCB), d.logger)
	queue.RegisterHandler(indexnow.TaskSubmit, indexNow.Submit)

	// Vibe's own marketing posts. The content sync authenticates with GitHub's
	// OIDC token. The publisher publishes due posts and reports each one that
	// finishes. With no token the publisher stays off, and the connection
	// check still reports that.
	socialStore := socialstore.NewPosts(data.NewDB(d.db))
	socialCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "meta_social",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	socialMeta := socialmeta.New(socialmeta.Config{
		Token:  cfg.Social.AccessToken,
		PageID: cfg.Social.PageID,
		CB:     socialCB,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
	})
	socialVerifier := social.NewVerifier(social.VerifierConfig{
		Issuer:     social.GitHubIssuer,
		Audience:   social.SyncAudience,
		Repository: cfg.Social.SyncRepository,
		Ref:        social.SyncRef,
		JWKSURL:    social.GitHubJWKSURL,
	})
	socialHandler := social.NewHandler(socialVerifier, socialStore, d.socialMedia, respond, d.logger)

	// Threads is a second network for the same posts. It stays off until its app
	// ID and secret are set, and the owner connects the account once from the
	// browser. Its token is sealed with the credential keyring.
	apiBase := strings.TrimSuffix(cfg.Social.APIBaseURL, "/")
	threadsRedirectURI := apiBase + "/api/v1/social/threads/callback"
	threadsConnectURL := apiBase + "/api/v1/social/threads/connect"
	threadsConfigured := cfg.Social.ThreadsAppID != "" && cfg.Social.ThreadsAppSecret != ""
	socialThreadsStore := socialstore.NewThreads(data.NewDB(d.db), d.keys)
	threadsCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "meta_threads",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	socialThreadsClient := socialthreads.New(socialthreads.Config{
		AppID:       cfg.Social.ThreadsAppID,
		AppSecret:   cfg.Social.ThreadsAppSecret,
		RedirectURI: threadsRedirectURI,
		CB:          threadsCB,
		HTTP:        &http.Client{Timeout: 30 * time.Second},
	}, socialThreadsStore)
	socialAuth := social.NewThreadsAuth(socialThreadsClient, socialThreadsStore, social.ThreadsAuthConfig{
		Configured:  threadsConfigured,
		Secure:      cfg.Env != "development",
		FrontendURL: cfg.FrontendURL,
	}, respond, d.logger)
	socialThreadsMaintenance := social.NewThreadsMaintenance(socialThreadsStore, socialThreadsClient, queue, social.ThreadsMaintenanceConfig{
		To:         cfg.Social.ReportEmail,
		ConnectURL: threadsConnectURL,
	}, d.logger)
	socialThreadsDeauth := social.NewThreadsDeauth(socialThreadsStore, queue, social.ThreadsDeauthConfig{
		Configured: threadsConfigured,
		AppSecret:  cfg.Social.ThreadsAppSecret,
		To:         cfg.Social.ReportEmail,
		StatusURL:  "https://vibe.com.ar/privacidad",
	}, respond, d.logger)
	socialThreadsDigest := social.NewThreadsDigest(socialThreadsStore, socialThreadsClient, queue, social.ThreadsDigestConfig{
		To:       cfg.Social.ReportEmail,
		Keywords: cfg.Social.ThreadsKeywords,
	}, d.logger)
	socialPublisher := social.NewPublisher(social.PublisherConfig{
		Enabled:    cfg.Social.AccessToken != "" || threadsConfigured,
		Secret:     cfg.Social.AccessToken,
		Batch:      10,
		Lease:      15 * time.Minute,
		Backoff:    []time.Duration{5 * time.Minute, 15 * time.Minute, time.Hour},
		DeferDelay: 5 * time.Minute,
	}, socialPlatform{meta: socialMeta, threads: socialThreadsClient}, socialStore, social.NewQueueReporter(queue, cfg.Social.ReportEmail), d.logger)
	queue.RegisterHandler(social.TaskReport, social.DeliverReport(mailerClient))
	queue.RegisterHandler(social.TaskConnection, social.DeliverReport(mailerClient))
	queue.RegisterHandler(social.TaskThreadsReconnect, social.DeliverReport(mailerClient))

	// The connection check runs once at boot. Its email is deduplicated by a
	// digest of the token and the result, so the same token in the same state
	// is reported once.
	if cfg.Social.AccessToken != "" {
		app.background(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			// The probe image is uploaded first, so Meta can fetch it. Without R2
			// there is no public URL, and the email says the probe did not run.
			probeURL := ""
			if d.socialMedia != nil {
				u, err := social.EnsureProbeImage(ctx, d.socialMedia)
				if err != nil {
					d.logger.Warn("social: 3:4 probe image not uploaded", "error", err)
				}
				probeURL = u
			}
			social.NewConnector(socialMeta, queue, cfg.Social.ReportEmail, cfg.Social.AccessToken, d.logger).
				WithChecks(
					socialmeta.NewAspectProbe(socialMeta, probeURL, d.logger),
					social.NewThreadsCheck(socialThreadsStore, threadsConfigured, threadsConnectURL),
					social.NewThreadsSearchCheck(socialThreadsStore, socialThreadsClient, cfg.Social.ThreadsKeywords),
				).
				Run(ctx)
		})
	}

	// Built before the services and handlers that capture it: complexes,
	// auth, payments and bookings all take notify, and none of them can
	// compile before this line runs.
	notify := notifications.NewService(queue, mailerClient, d.models.Users, d.models.Bookings, d.logger)

	complexesConfig := complexes.Config{
		FrontendURL:    cfg.FrontendURL,
		TrustedProxies: d.trustedProxies,
		MPAppID:        cfg.MP.AppID,
	}
	// complexesService is built before courtsService because the court domain
	// reads venues and their opening hours through it, and with no court port
	// at all: the reverse edge — the public venue page reading that venue's
	// courts — is closed by SetCourts a few lines below, which is the only way
	// two mutually reading services can both end up holding the other.
	complexesService := complexes.NewService(complexes.Dependencies{
		Store:    d.models.Complexes,
		Courts:   nil,
		Bookings: bookingsFacade,
		Payments: mpClient,
		// The OAuth attempt is registered on whichever instance the owner's
		// browser reached and spent on whichever one the callback reaches,
		// often from another browser — so it lives in Redis, like the Google
		// sign-in state (auth.GoogleCodes).
		Attempts: complexes.NewMPOAuthAttempts(d.rdb, cfg.Env),
		OAuth:    mpOAuthClient,
		Locks:    d.models.Locks,
		Storage:  d.storage,
		Audit:    auditor,
		Logger:   d.logger,
		Run:      app.background,
		Pages:    indexNow,
		// The owner hears when MercadoPago is connected, disconnected, or
		// stops renewing; the store remembers each refusal they were told of.
		Notify:         notify,
		RefreshNotices: d.models.Complexes,
	}, complexesConfig)
	complexesHandler := complexes.NewHandler(complexesService, respond, complexesConfig)

	// A complex's own Instagram account (Business Login for Instagram), so Vibe
	// can publish stories for it. Off unless INSTAGRAM_CONNECT_ENABLED is true
	// and the app id and secret are set. The redirect URI is on the same API
	// origin as Threads' and is registered with Meta.
	instagramCB := circuitbreaker.New(circuitbreaker.Config{
		Name:            "meta_instagram",
		MaxFailures:     3,
		ResetTimeout:    60 * time.Second,
		HalfOpenMaxReqs: 1,
		OnStateChange:   cbStateChange,
	})
	instagramClient := instagram.New(instagram.Config{
		AppID:       cfg.Instagram.AppID,
		AppSecret:   cfg.Instagram.AppSecret,
		RedirectURI: apiBase + complexes.InstagramCallbackPath,
		CB:          instagramCB,
		HTTP:        &http.Client{Timeout: instagram.DefaultTimeout},
	})
	instagramConnect := complexes.NewInstagram(complexes.InstagramDeps{
		API:     instagramClient,
		Store:   d.models.Instagram,
		Stories: d.models.InstagramStories,
		// Registered by the owner's request on one instance, spent by Meta's
		// redirect on whichever instance it reaches: Redis, like MercadoPago's.
		Attempts: complexes.NewInstagramOAuthAttempts(d.rdb, cfg.Env),
		Audit:    auditor,
		Respond:  respond,
		Logger:   d.logger,
		// The owner hears when the connection needs reconnecting.
		Notify:  notify,
		Notices: d.models.Complexes,
	}, complexes.InstagramConfig{
		Available:      cfg.Instagram.Available(),
		AllowedEmails:  cfg.Instagram.AllowedEmails,
		Secure:         cfg.Env != "development",
		FrontendURL:    cfg.FrontendURL,
		TrustedProxies: d.trustedProxies,
	})
	// The Instagram app has its own secret, so its callbacks are not Threads'.
	instagramDeauth := complexes.NewInstagramDeauth(d.models.Instagram, auditor, complexes.InstagramDeauthConfig{
		AppSecret:      cfg.Instagram.AppSecret,
		StatusURL:      "https://vibe.com.ar/privacidad",
		TrustedProxies: d.trustedProxies,
	}, respond, d.logger)
	// The stories Vibe publishes on a connected account: the daily story of
	// free hours and a story per freed slot. Queued by the booking service and
	// the cron job, published by the cron job; the images come from the
	// landing's /historias route.
	instagramStories := complexes.NewInstagramStories(complexes.InstagramStoriesDeps{
		API:    instagramClient,
		Store:  d.models.InstagramStories,
		Logger: d.logger,
		Notify: notify,
		Owners: d.models.Complexes,
	}, complexes.InstagramStoriesConfig{
		Available:   cfg.Instagram.Available(),
		PublicURL:   cfg.PublicBaseURL(),
		CallTimeout: instagram.DefaultTimeout,
	})

	courtsService := courts.NewService(d.models.Courts, bookingsFacade, complexesService, auditor, indexNow, courts.WithRealtime(events))
	courtsHandler := courts.NewHandler(courtsService, respond, d.trustedProxies)

	// cashbox reads booking payments through d.models.Reports (the same
	// aggregate store the monthly report uses), not through payments or
	// bookings directly: reportstore.Store.PaymentSummaryByMethodWindow is
	// what already owns "what counts as collected money", and cashbox's cash
	// reconciliation must never disagree with the monthly report about that.
	cashboxService := cashbox.NewService(d.models.Cashbox, d.models.Reports, auditor)
	cashboxHandler := cashbox.NewHandler(cashboxService, respond, d.trustedProxies)

	// products' own Restock writes directly to cash_movements (the shared
	// generated *db.Queries, not a call into cashbox's service or store) so
	// that the restock and its cash expense commit in one transaction — see
	// internal/products/store.Store.Restock's own comment for why that
	// crosses domain tables without crossing Go package boundaries.
	productsService := products.NewService(d.models.Products, auditor)
	productsHandler := products.NewHandler(productsService, respond, d.trustedProxies)

	// sales writes directly to cash_movements and stock_movements (the
	// shared generated queries, not a call into cashbox's or products' own
	// service or store) so that a sale and its income and stock movements
	// commit in one transaction — see internal/sales/store.Store.Create's
	// own comment, the same reasoning products' own Restock gives.
	salesService := sales.NewService(d.models.Sales, auditor).WithBookingPublisher(events)
	salesHandler := sales.NewHandler(salesService, respond, d.trustedProxies)

	// The one edge that cannot be a constructor argument, closed the moment the
	// other side exists: before any handler is built, before the router is
	// built, and therefore before a request can reach the public venue page
	// that reads it. complexes.Service.publicCourts panics on a nil port rather
	// than answering a venue page with no courts on it, so moving this line
	// below the router fails loudly instead of shipping an empty list.
	complexesService.SetCourts(courtsService)

	// The waitlist is handed to the bookings service below, so it is built here.
	waitlistService := waitlist.NewService(d.models.Waitlist, d.models.Complexes, notify, cfg.PublicBaseURL(), d.logger)
	waitlistHandler := waitlist.NewHandler(waitlistService, respond)
	// The place waitlist asks the courts grid whether a waited-for slot is on
	// sale again, so a notice never names a slot the booking path would refuse.
	placeWaitlistService := waitlist.NewPlaceService(d.models.PlaceWaitlist, d.models.Complexes, courtsService,
		notify, cfg.PublicBaseURL(), d.logger)

	authConfig := auth.Config{
		JWTSecret:         cfg.JWT.Secret,
		JWTKeyID:          cfg.JWT.KeyID,
		JWTSecretPrevious: cfg.JWT.SecretPrevious,
		JWTKeyIDPrevious:  cfg.JWT.KeyIDPrevious,
		CookieDomain:      cfg.CookieDomain,
		Environment:       cfg.Env,
		FrontendURL:       cfg.FrontendURL,
		OAuthClientID:     cfg.Google.OAuthClientID,
		TrustedProxies:    d.trustedProxies,
		PasswordHashCost:  cfg.PasswordHashCost,
	}

	authService := auth.NewService(auth.Dependencies{
		Users:         d.models.Users,
		Tokens:        d.models.Tokens,
		Verifications: d.models.EmailVerification,
		Resets:        d.models.PasswordReset,
		EmailChanges:  d.models.EmailChange,
		Complexes:     complexesService,
		Bookings:      bookingsFacade,
		Blacklist:     blacklist,
		Notify:        notify,
		Cache:         cache,
		Audit:         auditor,
		Turnstile:     turnstileClient,
		Google:        googleVerifier,
		Identities:    d.models.UserIdentities,
		// The OIDC flow's state is minted on whichever instance /start
		// reached and consumed on whichever one /finish reaches, so it has to
		// live in Redis and not in a process — see auth.GoogleCodes.
		GoogleCodes: auth.NewGoogleCodes(d.rdb, cfg.Env),
		// The OIDC authorization-code flow's token exchange, alongside the
		// GIS ID-token verifier above — see GoogleFinish.
		CodeExchanger: googleCodeExchanger,
		Respond:       respond,
		Logger:        d.logger,
	}, authConfig)
	authHandler := auth.NewHandler(authService, respond, d.logger, authConfig)

	// The owner lifecycle emails. The signer keys off the JWT secret, so the opt-out
	// links need no configuration of their own; the nudger reads the same stores the
	// cron sweep does, and sends through the same notifier as everything else.
	lifecycleSigner := lifecycle.NewSigner(cfg.JWT.Secret, cfg.JWT.SecretPrevious)
	unsubscribeHandler := lifecycle.NewUnsubscribeHandler(respond, lifecycleSigner, d.models.Lifecycle)
	lifecycleNudger := lifecycle.NewNudger(d.models.Lifecycle, d.models.Lifecycle, notify, authService,
		lifecycleSigner, lifecycle.NudgeConfig{
			FrontendURL:   cfg.FrontendURL,
			PublicBaseURL: cfg.PublicBaseURL(),
			BackendURL:    cfg.BackendURL,
		}, d.logger)
	// The Monday summary reads its free hours from the storefront's own
	// availability grid, so it can never offer an hour a visitor could not book.
	weeklySummarizer := lifecycle.NewWeeklySummarizer(d.models.Lifecycle, lifecycle.CourtsFreeSlots{Grid: courtsService},
		notify, lifecycleSigner, lifecycle.NudgeConfig{
			FrontendURL:   cfg.FrontendURL,
			PublicBaseURL: cfg.PublicBaseURL(),
			BackendURL:    cfg.BackendURL,
		}, nil, d.logger)

	// The one-off benefits email (2026-10). It schedules each owner's email on the
	// durable queue, so it exists only when there is one, and the cron sends nothing
	// outside production. Remove with the campaign.
	var campaignBenefits *campaign.Campaign
	if enqueuer != nil && d.models.Campaign != nil {
		campaignBenefits = campaign.New(d.models.Campaign, enqueuer, lifecycleSigner, campaign.Config{
			Env:           cfg.Env,
			FrontendURL:   cfg.FrontendURL,
			PublicBaseURL: cfg.PublicBaseURL(),
			BackendURL:    cfg.BackendURL,
		}, d.logger)
	}

	// The export dependencies are assigned only when they exist, because a
	// typed nil in an interface is not a nil interface: handing over a nil
	// *jobs.Store would make ExportsConfigured say yes and the first call
	// panic. A deployment with no jobs table, and the unit suite, leave both
	// nil and the export endpoints answer 501.
	var exportDeps reporting.ExportDeps
	if d.models.Jobs != nil {
		exportDeps.Store = d.models.Jobs
	}
	if d.privateStorage != nil {
		exportDeps.Storage = d.privateStorage
	}

	reportingService := reporting.NewService(bookingsFacade, clientsService, courtsService,
		complexesService, d.models.Reports, exportDeps, exportBudgetFor(cfg.HTTP.WriteTimeout))
	reportingHandler := reporting.NewHandler(reportingService, respond)

	// Registered here rather than beside notify.RegisterWorkers() in main.go
	// because the export worker needs the reporting service, which is a local
	// of this constructor and is not published on the application. Both
	// registrations still happen before main starts the pool, which is the
	// only ordering that matters: a claimed job whose type has no handler is
	// released rather than run.
	reportingService.RegisterExportWorker(queue)

	// Public pages (complex and city hub) and public booking links are built on
	// the public site origin. Until PUBLIC_URL is set they stay on FRONTEND_URL.
	publicsiteService := publicsite.NewService(complexesService, cfg.PublicBaseURL())
	publicsiteHandler := publicsite.NewHandler(publicsiteService, respond)

	paymentsService := payments.NewService(payments.Dependencies{
		Payments:  d.models.Payments,
		Clients:   clientsService,
		Complexes: complexesService,
		Courts:    courtsService,
		// Bookings and RefundIntents both take the facade: the booking service
		// takes this one (AutoRefundIfPaid), so it cannot exist yet. See the
		// note on the two mutually reading domains above.
		Bookings:      bookingsFacade,
		FailedRefunds: d.models.FailedRefunds,
		WebhookEvents: d.models.WebhookEvents,
		// The same facade satisfies payments.RefundIntentStore, whose three
		// methods it carries for the reconciliation sweep — no second entry
		// point into the booking domain.
		RefundIntents: bookingsFacade,
		// d.models.BookingLinkTokens is typed stores.BookingLinkTokenStore, which
		// already structurally satisfies payments.LinkMinter's one method — no
		// new store instance is constructed.
		LinkTokens: d.models.BookingLinkTokens,
		Locks:      d.models.Locks,
		Provider:   mpClient,
		Notify:     notify,
		Waitlist:   waitlistService,
		Realtime:   events,
		Audit:      auditor,
		Logger:     d.logger,
		Run:        app.background,
		// Open-play event sign-ups are paid and refunded through this same
		// service: the ledger is the same store, the registrations are the events
		// store, and the notices go out through the same notifier.
		RegistrationLedger: d.models.Payments,
		Registrations:      d.models.Events,
		RegistrationNotify: notify,
	}, payments.Config{
		PublicURL:               cfg.PublicBaseURL(),
		CancellationGracePeriod: cfg.Booking.GracePeriod,
		LinkTokenBuffer:         cfg.Booking.LinkTokenBuffer,
	})
	// The webhook handler verifies MercadoPago's signature itself, so it takes
	// the provider alongside the service: the signature is computed over the
	// request, which never reaches the service.
	paymentsHandler := payments.NewHandler(paymentsService, mpClient, respond, d.logger)

	// bookings.Dependencies.Refunds takes paymentsService, the local above —
	// not app.payments. Move this block above paymentsService's and
	// `undefined: paymentsService` fails the build, before any test runs.
	bookingsService := bookings.NewService(bookings.Dependencies{
		// The same facade every other domain took above, so the cross-domain
		// reads have one implementation whoever the caller is.
		Facade:    bookingsFacade,
		Store:     d.models.Bookings,
		Series:    d.models.BookingSeries,
		Clients:   clientsService,
		Complexes: complexesService,
		Courts:    courtsService,
		Payments:  paymentsService,
		Locks:     d.models.SlotLocks,
		Checkout:  mpClient,
		Refunds:   paymentsService,
		// d.models.BookingLinkTokens is typed stores.BookingLinkTokenStore, which
		// already structurally satisfies both bookings.LinkResolver's one
		// method and bookings.LinkTokenStore's two — no new store instance is
		// constructed for either.
		LinkResolver: d.models.BookingLinkTokens,
		LinkTokens:   d.models.BookingLinkTokens,
		Notify:       notify,
		Realtime:     events,
		Audit:        auditor,
		Logger:       d.logger,
		Run:          app.background,
		Waitlist:     waitlistService,
		FreedSlots:   instagramStories,
		// A retried or released checkout found approved at MercadoPago is
		// processed as its webhook would have been.
		Reconciler: paymentsService,
	}, bookings.Config{
		PublicURL:       cfg.PublicBaseURL(),
		BackendURL:      cfg.BackendURL,
		Environment:     cfg.Env,
		GracePeriod:     cfg.Booking.GracePeriod,
		PaymentExpiry:   cfg.Booking.PaymentExpiry,
		SlotLockTTL:     cfg.Booking.SlotLockTTL,
		LinkTokenBuffer: cfg.Booking.LinkTokenBuffer,
		// The same switch as the request limiter: off only on the E2E stack.
		UncappedHoldsPerIP: !cfg.Limiter.Enabled,
	})
	// Disconnecting MercadoPago releases the venue's unpaid storefront bookings
	// first, and that lives in the bookings domain, built only here — after the
	// complexes service. Closed the same way as SetCourts, before any request.
	complexesService.SetHoldReleaser(bookingsService)
	// The release sweep records the bookings it expires and asks MercadoPago
	// about them once more later (bookings.Service.SetHoldExpiries).
	bookingsService.SetHoldExpiries(d.models.Bookings)
	// The Turnstile client is passed to the handler, not the service: the check
	// is computed over the request, which never reaches the service. It only
	// gates POST /book when the operator set TURNSTILE_BOOKING_ENFORCE and the
	// client is enabled.
	bookingsHandler := bookings.NewHandler(bookingsService, turnstileClient, cfg.Turnstile.BookingEnforce,
		respond, d.logger, d.trustedProxies)

	// The open-play and tournament sign-ups take a spot like a booking hold does,
	// so they ask the same Turnstile rule (TURNSTILE_BOOKING_ENFORCE).
	signUpGate := turnstile.NewGate(turnstileClient, cfg.Turnstile.BookingEnforce, respond, d.logger, d.trustedProxies)

	// Open-play events ("canchas abiertas"): published by the owner, signed up for
	// and paid by people one by one. The money side is the payments service
	// above; `events` in this function is the realtime hub, hence the alias.
	openPlayService := openplay.NewService(openplay.Dependencies{
		Store:     d.models.Events,
		Complexes: complexesService,
		Courts:    courtsService,
		Clients:   clientsService,
		Payments:  paymentsService,
		Checkout:  mpClient,
		// The hold sweep asks MercadoPago before it tells a person their spot
		// expired, and hands an approved payment no webhook delivered to the
		// payments service, which processes it as the webhook would have.
		Reconciler: paymentsService,
		Notify:     notify,
		Realtime:   events,
		Audit:      auditor,
		Logger:     d.logger,
	}, openplay.Config{
		PublicURL:     cfg.PublicBaseURL(),
		BackendURL:    cfg.BackendURL,
		GracePeriod:   cfg.Booking.GracePeriod,
		PaymentExpiry: cfg.Booking.PaymentExpiry,
		MaxHoldsPerIP: maxEventHoldsPerIP,
		RefundGrace:   eventRefundGrace,
	})
	openPlayHandler := openplay.NewHandler(openPlayService, respond, d.trustedProxies, signUpGate)

	// Tournaments: built on the events service above (a category's sign-up is an
	// event registration, money included), which asks the tournaments service back
	// for a pair's withdrawal rules once the draw exists.
	tournamentsService := tournaments.NewService(tournaments.Dependencies{
		Store:    d.models.Tournaments,
		Events:   openPlayService,
		Courts:   courtsService,
		Realtime: events,
		Audit:    auditor,
		Logger:   d.logger,
		// The players hear of the draw and of their own matches.
		Complexes: complexesService,
		Notify:    notify,
		PublicURL: cfg.PublicBaseURL(),
	})
	openPlayService.SetTournaments(tournamentsService)
	tournamentsHandler := tournaments.NewHandler(tournamentsService, respond, d.trustedProxies, signUpGate)
	// Joining the place waitlist asks the same bot check as the sign-ups it
	// stands in for while a place is full.
	placeWaitlistHandler := waitlist.NewPlaceHandler(placeWaitlistService, respond, signUpGate)

	// The locker is wrapped so a run that never happened still leaves a line:
	// the scheduler calls a job only when it took the lock, so on a
	// multi-instance deployment the instances that skipped were silent.
	sched := scheduler.New(observedLocker{inner: d.models.Locks, logger: d.logger}, d.logger, app.background)

	// --- phase 3: publish (write-only) --------------------------------------

	app.respond = respond
	app.auditor = auditor
	app.auditTrail = auditTrailHandler
	app.places = placesHandler
	app.clients = clientsHandler
	app.realtime = realtimeHandler
	app.publicsite = publicsiteHandler
	app.leads = leadsHandler
	app.emailUnsubscribe = unsubscribeHandler
	app.lifecycleNudger = lifecycleNudger
	app.weeklySummarizer = weeklySummarizer
	app.campaignBenefits = campaignBenefits
	app.reporting = reportingHandler
	app.queues = queues
	app.health = healthHandler
	app.openapi = openapiHandler
	app.specValidator = specValidator
	app.courts = courtsHandler
	app.waitlist = waitlistHandler
	app.waitlistService = waitlistService
	app.placeWaitlist = placeWaitlistHandler
	app.placeWaitlistService = placeWaitlistService
	app.cashbox = cashboxHandler
	app.products = productsHandler
	app.sales = salesHandler
	app.tokens = tokens
	app.middleware = mw
	app.notify = notify
	app.auth = authHandler
	app.payments = paymentsHandler
	app.paymentsService = paymentsService
	app.bookings = bookingsHandler
	app.bookingsService = bookingsService
	app.openPlay = openPlayHandler
	app.openPlayService = openPlayService
	app.tournamentsService = tournamentsService
	app.tournaments = tournamentsHandler
	app.complexes = complexesHandler
	app.complexesService = complexesService
	app.instagram = instagramConnect
	app.instagramDeauth = instagramDeauth
	app.instagramStories = instagramStories
	app.scheduler = sched
	app.mp = mpClient
	app.mpOAuth = mpOAuthClient
	app.mailer = mailerClient
	app.jobs = pool
	app.jobRetention = jobRetention
	app.queue = queue
	app.social = socialHandler
	app.socialThreads = socialAuth
	app.socialThreadsMaintenance = socialThreadsMaintenance
	app.socialThreadsDeauth = socialThreadsDeauth
	app.socialThreadsDigest = socialThreadsDigest
	app.socialPublisher = socialPublisher
	app.blacklist = blacklist
	app.events = events

	return app, nil
}
