package sentryx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

// recorder is a sentry.Transport that keeps every event. A custom transport
// makes the client send synchronously, so a test reads the events right after
// the call that produced them returns.
type recorder struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (r *recorder) Flush(time.Duration) bool              { return true }
func (r *recorder) FlushWithContext(context.Context) bool { return true }
func (r *recorder) Configure(sentry.ClientOptions)        {}
func (r *recorder) Close()                                {}
func (r *recorder) SendEvent(e *sentry.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *recorder) sent() []*sentry.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events)
}

// bindGlobal binds a recording client to the process hub, which is what every
// request hub is cloned from, and restores the previous client afterwards.
// Tests that use it do not run in parallel.
func bindGlobal(t *testing.T) *recorder {
	t.Helper()
	tr := &recorder{}
	client, err := sentry.NewClient(sentry.ClientOptions{Transport: tr})
	if err != nil {
		t.Fatalf("sentry.NewClient() = %v", err)
	}
	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })
	return tr
}

func newLogger(hub *sentry.Hub) (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(sentryx.NewHandler(slog.NewJSONHandler(&buf, nil), hub)), &buf
}

func scopedRequest(t *testing.T, target string) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	return sentryx.WithRequestScope(r, "req-123")
}

// Every error line has to reach Sentry: before the bridge, about three hundred
// logger.Error calls (exhausted cron retries, failed settlements) were visible
// only to whoever happened to be reading the log.
func TestAnErrorRecordBecomesOneErrorEventGroupedByItsMessage(t *testing.T) {
	tr := bindGlobal(t)
	logger, buf := newLogger(sentry.CurrentHub())

	clock := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(sentryx.SetNowForTest(func() time.Time { return clock }))

	logger.With("service", "vibe-api").Error("cron: job exhausted its retries",
		"job", "release_expired", "booking_id", "b-1", "error", errors.New("db down"))
	clock = clock.Add(10 * time.Minute) // past the throttle window
	logger.Error("cron: job exhausted its retries", "job", "release_expired", "booking_id", "b-2")

	events := tr.sent()
	if len(events) != 2 {
		t.Fatalf("events = %d, want one per error record", len(events))
	}
	first := events[0]
	if first.Level != sentry.LevelError {
		t.Errorf("level = %q, want error", first.Level)
	}
	if first.Message != "cron: job exhausted its retries" {
		t.Errorf("message = %q, want the constant log message", first.Message)
	}
	if !slices.Equal(first.Fingerprint, events[1].Fingerprint) || len(first.Fingerprint) == 0 {
		t.Errorf("fingerprints %v and %v must be equal: two bookings are one kind of failure",
			first.Fingerprint, events[1].Fingerprint)
	}
	for key, want := range map[string]string{"booking_id": "b-1", "error": "db down", "service": "vibe-api", "job": "release_expired"} {
		if got := first.Contexts["log"][key]; got != want {
			t.Errorf("extra %s = %v, want %q", key, got, want)
		}
	}
	if got := first.Tags["booking_id"]; got != "b-1" {
		t.Errorf("tag booking_id = %q, want it searchable", got)
	}
	if !strings.Contains(buf.String(), "cron: job exhausted its retries") {
		t.Error("the record must still be written to the inner handler")
	}
}

func TestRecordsBelowErrorAreNotSent(t *testing.T) {
	tr := bindGlobal(t)
	logger, buf := newLogger(sentry.CurrentHub())

	logger.Warn("a warning")
	logger.Info("an info line")

	if n := len(tr.sent()); n != 0 {
		t.Fatalf("events = %d, want none below error", n)
	}
	if !strings.Contains(buf.String(), "a warning") {
		t.Error("lower records must still be logged")
	}
}

