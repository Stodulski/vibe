// Package sentryx is how this process reports to Sentry.
//
// There are four ways an event leaves, and every one of them is here so that
// they can agree on one rule: one failure is one event.
//
//   - NewHandler bridges the logger. Every record at error level or above
//     becomes an error event grouped by its constant message, with the
//     record's attributes as extra data. This is the default path: a failure
//     that is logged is a failure that is reported.
//   - Alert is for the failures a person has to act on (money owed, a refund
//     that never landed, a fraud signal). It writes the error log line and
//     captures one event titled by the alert's kind, never by the booking it
//     is about, so every occurrence of one kind lands in one issue.
//   - CaptureRequestError and CaptureRefusal report a 5xx answer, with the
//     request attached, unless something on the same request already reported
//     the failure that caused it.
//   - ReportPanic reports a recovered panic with its stack.
//
// A log record written with a context marked by MarkReported is not sent by
// the bridge: the code that marked it already sent the event.
package sentryx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/getsentry/sentry-go"
)

// requestScope is the per-request reporting state: a hub cloned from the
// process hub, and whether an error event has already been captured for the
// request.
type requestScope struct {
	hub      *sentry.Hub
	captured atomic.Bool
	route    atomic.Pointer[string]
}

type scopeKey struct{}

type reportedKey struct{}

type causesResponseKey struct{}

// WithRequestScope returns r carrying a hub cloned for this request alone, with
// the request and its id attached to every event captured through it.
//
// The clone is what keeps one request's id off another request's event:
// sentry.CurrentHub is shared by every goroutine in the process.
//
// Query values are removed from the attached request, and so are credentials
// in the path. A booking link carries its credential in the query string and a
// slot hold carries its token in the path (/book/holds/{token}/release);
// BeforeSend scrubbing is the second line of defence, not the only one. The
// query keys stay, because knowing which parameters were present is most of
// the debugging value, and the path is replaced by the matched route pattern
// (SetRoute) or, before routing, by the path with every id-like segment
// replaced.
func WithRequestScope(r *http.Request, requestID string) *http.Request {
	hub := sentry.CurrentHub().Clone()
	scope := hub.Scope()
	scope.SetRequest(r)
	if requestID != "" {
		scope.SetTag("request_id", requestID)
	}
	rs := &requestScope{hub: hub}
	scope.AddEventProcessor(rs.sanitizeRequest)

	ctx := context.WithValue(r.Context(), scopeKey{}, rs)
	ctx = sentry.SetHubOnContext(ctx, hub)
	return r.WithContext(ctx)
}

// SetRoute records the route pattern ("METHOD /path/{param}") the request was
// matched to. The router calls it for every registered route, so an event
// carries the pattern instead of the raw path.
func SetRoute(ctx context.Context, pattern string) {
	if rs := scopeFrom(ctx); rs != nil {
		rs.route.Store(&pattern)
	}
}

func (rs *requestScope) routePattern() string {
	if p := rs.route.Load(); p != nil {
		return *p
	}
	return ""
}

func (rs *requestScope) sanitizeRequest(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	if event == nil || event.Request == nil {
		return event
	}
	event.Request.URL = sanitizeURL(event.Request.URL, rs.routePattern())
	event.Request.QueryString = queryKeys(event.Request.QueryString)
	for name, value := range event.Request.Headers {
		if strings.EqualFold(name, "Referer") {
			event.Request.Headers[name] = sanitizeURL(value, "")
		}
	}
	return event
}

// sanitizeURL drops the query and replaces the path: by the route pattern's
// path when there is one, otherwise by the path with id-like segments
// replaced.
func sanitizeURL(raw, pattern string) string {
	if i := strings.IndexByte(raw, '?'); i >= 0 {
		raw = raw[:i]
	}
	origin, path := splitOrigin(raw)
	if _, routePath, ok := strings.Cut(pattern, " "); ok && routePath != "" {
		return origin + routePath
	}
	return origin + scrubPath(path)
}

func splitOrigin(raw string) (origin, path string) {
	if i := strings.Index(raw, "://"); i >= 0 {
		if j := strings.IndexByte(raw[i+3:], '/'); j >= 0 {
			return raw[:i+3+j], raw[i+3+j:]
		}
		return raw, ""
	}
	return "", raw
}

// pathParam replaces a path segment that may be an id or a credential.
const pathParam = "{param}"

// scrubPath replaces every segment that looks like an id or a token: any
// segment of 8 or more characters with a digit in it, and any segment of 24 or
// more characters. Route words ("book", "holds", "release") and slugs stay.
func scrubPath(path string) string {
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		if len(seg) >= 24 || (len(seg) >= 8 && strings.ContainsAny(seg, "0123456789")) {
			segments[i] = pathParam
		}
	}
	return strings.Join(segments, "/")
}

// queryKeys renders a raw query as its sorted keys with every value replaced.
func queryKeys(raw string) string {
	if raw == "" {
		return ""
	}
	values, _ := url.ParseQuery(raw) //nolint:errcheck // whatever keys it recovered is what this wants
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k+"=REDACTED")
	}
	if len(keys) == 0 {
		return "(unparseable)"
	}
	sort.Strings(keys)
	return strings.Join(keys, "&")
}

