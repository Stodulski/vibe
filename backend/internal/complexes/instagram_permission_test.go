package complexes

import (
	"net/http"
	"strings"
	"testing"
	"time"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
)

// Consent without the publishing permission is not a usable connection: it is
// refused with its own reason and nothing is stored. An answer that names no
// permissions at all is accepted, as before.
func TestConnectRefusesConsentWithoutThePublishingPermission(t *testing.T) {
	for _, tc := range []struct {
		permissions string
		connected   bool
	}{
		{`"instagram_business_basic"`, false},
		{`["instagram_business_basic"]`, false},
		{`"instagram_business_basic, instagram_business_content_publish"`, true},
		{`["instagram_business_basic","instagram_business_content_publish"]`, true},
		{`null`, true},
	} {
		h := newIGHarness(t, true)
		h.meta.permissions = tc.permissions
		state, cookie := h.connect(t)
		location := h.callback(t, InstagramCallback{Code: "the-code", State: state}, cookie).String()
		_, stored := h.store.conns[h.complex.ID]
		if stored != tc.connected {
			t.Errorf("permissions %s: stored = %v, want %v", tc.permissions, stored, tc.connected)
		}
		if !tc.connected && !strings.HasSuffix(location, "instagram=error&reason=permission") {
			t.Errorf("permissions %s: redirected to %s, want reason=permission", tc.permissions, location)
		}
	}
}

// The failures Meta documents as "try again" are retried even though they come
// as a 4xx: a server error (-1), a download timeout (-2), an unknown or service
// error (1, 2) and an image it could not fetch (9004).
func TestMetasTemporaryRefusalsAreRetried(t *testing.T) {
	for _, code := range []int{-2, -1, 1, 2, 9004} {
		h := newStoryHarness(t)
		h.meta.createFail = &graphFailure{status: http.StatusBadRequest, code: code}
		st := h.queueFreed(t, h.now.Add(3*time.Hour))
		h.stories.PublishDue(t.Context())
		if st.State.Status != complexstore.StoryPending || st.State.Attempts != 1 {
			t.Errorf("code %d: state = %+v, want pending after one attempt", code, st.State)
		}
	}
}

// Meta refusing for lack of permission (code 10) asks the owner to reconnect,
// like an invalid token: nothing else can fix it.
func TestAMissingPermissionFlagsTheConnection(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.createFail = &graphFailure{status: http.StatusForbidden, code: 10}
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryFailed || !h.store.accounts[h.complex].NeedsReconnect {
		t.Fatalf("state = %+v, needs reconnect = %v; want failed and flagged", st.State, h.store.accounts[h.complex].NeedsReconnect)
	}
}

// A publish Meta refuses because the container is gone or expired retries with
// a new one. Any other temporary refusal keeps it, so the next run can see
// whether the story went out after all.
func TestARefusedPublishKeepsOrReplacesTheContainer(t *testing.T) {
	for _, tc := range []struct {
		code, subcode int
		keep          bool
	}{
		{24, 2207006, false},
		{-2, 2207020, false},
		{-1, 2207053, true},
		{-1, 2207001, true},
	} {
		h := newStoryHarness(t)
		h.meta.publishFail = &graphFailure{status: http.StatusBadRequest, code: tc.code, subcode: tc.subcode}
		st := h.queueFreed(t, h.now.Add(3*time.Hour))
		h.stories.PublishDue(t.Context())
		if st.State.Status != complexstore.StoryPending || (st.State.ContainerID != "") != tc.keep {
			t.Errorf("code %d/%d: state = %+v, want pending with container kept = %v", tc.code, tc.subcode, st.State, tc.keep)
		}
	}
}