func TestGroupedAttributesAreFlattenedIntoTheLogContext(t *testing.T) {
	tr := bindGlobal(t)
	logger, _ := newLogger(sentry.CurrentHub())

	logger.WithGroup("job").Error("jobs: failed", "type", "email", slog.Group("payload", "kind", "receipt"))

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if got := events[0].Contexts["log"]["job.type"]; got != "email" {
		t.Errorf("extra job.type = %v, want email", got)
	}
	if got := events[0].Contexts["log"]["job.payload.kind"]; got != "receipt" {
		t.Errorf("extra job.payload.kind = %v, want receipt", got)
	}
}

// A line logged with a request's context belongs to that request: it carries
// the request id the client was handed, so the ticket can be matched.
func TestAnErrorLoggedWithARequestContextCarriesTheRequest(t *testing.T) {
	tr := bindGlobal(t)
	logger, _ := newLogger(sentry.CurrentHub())
	r := scopedRequest(t, "/api/v1/bookings?ref=secret")

	logger.ErrorContext(r.Context(), "bookings: write failed")

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	ev := events[0]
	if ev.Tags["request_id"] != "req-123" {
		t.Errorf("tag request_id = %q, want the request's id", ev.Tags["request_id"])
	}
	if ev.Request == nil || ev.Request.Method != http.MethodGet {
		t.Fatalf("request = %+v, want the request attached", ev.Request)
	}
	if strings.Contains(ev.Request.QueryString, "secret") || strings.Contains(ev.Request.URL, "secret") {
		t.Errorf("query values must never leave: url %q query %q", ev.Request.URL, ev.Request.QueryString)
	}
	if !strings.Contains(ev.Request.QueryString, "ref") {
		t.Errorf("query keys are kept for debugging; got %q", ev.Request.QueryString)
	}
}

// The request scope is a clone. Tagging the process hub would stamp one
// request's id onto whatever any other goroutine reports next.
func TestTheRequestScopeDoesNotLeakOntoTheProcessHub(t *testing.T) {
	tr := bindGlobal(t)
	_ = scopedRequest(t, "/x")

	sentry.CaptureMessage("unrelated")

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if _, tagged := events[0].Tags["request_id"]; tagged {
		t.Error("the process hub must not carry a request's id")
	}
	if events[0].Request != nil {
		t.Error("the process hub must not carry a request")
	}
}

func TestARequestErrorIsCapturedOnceWithItsRequest(t *testing.T) {
	tr := bindGlobal(t)
	r := scopedRequest(t, "/api/v1/courts")

	sentryx.CaptureRequestError(r.Context(), errors.New("store: connection refused"))
	sentryx.CaptureRequestError(r.Context(), errors.New("a second report of the same 500"))

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want one event per failed request", len(events))
	}
	ev := events[0]
	if len(ev.Exception) == 0 || ev.Exception[len(ev.Exception)-1].Value != "store: connection refused" {
		t.Fatalf("exception = %+v, want the error", ev.Exception)
	}
	if ev.Exception[len(ev.Exception)-1].Stacktrace == nil {
		t.Error("a captured error must carry a stack")
	}
	if ev.Level != sentry.LevelError {
		t.Errorf("level = %q, want error", ev.Level)
	}
	if ev.Tags["request_id"] != "req-123" || ev.Request == nil {
		t.Errorf("tags %v request %v: want the request context", ev.Tags, ev.Request)
	}
}

// One failure, one event: a handler that already logged (or alerted) the
// failure with the request's context must not get a second event from the
// generic 500 that follows it.
func TestARequestThatAlreadyReportedItsFailureDoesNotCaptureTheGeneric500(t *testing.T) {
	tr := bindGlobal(t)
	logger, _ := newLogger(sentry.CurrentHub())
	r := scopedRequest(t, "/api/v1/webhooks/mercadopago")

	sentryx.Alert(sentryx.CausesResponse(r.Context()), logger, "mp webhook: not recorded", "MP WEBHOOK NOT RECORDED", "data_id", "123")
	sentryx.CaptureRequestError(r.Context(), errors.New("insert failed"))

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want the alert alone", len(events))
	}
	if events[0].Message != "MP WEBHOOK NOT RECORDED" {
		t.Errorf("message = %q, want the alert", events[0].Message)
	}
}