func scopeFrom(ctx context.Context) *requestScope {
	if ctx == nil {
		return nil
	}
	rs, _ := ctx.Value(scopeKey{}).(*requestScope) //nolint:errcheck // absent means no request scope
	return rs
}

// Hub returns the hub events for ctx go through: the request's own hub when ctx
// belongs to a request, otherwise the process hub.
func Hub(ctx context.Context) *sentry.Hub {
	if rs := scopeFrom(ctx); rs != nil {
		return rs.hub
	}
	if ctx != nil {
		if hub := sentry.GetHubFromContext(ctx); hub != nil {
			return hub
		}
	}
	return sentry.CurrentHub()
}

// MarkReported returns ctx marked so that the bridge does not send a record
// logged with it: the caller already captured the event for that failure.
func MarkReported(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, reportedKey{}, true)
}

func isReported(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	marked, _ := ctx.Value(reportedKey{}).(bool) //nolint:errcheck // absent means unmarked
	return marked
}

// CausesResponse returns ctx marked as the cause of the request's 5xx answer.
// An error logged or alerted with it is the one event for that failure: the
// generic 500 or refusal capture that follows is skipped. A failure logged
// without the mark is a side failure, reported on its own, and does not hide a
// later 500 from an unrelated cause.
func CausesResponse(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, causesResponseKey{}, true)
}

func causesResponse(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	marked, _ := ctx.Value(causesResponseKey{}).(bool) //nolint:errcheck // absent means unmarked
	return marked
}

// capture sends event on ctx's hub. Only a failure marked CausesResponse
// claims the request's one 5xx event.
func capture(ctx context.Context, event *sentry.Event) {
	if rs := scopeFrom(ctx); rs != nil && causesResponse(ctx) {
		rs.captured.Store(true)
	}
	Hub(ctx).CaptureEvent(event)
}

// claimRequest reports whether a generic 5xx capture should go out for ctx: not
// when the request already reported the failure that caused it.
func claimRequest(ctx context.Context) bool {
	rs := scopeFrom(ctx)
	if rs == nil {
		return true
	}
	return rs.captured.CompareAndSwap(false, true)
}

// ClientGone reports whether err is a request that ended because the client
// went away: a cancelled context, or any failure once the request's own
// context is done. A server-side timeout on a live request is not one.
func ClientGone(ctx context.Context, err error) bool {
	if errors.Is(err, context.Canceled) {
		return true
	}
	return ctx != nil && ctx.Err() != nil
}

// CaptureRequestError reports the error behind a 500 answer, with a stack and
// the request. It sends nothing when the client went away, when the request
// already reported the failure that caused it, or when the same error on the
// same route was reported within the throttle window.
func CaptureRequestError(ctx context.Context, err error) {
	if err == nil || ClientGone(ctx, err) || !claimRequest(ctx) {
		return
	}
	hub := Hub(ctx)
	client := hub.Client()
	if client == nil {
		return
	}
	route := ""
	if rs := scopeFrom(ctx); rs != nil {
		route = rs.routePattern()
	}
	suppressed, ok := throttleFor(client).allow("5xx|" + route + "|" + normalizeForKey(err.Error()))
	if !ok {
		return
	}
	ev := client.EventFromException(err, sentry.LevelError)
	if suppressed > 0 {
		ev.Contexts = map[string]sentry.Context{ContextKey: {"suppressed": strconv.Itoa(suppressed)}}
	}
	hub.CaptureEvent(ev)
}

// CaptureRefusal reports a deliberate 5xx answer (a provider down, a dependency
// unavailable). Refusals of one kind on one route group together; route is the
// matched pattern, never the raw path, which would split the issue per id.
func CaptureRefusal(ctx context.Context, status int, kind, route string) {
	if !claimRequest(ctx) {
		return
	}
	hub := Hub(ctx)
	client := hub.Client()
	if client == nil {
		return
	}
	suppressed, ok := throttleFor(client).allow(fmt.Sprintf("refusal|%d|%s|%s", status, kind, route))
	if !ok {
		return
	}
	message := fmt.Sprintf("%d %s refusal", status, kind)
	ev := sentry.NewEvent()
	ev.Level = sentry.LevelError
	ev.Message = message
	ev.Fingerprint = []string{"refusal", fmt.Sprint(status), kind, route}
	ev.Tags = map[string]string{"refusal.kind": kind, "http.status": fmt.Sprint(status)}
	if route != "" {
		ev.Tags["route"] = route
	}
	if suppressed > 0 {
		ev.Contexts = map[string]sentry.Context{ContextKey: {"suppressed": strconv.Itoa(suppressed)}}
	}
	hub.CaptureEvent(ev)
}

