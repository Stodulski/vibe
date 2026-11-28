package main

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

// background runs fn on a tracked goroutine, recovering panics so one failed
// task cannot take the process down, and so a graceful shutdown waits for it.
//
// A recovered panic is reported to Sentry with its stack, then logged with a
// context marked as reported so the log bridge does not send it twice.
//
// It stays in the composition root rather than moving to a package: it is
// process lifecycle, and every module that needs it receives it as a
// func(func()) it can call without knowing how goroutines here are tracked.
func (app *application) background(fn func()) {
	app.wg.Go(func() {
		defer func() {
			if err := recover(); err != nil {
				ctx := context.Background()
				sentryx.ReportPanic(ctx, "background", err)
				app.logger.ErrorContext(sentryx.MarkReported(ctx), "background task panic",
					"error", fmt.Sprintf("%v", err), "stack", string(debug.Stack()))
			}
		}()

		fn()
	})
}
