package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/getsentry/sentry-go"

	"github.com/stodulski/vibe-server/internal/platform/config"
)

// bindProcessHub binds a recording client, running the production BeforeSend,
// to the process hub every logger and request hub reports through.
func bindProcessHub(t *testing.T) *recordingTransport {
	t.Helper()
	transport := &recordingTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:        "https://public@example.com/1",
		Transport:  transport,
		BeforeSend: scrubEvent,
	})
	if err != nil {
		t.Fatalf("sentry.NewClient() = %v", err)
	}
	hub := sentry.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })
	return transport
}

func eventsTitled(transport *recordingTransport, message string) []*sentry.Event {
	var out []*sentry.Event
	for _, ev := range transport.sent() {
		if ev.Message == message {
			out = append(out, ev)
		}
	}
	return out
}

// An exhausted cron retry, a job that settled badly, a store write that failed
// in a webhook: each is a logger.Error and nothing else. Without the bridge in
// the process logger none of them reached Sentry.
func TestEveryErrorLineOfTheProcessLoggerReachesSentry(t *testing.T) {
	transport := bindProcessHub(t)
	var out bytes.Buffer
	logger := baseLogger(config.Config{Env: "production"}, &out)

	logger.Error("cron: job gave up after exhausting its retries", "job", "release_expired",
		"error", "contact juan@example.com")
	logger.Warn("cron: a warning is not an incident")

	events := eventsTitled(transport, "cron: job gave up after exhausting its retries")
	if len(events) != 1 {
		t.Fatalf("events = %d, want exactly one for the error line", len(events))
	}
	ev := events[0]
	if ev.Level != sentry.LevelError {
		t.Errorf("level = %q, want error", ev.Level)
	}
	if got := ev.Contexts["log"]["version"]; got != version {
		t.Errorf("log context version = %v, want the logger's own attributes too", got)
	}
	if got, _ := ev.Contexts["log"]["error"].(string); strings.Contains(got, "juan@example.com") {
		t.Errorf("error = %q, want it scrubbed before it leaves", got)
	}
	if n := len(eventsTitled(transport, "cron: a warning is not an incident")); n != 0 {
		t.Errorf("warnings sent = %d, want none", n)
	}
}

// The social reporter already sends its own event for a failed post; the
// general bridge must not send a second one for the same record.
func TestASocialFailureIsReportedOnceThroughTheProcessLogger(t *testing.T) {
	transport := bindProcessHub(t)
	var out bytes.Buffer
	logger := baseLogger(config.Config{Env: "production"}, &out)

	logger.Error(socialFailureLogMessage, "post", "p-9", "status", "failed", "type", "image", "error", "meta 400")

	if n := len(transport.sent()); n != 1 {
		t.Fatalf("events = %d, want one: the social report, without a bridged twin", n)
	}
	if got := transport.sent()[0].Message; got != "social post p-9 ended failed" {
		t.Errorf("message = %q, want the social report", got)
	}
}

// app.background recovered a panic and logged one anonymous line: no stack
// reached anyone who is paged.
func TestABackgroundPanicIsReportedOnceWithItsStack(t *testing.T) {
	transport := bindProcessHub(t)
	var out bytes.Buffer
	app := &application{logger: baseLogger(config.Config{Env: "production"}, &out)}

	app.background(func() { panic("audit write: nil store") })
	app.wg.Wait()

	events := transport.sent()
	if len(events) != 1 {
		t.Fatalf("events = %d, want the panic once (not again through the log bridge)", len(events))
	}
	ev := events[0]
	if ev.Tags["goroutine"] != "background" || ev.Level != sentry.LevelFatal {
		t.Errorf("event = level %q tags %v, want a fatal report tagged background", ev.Level, ev.Tags)
	}
	if len(ev.Exception) == 0 || ev.Exception[len(ev.Exception)-1].Stacktrace == nil {
		t.Errorf("exception = %+v, want the stack", ev.Exception)
	}
	if !strings.Contains(out.String(), "background task panic") {
		t.Error("the panic is still logged")
	}
}

// A boot that dies after sentry.Init used to log, flush an empty queue and
// exit: a deploy that never came up left nothing in Sentry.
func TestABootFailureIsCapturedAndFlushedBeforeTheExit(t *testing.T) {
	transport := bindProcessHub(t)
	var out bytes.Buffer
	logger := baseLogger(config.Config{Env: "production"}, &out)

	var code = -1
	sentBeforeExit := 0
	previous := exitProcess
	exitProcess = func(c int) {
		code = c
		sentBeforeExit = len(eventsTitled(transport, "redis is required"))
	}
	t.Cleanup(func() { exitProcess = previous })

	bootFailed(logger, "redis is required", "error", "dial tcp: connection refused")

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if sentBeforeExit != 1 {
		t.Fatalf("events before exit = %d, want the failure captured before the process exits", sentBeforeExit)
	}
	if !strings.Contains(out.String(), "redis is required") {
		t.Error("the failure must still be logged")
	}
}