func TestAnAlertIsOneErrorEventGroupedByKindWithItsIDsAsData(t *testing.T) {
	tr := bindGlobal(t)
	logger, buf := newLogger(sentry.CurrentHub())

	for _, booking := range []string{"b-1", "b-2"} {
		sentryx.Alert(context.Background(), logger, "refund: owed by hand", "MANUAL REFUND OWED",
			"booking_id", booking, "amount", 1500)
	}

	events := tr.sent()
	if len(events) != 2 {
		t.Fatalf("events = %d, want one per alert and none from the paired log line", len(events))
	}
	for _, ev := range events {
		if ev.Level != sentry.LevelError {
			t.Errorf("level = %q, want error", ev.Level)
		}
		if ev.Message != "MANUAL REFUND OWED" {
			t.Errorf("message = %q, want the kind without ids", ev.Message)
		}
		if !slices.Equal(ev.Fingerprint, []string{"MANUAL REFUND OWED"}) {
			t.Errorf("fingerprint = %v, want the kind", ev.Fingerprint)
		}
		if ev.Contexts["log"]["log_message"] != "refund: owed by hand" {
			t.Errorf("extra log_message = %v, want the readable line", ev.Contexts["log"]["log_message"])
		}
	}
	if events[0].Contexts["log"]["booking_id"] != "b-1" || events[1].Contexts["log"]["booking_id"] != "b-2" || events[0].Contexts["log"]["amount"] != "1500" {
		t.Errorf("extras = %v / %v, want the ids", events[0].Contexts, events[1].Contexts)
	}
	if strings.Count(buf.String(), "MANUAL REFUND OWED") != 2 || !strings.Contains(buf.String(), `"level":"ERROR"`) {
		t.Errorf("the alert must still be logged at error, once per alert; log:\n%s", buf.String())
	}
}

func TestAMarkedRecordIsNotSentTwice(t *testing.T) {
	tr := bindGlobal(t)
	logger, buf := newLogger(sentry.CurrentHub())

	logger.ErrorContext(sentryx.MarkReported(context.Background()), "already in sentry")

	if n := len(tr.sent()); n != 0 {
		t.Fatalf("events = %d, want none for a record already reported", n)
	}
	if !strings.Contains(buf.String(), "already in sentry") {
		t.Error("a marked record is still logged")
	}
}

func TestAPanicIsReportedWithAStackAndTheGoroutineName(t *testing.T) {
	tr := bindGlobal(t)

	func() {
		defer func() {
			if r := recover(); r != nil {
				sentryx.ReportPanic(context.Background(), "scheduler:release_expired", r)
			}
		}()
		panic("nil map write")
	}()

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	ev := events[0]
	if ev.Tags["goroutine"] != "scheduler:release_expired" {
		t.Errorf("tag goroutine = %q, want the name", ev.Tags["goroutine"])
	}
	if ev.Level != sentry.LevelFatal {
		t.Errorf("level = %q, want fatal", ev.Level)
	}
	if len(ev.Exception) == 0 || ev.Exception[len(ev.Exception)-1].Stacktrace == nil {
		t.Fatalf("exception = %+v, want the panic with a stack", ev.Exception)
	}
	if !strings.Contains(ev.Exception[len(ev.Exception)-1].Value, "nil map write") {
		t.Errorf("value = %q, want the panic value", ev.Exception[len(ev.Exception)-1].Value)
	}
	sentry.CaptureMessage("after")
	if after := tr.sent()[1]; after.Tags["goroutine"] != "" {
		t.Error("the goroutine tag must not stick to the process hub")
	}
}

// The bridge must not change what the event says about the request for a
// public route: a booking link carries its credential in the query string.
func TestASerializedRequestEventCarriesNoQueryValue(t *testing.T) {
	tr := bindGlobal(t)
	r := scopedRequest(t, "/api/v1/public/bookings/status?ref=tok-very-secret-value")

	sentryx.CaptureRequestError(r.Context(), errors.New("database unavailable"))

	events := tr.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	raw, err := json.Marshal(events[0])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "tok-very-secret-value") {
		t.Fatalf("the credential reached the event: %s", raw)
	}
}