// Alert reports a failure a person has to act on. It logs logMsg at error
// level with args, and captures one error event titled alert and grouped by
// it. alert names the kind of failure and must be constant: ids, amounts and
// errors go in args, where they become the event's extra data.
func Alert(ctx context.Context, logger *slog.Logger, logMsg, alert string, args ...any) {
	if ctx == nil {
		ctx = context.Background()
	}
	attrs := argsToAttrs(args)
	ev := newRecordEvent(alert, flatten("", attrs))
	ev.Contexts[ContextKey]["log_message"] = logMsg
	ev.Tags["alert"] = "true"
	capture(ctx, ev)

	if logger != nil {
		logger.LogAttrs(MarkReported(ctx), slog.LevelError, logMsg, append(attrs, slog.String("alert", alert))...)
	}
}

// ReportPanic reports a recovered panic value, tagged with the name of the
// goroutine or job it unwound, with the stack of the panicking goroutine. Call
// it from the deferred function that recovered.
func ReportPanic(ctx context.Context, name string, recovered any) {
	if recovered == nil {
		return
	}
	err, ok := recovered.(error)
	if !ok {
		err = fmt.Errorf("panic: %v", recovered)
	}
	if rs := scopeFrom(ctx); rs != nil {
		rs.captured.Store(true)
	}
	hub := Hub(ctx).Clone()
	if name != "" {
		hub.Scope().SetTag("goroutine", name)
	}
	hub.Recover(err)
}

// Flush waits for queued events, for a process about to exit.
func Flush(timeout time.Duration) bool {
	return sentry.Flush(timeout)
}

// ContextKey names the event context that carries a record's attributes. The
// SDK has no extra-data field any more; a context is its replacement, and
// cmd/api's BeforeSend scrubs every string in it.
const ContextKey = "log"

// tagKeys are the attribute keys worth searching an issue by. Every attribute
// is extra data; these are tags as well.
var tagKeys = map[string]bool{
	"request_id":      true,
	"complex_id":      true,
	"booking_id":      true,
	"registration_id": true,
	"payment_id":      true,
	"mp_payment_id":   true,
	"job":             true,
	"job_type":        true,
	"goroutine":       true,
}

// maxTagValue is Sentry's limit on a tag value.
const maxTagValue = 200

type field struct{ key, value string }

func newRecordEvent(message string, fields []field) *sentry.Event {
	ev := sentry.NewEvent()
	ev.Level = sentry.LevelError
	ev.Message = message
	ev.Fingerprint = []string{message}
	data := make(sentry.Context, len(fields)+1)
	ev.Contexts = map[string]sentry.Context{ContextKey: data}
	ev.Tags = map[string]string{}
	for _, f := range fields {
		data[f.key] = f.value
		if tagKeys[f.key] && f.value != "" {
			v := f.value
			if len(v) > maxTagValue {
				v = v[:maxTagValue]
			}
			ev.Tags[f.key] = v
		}
	}
	// Where the line was logged from: the frames under the logger.
	ev.Threads = []sentry.Thread{{Stacktrace: sentry.NewStacktrace(), Current: true}}
	return ev
}

func argsToAttrs(args []any) []slog.Attr {
	if len(args) == 0 {
		return nil
	}
	r := slog.NewRecord(time.Time{}, slog.LevelError, "", 0)
	r.Add(args...)
	attrs := make([]slog.Attr, 0, r.NumAttrs())
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)
		return true
	})
	return attrs
}

// logOnly marks a value that belongs in the log line and never in an event.
type logOnly struct{ v any }

func (l logOnly) LogValue() slog.Value { return slog.AnyValue(l.v) }

// LogOnly returns an attribute that is written to the log line but left off
// any Sentry event built from it: for an id kept out of the third party on
// purpose.
func LogOnly(key string, value any) slog.Attr {
	return slog.Any(key, logOnly{v: value})
}

func flatten(prefix string, attrs []slog.Attr) []field {
	var out []field
	for _, a := range attrs {
		if a.Value.Kind() == slog.KindLogValuer {
			if _, skip := a.Value.LogValuer().(logOnly); skip {
				continue
			}
		}
		a.Value = a.Value.Resolve()
		if a.Equal(slog.Attr{}) {
			continue
		}
		key := a.Key
		if prefix != "" && key != "" {
			key = prefix + "." + key
		} else if key == "" {
			key = prefix
		}
		if a.Value.Kind() == slog.KindGroup {
			out = append(out, flatten(key, a.Value.Group())...)
			continue
		}
		out = append(out, field{key: key, value: valueString(a.Value)})
	}
	return out
}

func valueString(v slog.Value) string {
	if v.Kind() == slog.KindAny {
		if err, ok := v.Any().(error); ok && err != nil {
			return err.Error()
		}
	}
	return v.String()
}

// flushOnCrash bounds how long a crashing goroutine waits for its report.
const flushOnCrash = 2 * time.Second

// RepanicAfterReport is for a goroutine with no recover of its own: deferred
// directly, it reports a panic with its stack, flushes, and panics again with
// the same value, so the process still crashes the way it did before.
func RepanicAfterReport(name string) {
	r := recover()
	if r == nil {
		return
	}
	ReportPanic(context.Background(), name, r)
	sentry.Flush(flushOnCrash)
	panic(r)
}
