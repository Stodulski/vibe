package sentryx

import (
	"regexp"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
)

// throttleWindow is how long one kind of bridged error line, or one 500 on one
// route, sends at most one event. A Redis or database outage writes the same
// line for every request; without this it would spend the event quota in
// minutes and crowd out the alerts a person has to act on.
//
// A line that keeps coming back window after window is a standing condition
// (exhausted queue rows reported by a cron every five minutes): its window
// doubles each time it is sent again, up to maxThrottleWindow, and starts over
// once the line has been quiet for a whole window.
const throttleWindow = 5 * time.Minute

// maxThrottleWindow caps the backoff: a standing condition still reminds once
// an hour.
const maxThrottleWindow = time.Hour

// maxThrottleKeys bounds the throttle's memory. When it is full, windows that
// have already ended are dropped first, and if none have, the table starts
// over: a fresh table only lets one more event per kind through.
const maxThrottleKeys = 1024

// now is the throttle's clock, replaceable by a test.
var now = time.Now

type throttleState struct {
	windowStart time.Time
	window      time.Duration
	lastSeen    time.Time
	suppressed  int
}

// throttle allows the first event of a key, then at most one per window,
// reporting how many were held back in between. Alerts never go through it.
type throttle struct {
	mu   sync.Mutex
	keys map[string]*throttleState
}

// throttles holds one throttle per Sentry client, so the state follows the
// client events go to (one in the process; one per test that binds its own).
var throttles sync.Map // *sentry.Client -> *throttle

func throttleFor(client *sentry.Client) *throttle {
	if t, ok := throttles.Load(client); ok {
		return t.(*throttle) //nolint:errcheck,forcetypeassert // only *throttle is stored
	}
	t, _ := throttles.LoadOrStore(client, &throttle{keys: map[string]*throttleState{}})
	return t.(*throttle) //nolint:errcheck,forcetypeassert // only *throttle is stored
}

// allow reports whether an event for key goes out now, and how many events of
// key were suppressed since the last one that did.
func (t *throttle) allow(key string) (suppressed int, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	at := now()
	st, seen := t.keys[key]
	if seen && at.Sub(st.windowStart) < st.window {
		st.suppressed++
		st.lastSeen = at
		return 0, false
	}
	if seen {
		// Still coming back within the window just ended: back off. Quiet for
		// a whole window: start over.
		if at.Sub(st.lastSeen) <= st.window {
			st.window = min(2*st.window, maxThrottleWindow)
		} else {
			st.window = throttleWindow
		}
		suppressed = st.suppressed
		st.windowStart, st.lastSeen, st.suppressed = at, at, 0
		return suppressed, true
	}
	if len(t.keys) >= maxThrottleKeys {
		t.evict(at)
	}
	t.keys[key] = &throttleState{windowStart: at, lastSeen: at, window: throttleWindow}
	return 0, true
}

func (t *throttle) evict(at time.Time) {
	for k, st := range t.keys {
		if at.Sub(st.lastSeen) >= st.window {
			delete(t.keys, k)
		}
	}
	if len(t.keys) >= maxThrottleKeys {
		t.keys = map[string]*throttleState{}
	}
}

// idLike matches the ids and numbers an error text may carry, so the same
// failure about two different rows shares one throttle key.
var idLike = regexp.MustCompile(`[0-9a-fA-F-]{8,}|\d+`)

func normalizeForKey(s string) string {
	if len(s) > 200 {
		s = s[:200]
	}
	return idLike.ReplaceAllString(s, "#")
}