func TestARefusalIsGroupedByKindAndStatus(t *testing.T) {
	tr := bindGlobal(t)
	clock := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(sentryx.SetNowForTest(func() time.Time { return clock }))
	for _, target := range []string{"/a/1", "/a/2"} {
		clock = clock.Add(10 * time.Minute) // past the throttle window
		r := scopedRequest(t, target)
		sentryx.CaptureRefusal(r.Context(), http.StatusServiceUnavailable, "checkout-unavailable", "GET /a/{id}")
	}

	events := tr.sent()
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	if !slices.Equal(events[0].Fingerprint, events[1].Fingerprint) {
		t.Errorf("fingerprints differ: %v vs %v", events[0].Fingerprint, events[1].Fingerprint)
	}
	if events[0].Level != sentry.LevelError || !strings.Contains(events[0].Message, "503") ||
		!strings.Contains(events[0].Message, "checkout-unavailable") {
		t.Errorf("event = %q %q, want an error naming the status and kind", events[0].Level, events[0].Message)
	}
}

// A goroutine with no recover of its own takes the process down on a panic,
// and the stack used to go to stderr only. RepanicAfterReport reports it,
// flushes, and lets the crash carry on.
func TestRepanicAfterReportSendsThePanicAndKeepsCrashing(t *testing.T) {
	tr := bindGlobal(t)

	var repanicked any
	func() {
		defer func() { repanicked = recover() }()
		func() {
			defer sentryx.RepanicAfterReport("ratelimit:evict")
			panic("evict: nil bucket")
		}()
	}()

	if repanicked != "evict: nil bucket" {
		t.Fatalf("recovered %v, want the original panic to continue", repanicked)
	}
	events := tr.sent()
	if len(events) != 1 || events[0].Tags["goroutine"] != "ratelimit:evict" {
		t.Fatalf("events = %+v, want one report tagged with the goroutine", events)
	}
}

// Some ids are kept out of Sentry on purpose (a booking id on the booking
// paths stays in our own log only); LogOnly writes the attribute to the log
// line and leaves it off the event.
func TestALogOnlyAttributeIsLoggedButNotSent(t *testing.T) {
	tr := bindGlobal(t)
	logger, buf := newLogger(sentry.CurrentHub())

	sentryx.Alert(context.Background(), logger, "cancel: notice not queued", "CANCELLATION NOTICE NOT QUEUED",
		sentryx.LogOnly("booking_id", "b-secret-1"), "complex_id", "c-1")
	logger.Error("plain line", sentryx.LogOnly("booking_id", "b-secret-2"))

	for _, ev := range tr.sent() {
		raw, _ := json.Marshal(ev)
		if strings.Contains(string(raw), "b-secret") {
			t.Errorf("a log-only attribute reached the event: %s", raw)
		}
	}
	if len(tr.sent()) != 2 || tr.sent()[0].Contexts["log"]["complex_id"] != "c-1" {
		t.Fatalf("events = %d, want both sent with their other data", len(tr.sent()))
	}
	if !strings.Contains(buf.String(), "b-secret-1") || !strings.Contains(buf.String(), "b-secret-2") {
		t.Errorf("a log-only attribute must still be logged; log:\n%s", buf.String())
	}
}

// ---------------------------------------------------------------------------
// Review corrections
// ---------------------------------------------------------------------------

