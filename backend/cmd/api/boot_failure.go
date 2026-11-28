package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

// exitProcess is os.Exit, replaceable by a test.
var exitProcess = os.Exit

// bootFlushTimeout bounds how long a failing boot waits for its report.
const bootFlushTimeout = 2 * time.Second

// bootFailed ends a boot that cannot continue once Sentry is initialised: it
// logs msg at error level — which the process logger's bridge captures as a
// Sentry error — flushes that event, and exits 1.
//
// os.Exit skips deferred calls, so the deferred sentry.Flush in main never
// runs on these paths; without the explicit flush the one event that says why
// a deploy never came up would be dropped with the process.
func bootFailed(logger *slog.Logger, msg string, args ...any) {
	logger.Error(msg, args...)
	sentryx.Flush(bootFlushTimeout)
	exitProcess(1)
}