// A hold token travels in the path (POST /api/v1/book/holds/{token}/release).
// The query was stripped; the path went out whole on every request event.
func TestACredentialInThePathNeverLeaves(t *testing.T) {
	tr := bindGlobal(t)
	const token = "hold-tok-9f8e7d6c5b4a3210"

	routed := scopedRequest(t, "/api/v1/book/holds/"+token+"/release")
	sentryx.SetRoute(routed.Context(), "POST /api/v1/book/holds/{token}/release")
	sentryx.CaptureRequestError(routed.Context(), errors.New("routed failure"))

	unrouted := scopedRequest(t, "/api/v1/book/holds/"+token+"/leave")
	sentryx.CaptureRequestError(unrouted.Context(), errors.New("unrouted failure"))

	events := tr.sent()
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	for _, ev := range events {
		raw, err := json.Marshal(ev)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if strings.Contains(string(raw), token) {
			t.Errorf("the hold token reached the event: %s", raw)
		}
	}
	if !strings.HasSuffix(events[0].Request.URL, "/api/v1/book/holds/{token}/release") {
		t.Errorf("url = %q, want the matched route pattern", events[0].Request.URL)
	}
	if !strings.Contains(events[1].Request.URL, "/api/v1/book/holds/") || !strings.HasSuffix(events[1].Request.URL, "/leave") {
		t.Errorf("url = %q, want the path shape kept with the credential segment replaced", events[1].Request.URL)
	}
}

// A Redis outage writes the same error line for every request. One event per
// line would burn the quota in minutes and bury the money alerts.
func TestARepeatingErrorLineIsThrottledWithASuppressedCount(t *testing.T) {
	tr := bindGlobal(t)
	clock := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(sentryx.SetNowForTest(func() time.Time { return clock }))
	logger, _ := newLogger(sentry.CurrentHub())

	for range 5 {
		logger.Error("rate limit: redis unavailable, falling back to local buckets")
	}
	logger.Error("a different failure")
	if got := len(tr.sent()); got != 2 {
		t.Fatalf("events = %d, want the first of each kind only", got)
	}

	clock = clock.Add(6 * time.Minute)
	logger.Error("rate limit: redis unavailable, falling back to local buckets")

	events := tr.sent()
	if len(events) != 3 {
		t.Fatalf("events = %d, want one more once the window passed", len(events))
	}
	if got := events[2].Contexts["log"]["suppressed"]; got != "4" {
		t.Errorf("suppressed = %v, want the 4 lines that were not sent", got)
	}
}

// Money alerts are never throttled: each one is a person owed money.
func TestAlertsAreNeverThrottled(t *testing.T) {
	tr := bindGlobal(t)
	clock := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(sentryx.SetNowForTest(func() time.Time { return clock }))
	logger, _ := newLogger(sentry.CurrentHub())

	for range 5 {
		sentryx.Alert(context.Background(), logger, "refund owed", "MANUAL REFUND OWED", "booking_id", "b")
	}
	if got := len(tr.sent()); got != 5 {
		t.Fatalf("events = %d, want every alert", got)
	}
}

// A database outage answers every request with the same 500.
func TestARepeating500IsThrottled(t *testing.T) {
	tr := bindGlobal(t)
	clock := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(sentryx.SetNowForTest(func() time.Time { return clock }))

	for i := range 4 {
		r := scopedRequest(t, fmt.Sprintf("/api/v1/courts/%d", i))
		sentryx.SetRoute(r.Context(), "GET /api/v1/courts/{id}")
		sentryx.CaptureRequestError(r.Context(), errors.New("pool: connection refused"))
	}
	if got := len(tr.sent()); got != 1 {
		t.Fatalf("events = %d, want one per route and error per window", got)
	}
}

// A client that hung up is not a server fault.
func TestAClientThatWentAwayIsNotReported(t *testing.T) {
	tr := bindGlobal(t)

	r := scopedRequest(t, "/api/v1/reports")
	sentryx.CaptureRequestError(r.Context(), fmt.Errorf("query: %w", context.Canceled))

	gone, cancel := context.WithCancel(scopedRequest(t, "/api/v1/reports").Context())
	cancel()
	sentryx.CaptureRequestError(gone, fmt.Errorf("query: %w", context.DeadlineExceeded))

	if got := len(tr.sent()); got != 0 {
		t.Fatalf("events = %d, want none for a client that went away", got)
	}
	if !sentryx.ClientGone(gone, context.DeadlineExceeded) || sentryx.ClientGone(context.Background(), context.DeadlineExceeded) {
		t.Error("ClientGone must tell a request whose context ended from a server-side timeout")
	}
}

// A side failure (an idempotency store that is down, a notice not queued)
// is reported on its own and must not hide the unrelated 500 that follows.
func TestASideFailureDoesNotHideALater500(t *testing.T) {
	tr := bindGlobal(t)
	logger, _ := newLogger(sentry.CurrentHub())
	r := scopedRequest(t, "/api/v1/bookings")

	logger.ErrorContext(r.Context(), "idempotency: store unavailable, continuing without it")
	sentryx.Alert(r.Context(), logger, "notice not queued", "CANCELLATION NOTICE NOT QUEUED")
	sentryx.CaptureRequestError(r.Context(), errors.New("insert booking: deadlock"))

	if got := len(tr.sent()); got != 3 {
		t.Fatalf("events = %d, want the two side failures and the 500", got)
	}
}

// The failure that causes the 5xx is the one event for it.
func TestALineThatCausesTheResponseIsTheOnlyEvent(t *testing.T) {
	tr := bindGlobal(t)
	logger, _ := newLogger(sentry.CurrentHub())
	r := scopedRequest(t, "/api/v1/complexes/1/mp/connect")

	logger.ErrorContext(sentryx.CausesResponse(r.Context()), "mp connect: oauth exchange failed", "error", "502")
	sentryx.CaptureRefusal(r.Context(), 502, "unavailable", "POST /api/v1/complexes/{id}/mp/connect")

	events := tr.sent()
	if len(events) != 1 || events[0].Message != "mp connect: oauth exchange failed" {
		t.Fatalf("events = %v, want the cause alone", events)
	}
}

// An alerted failure travels up as an error and is logged again by every
// layer it passes (and on every webhook retry); none of those is a new event.
func TestAnAlreadyAlertedErrorIsNotSentAgainDownstream(t *testing.T) {
	tr := bindGlobal(t)
	logger, _ := newLogger(sentry.CurrentHub())
	sentinel := errors.New("record payment: deadlock")

	err := fmt.Errorf("process webhook: %w", sentryx.AlreadyReported(sentinel))
	logger.Error("mp webhook: processing failed, event queued for retry", "error", err)

	if got := len(tr.sent()); got != 0 {
		t.Fatalf("events = %d, want none for an error already alerted", got)
	}
	if !errors.Is(err, sentinel) || err.Error() != "process webhook: record payment: deadlock" {
		t.Errorf("err = %q, want the chain and the text unchanged", err)
	}
}

// A standing condition (exhausted queue rows, reported by a cron every five
// minutes) is the same line forever. The window doubles while the line keeps
// coming back, up to an hour, so it reminds without flooding; once the line
// has been quiet for a full window it starts over.
func TestAStandingConditionBacksOffToHourlyReminders(t *testing.T) {
	tr := bindGlobal(t)
	clock := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	t.Cleanup(sentryx.SetNowForTest(func() time.Time { return clock }))
	logger, _ := newLogger(sentry.CurrentHub())

	for range 12 * 6 { // every five minutes for six hours
		logger.Error("cron_report_queue_depth: items have exhausted their retries and need a human")
		clock = clock.Add(5 * time.Minute)
	}
	sent := len(tr.sent())
	if sent > 10 || sent < 5 {
		t.Fatalf("events in six hours = %d, want a backing-off handful (first, then 10m, 20m, 40m, hourly)", sent)
	}

	clock = clock.Add(2 * time.Hour) // the condition cleared, then came back
	logger.Error("cron_report_queue_depth: items have exhausted their retries and need a human")
	clock = clock.Add(6 * time.Minute)
	logger.Error("cron_report_queue_depth: items have exhausted their retries and need a human")
	if got := len(tr.sent()) - sent; got != 2 {
		t.Errorf("after a quiet spell the window must start over at five minutes; got %d new events, want 2", got)
	}
}
