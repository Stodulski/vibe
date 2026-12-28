package complexes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	authstore "github.com/stodulski/vibe-server/internal/auth/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/instagram"
	"github.com/stodulski/vibe-server/internal/timezone"
)

const storyToken = "IGQVJstory-publishing-secret-token"

// memStoryStore is an in-memory InstagramStoryStore. Which daily stories are
// due, the freed cap and the leases are SQL and are tested against Postgres
// (store/instagram_stories_integration_test.go); here the queue keeps what it
// is given, deduplicated by key.
type memStoryStore struct {
	mu       sync.Mutex
	settings map[uuid.UUID]complexstore.StorySettings
	stories  []*memStory
	accounts map[uuid.UUID]*complexstore.StoryAccount
	// failSaves makes that many SaveStoryState calls fail, storing nothing.
	failSaves int
	// dailyStartsOn is what the last SaveStorySettings was given; which save
	// stores it is SQL, tested against Postgres.
	dailyStartsOn time.Time
}

type memStory struct {
	complexstore.NewStory
	ID    uuid.UUID
	State complexstore.StoryState
}

func newMemStoryStore() *memStoryStore {
	return &memStoryStore{settings: map[uuid.UUID]complexstore.StorySettings{}, accounts: map[uuid.UUID]*complexstore.StoryAccount{}}
}

func (s *memStoryStore) GetStorySettings(_ context.Context, id uuid.UUID) (complexstore.StorySettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.settings[id]; ok {
		return st, nil
	}
	return complexstore.DefaultStorySettings(), nil
}

func (s *memStoryStore) SaveStorySettings(_ context.Context, id uuid.UUID, in complexstore.StorySettings, dailyStartsOn time.Time) (complexstore.StorySettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings[id] = in
	s.dailyStartsOn = dailyStartsOn
	return in, nil
}

func (s *memStoryStore) ListRecentStories(_ context.Context, id uuid.UUID, limit int) ([]complexstore.RecentStory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []complexstore.RecentStory
	for i := len(s.stories) - 1; i >= 0 && len(out) < limit; i-- {
		st := s.stories[i]
		if st.ComplexID != id {
			continue
		}
		r := complexstore.RecentStory{Kind: st.Kind, Status: st.State.Status, ScheduledFor: st.ScheduledFor, PublishedAt: st.State.PublishedAt}
		if st.State.Reason != "" {
			reason := st.State.Reason
			r.Reason = &reason
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *memStoryStore) QueueFreedStory(ctx context.Context, story complexstore.NewStory) (bool, error) {
	settings, _ := s.GetStorySettings(ctx, story.ComplexID)
	if !settings.FreedEnabled {
		return false, nil
	}
	return s.QueueStory(ctx, story)
}

func (s *memStoryStore) QueueStory(_ context.Context, story complexstore.NewStory) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.stories {
		recent := st.State.Status == complexstore.StoryPublished && st.State.PublishedAt != nil && st.State.PublishedAt.After(story.PublishedSince)
		sameSlot := story.SlotKey != "" && strings.HasPrefix(st.DedupKey, story.SlotKey) &&
			(st.State.Status == complexstore.StoryPending || recent)
		if st.ComplexID == story.ComplexID && (st.DedupKey == story.DedupKey || sameSlot) {
			return false, nil
		}
	}
	s.stories = append(s.stories, &memStory{NewStory: story, ID: uuid.New(), State: complexstore.StoryState{
		Status: complexstore.StoryPending, NextAttemptAt: story.ScheduledFor,
	}})
	return true, nil
}

func (s *memStoryStore) ListDailyStoriesDue(context.Context, time.Time, time.Time, string, string, int) ([]complexstore.DailyStoryDue, error) {
	return nil, nil
}

func (s *memStoryStore) ClaimDueStories(_ context.Context, now, _ time.Time, limit int) ([]complexstore.QueuedStory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []complexstore.QueuedStory
	for _, st := range s.stories {
		if st.State.Status != complexstore.StoryPending || st.State.NextAttemptAt.After(now) || len(out) == limit {
			continue
		}
		out = append(out, complexstore.QueuedStory{
			ID: st.ID, ComplexID: st.ComplexID, Kind: st.Kind, ImageURL: st.ImageURL, QueuedDay: st.QueuedDay,
			SlotStartsAt: st.SlotStartsAt, ScheduledFor: st.ScheduledFor, Attempts: st.State.Attempts,
			ContainerID: st.State.ContainerID, ContainerCreatedAt: st.State.ContainerCreatedAt,
		})
	}
	return out, nil
}

func (s *memStoryStore) SaveStoryState(ctx context.Context, id uuid.UUID, st complexstore.StoryState) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failSaves > 0 {
		s.failSaves--
		return errors.New("connection reset")
	}
	for _, m := range s.stories {
		if m.ID == id {
			m.State = st
		}
	}
	return nil
}

func (s *memStoryStore) SaveStoryContainer(ctx context.Context, id uuid.UUID, containerID string, createdAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.stories {
		if m.ID == id {
			m.State.ContainerID, m.State.ContainerCreatedAt = containerID, &createdAt
		}
	}
	return nil
}

func (s *memStoryStore) StoryAccount(_ context.Context, id uuid.UUID) (*complexstore.StoryAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.accounts[id]
	if !ok {
		return nil, data.ErrRecordNotFound
	}
	cp := *a
	return &cp, nil
}

func (s *memStoryStore) MarkStoryAccountNeedsReconnect(_ context.Context, id uuid.UUID, oldExpiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.accounts[id]; ok && a.ExpiresAt.Equal(oldExpiresAt) {
		a.NeedsReconnect = true
	}
	return nil
}

func (s *memStoryStore) only(t *testing.T) *memStory {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.stories) != 1 {
		t.Fatalf("want exactly one story queued; got %d", len(s.stories))
	}
	return s.stories[0]
}

// fakeStoryMeta is an httptest stand-in for graph.instagram.com's publishing
// endpoints and for the landing's story image route.
type fakeStoryMeta struct {
	srv *httptest.Server
	mu  sync.Mutex
	// calls lists "METHOD path" of every Instagram request, in order.
	calls []string
	// imageStatus is what the image route answers (200 by default).
	imageStatus int
	// imageParts, when set, is the image route's X-Story-Parts.
	imageParts string
	// quotaUsed is the publishing limit's usage, out of 100.
	quotaUsed int
	// containerStatus is what the container status answers.
	containerStatus string
	// createFail and publishFail, when set, are the status and Graph code the
	// container creation and the publish answer with.
	createFail, publishFail *graphFailure
	// sentImageURL is the image_url the container was created with.
	sentImageURL string
	// onPublish, when set, runs as media_publish arrives; onCreate as the
	// container creation does.
	onPublish, onCreate func()
	// imageFetches lists the request URI of every image request, in order.
	imageFetches []string
	// message, when set, is the error message failures carry.
	message string
}

type graphFailure struct {
	status, code int
	transient    bool
	subcode      int
}

func newFakeStoryMeta(t *testing.T) *fakeStoryMeta {
	t.Helper()
	f := &fakeStoryMeta{imageStatus: http.StatusOK, containerStatus: instagram.ContainerFinished}
	mux := http.NewServeMux()
	fail := func(w http.ResponseWriter, g *graphFailure) {
		msg := "refused for " + storyToken
		if f.message != "" {
			msg = f.message
		}
		body, _ := json.Marshal(map[string]any{"error": map[string]any{"message": msg, "code": g.code, "error_subcode": g.subcode, "is_transient": g.transient}})
		w.WriteHeader(g.status)
		_, _ = w.Write(body)
	}
	authorized := func(w http.ResponseWriter, r *http.Request) bool {
		_ = r.ParseForm()
		if r.Form.Get("access_token") != storyToken {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Invalid OAuth access token","code":190}}`))
			return false
		}
		f.mu.Lock()
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		f.mu.Unlock()
		return true
	}
	mux.HandleFunc("GET /historias/c/{slug}/{piece}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.imageFetches = append(f.imageFetches, r.RequestURI)
		status := f.imageStatus
		if f.imageParts != "" {
			w.Header().Set("X-Story-Parts", f.imageParts)
		}
		f.mu.Unlock()
		w.WriteHeader(status)
	})
	mux.HandleFunc("GET /v27.0/1784/content_publishing_limit", func(w http.ResponseWriter, r *http.Request) {
		if authorized(w, r) {
			_, _ = w.Write([]byte(`{"data":[{"quota_usage":` + strconv.Itoa(f.quotaUsed) + `,"config":{"quota_total":100}}]}`))
		}
	})
	mux.HandleFunc("POST /v27.0/1784/media", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		if f.onCreate != nil {
			f.onCreate()
		}
		if f.createFail != nil {
			fail(w, f.createFail)
			return
		}
		if r.PostForm.Get("media_type") != "STORIES" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.sentImageURL = r.PostForm.Get("image_url")
		f.mu.Unlock()
		_, _ = w.Write([]byte(`{"id":"container-1"}`))
	})
	mux.HandleFunc("GET /v27.0/container-1", func(w http.ResponseWriter, r *http.Request) {
		if authorized(w, r) {
			f.mu.Lock()
			status := f.containerStatus
			f.mu.Unlock()
			_, _ = w.Write([]byte(`{"status_code":"` + status + `","id":"container-1"}`))
		}
	})
	mux.HandleFunc("POST /v27.0/1784/media_publish", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		if f.publishFail != nil {
			fail(w, f.publishFail)
			return
		}
		if r.PostForm.Get("creation_id") != "container-1" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if f.onPublish != nil {
			f.onPublish()
		}
		// Meta reports a published container as PUBLISHED from now on.
		f.mu.Lock()
		f.containerStatus = instagram.ContainerPublished
		f.mu.Unlock()
		_, _ = w.Write([]byte(`{"id":"media-9"}`))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

// count is how many Instagram requests were "METHOD path".
func (f *fakeStoryMeta) count(call string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == call {
			n++
		}
	}
	return n
}

func (f *fakeStoryMeta) instagramCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

type storyHarness struct {
	stories *InstagramStories
	store   *memStoryStore
	meta    *fakeStoryMeta
	logs    *bytes.Buffer
	now     time.Time
	complex uuid.UUID
}

// venueTime is a wall-clock time at the venue on a fixed day.
func venueTime(hour, minute int) time.Time {
	return time.Date(2026, 11, 20, hour, minute, 0, 0, timezone.Argentina)
}

func newStoryHarness(t *testing.T) *storyHarness {
	t.Helper()
	meta := newFakeStoryMeta(t)
	logs := &bytes.Buffer{}
	h := &storyHarness{store: newMemStoryStore(), meta: meta, logs: logs, now: venueTime(12, 0), complex: uuid.New()}
	h.store.accounts[h.complex] = &complexstore.StoryAccount{InstagramUserID: "1784", AccessToken: storyToken, ExpiresAt: h.now.Add(30 * 24 * time.Hour), MPConnected: true}
	h.store.settings[h.complex] = complexstore.StorySettings{DailyEnabled: true, DailyTime: "10:00", FreedEnabled: true, FreedDailyCap: 5}
	h.stories = NewInstagramStories(InstagramStoriesDeps{
		API:    instagram.New(instagram.Config{GraphBase: meta.srv.URL}),
		Store:  h.store,
		Logger: slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}, InstagramStoriesConfig{Available: true, PublicURL: meta.srv.URL, Now: func() time.Time { return h.now }})
	return h
}

// cancel frees a 90-minute padel slot on court that starts at startsAt.
func (h *storyHarness) cancel(t *testing.T, court uuid.UUID, startsAt time.Time) {
	t.Helper()
	h.cancelSlot(t, court, "padel", startsAt, 90*time.Minute)
}

func (h *storyHarness) cancelSlot(t *testing.T, court uuid.UUID, sport string, startsAt time.Time, length time.Duration) {
	t.Helper()
	h.stories.SlotCancelled(t.Context(), uuid.New(), h.complex, court, sport, "club-padel", startsAt, startsAt.Add(length))
}

// queueFreed queues a freed story directly, as SlotCancelled does.
func (h *storyHarness) queueFreed(t *testing.T, startsAt time.Time) *memStory {
	t.Helper()
	h.cancel(t, uuid.New(), startsAt)
	return h.store.only(t)
}

func (h *storyHarness) assertNoToken(t *testing.T) {
	t.Helper()
	if strings.Contains(h.logs.String(), storyToken) {
		t.Fatalf("the token reached the logs:\n%s", h.logs.String())
	}
	for _, st := range h.store.stories {
		if strings.Contains(st.State.Reason, storyToken) {
			t.Fatalf("the token reached a stored reason: %q", st.State.Reason)
		}
	}
}

// --- Settings routes --------------------------------------------------------

func newStoryRoutesHarness(t *testing.T, available bool) (*igHarness, *memStoryStore) {
	t.Helper()
	h := newIGHarness(t, available)
	store := newMemStoryStore()
	h.ig.stories = store
	return h, store
}

func storyRequest(t *testing.T, h *igHarness, method, body, email string) *httptest.ResponseRecorder {
	t.Helper()
	r := ownerRequest(t, method, "/api/v1/complexes/x/instagram/stories", h.owner, h.complex, nil, body)
	r = httpx.ContextSetUser(r, &authstore.User{ID: h.owner, Role: "owner", Email: email})
	w := httptest.NewRecorder()
	if method == http.MethodGet {
		h.ig.StorySettings(w, r)
	} else {
		h.ig.UpdateStorySettings(w, r)
	}
	return w
}

// A complex that never saved its settings has every story off, the daily time
// at 10:00 and the cap at 5: connecting publishes nothing by itself.
func TestStorySettingsDefaultToEverythingOff(t *testing.T) {
	h, _ := newStoryRoutesHarness(t, true)
	w := storyRequest(t, h, http.MethodGet, "", "owner@vibe.test")
	if w.Code != http.StatusOK {
		t.Fatalf("GET = %d %s", w.Code, w.Body.String())
	}
	var body struct {
		Settings map[string]any `json:"settings"`
		Recent   []any          `json:"recent"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"daily_enabled": false, "daily_time": "10:00", "freed_enabled": false, "freed_daily_cap": float64(5)}
	for k, v := range want {
		if body.Settings[k] != v {
			t.Errorf("settings.%s = %v, want %v", k, body.Settings[k], v)
		}
	}
	if body.Recent == nil || len(body.Recent) != 0 {
		t.Errorf("recent = %v, want an empty list", body.Recent)
	}
}

// The daily time must be HH:MM from 08:00 to 22:00 and the cap 1..10; a
// refused body stores nothing, an accepted one is what GET answers next.
func TestStorySettingsValidateTheTimeAndTheCap(t *testing.T) {
	h, store := newStoryRoutesHarness(t, true)
	body := func(dailyTime string, limit int) string {
		return `{"daily_enabled":true,"daily_time":"` + dailyTime + `","freed_enabled":true,"freed_daily_cap":` + strconv.Itoa(limit) + `}`
	}
	for _, tc := range []struct {
		body string
		want int
	}{
		{body("07:59", 5), http.StatusUnprocessableEntity},
		{body("22:01", 5), http.StatusUnprocessableEntity},
		{body("9:00", 5), http.StatusUnprocessableEntity},
		{body("24:00", 5), http.StatusUnprocessableEntity},
		{body("10:00", 0), http.StatusUnprocessableEntity},
		{body("10:00", 11), http.StatusUnprocessableEntity},
		{`{"daily_enabled":true,"daily_time":"10:00","freed_daily_cap":3}`, http.StatusUnprocessableEntity},
	} {
		if w := storyRequest(t, h, http.MethodPut, tc.body, "owner@vibe.test"); w.Code != tc.want {
			t.Errorf("PUT %s = %d, want %d (%s)", tc.body, w.Code, tc.want, w.Body.String())
		}
	}
	if len(store.settings) != 0 {
		t.Fatalf("a refused body stored settings: %+v", store.settings)
	}
	for _, edge := range []struct {
		time  string
		limit int
	}{{"08:00", 1}, {"22:00", 10}} {
		if w := storyRequest(t, h, http.MethodPut, body(edge.time, edge.limit), "owner@vibe.test"); w.Code != http.StatusOK {
			t.Fatalf("PUT %s/%d = %d %s", edge.time, edge.limit, w.Code, w.Body.String())
		}
	}
	got := store.settings[h.complex.ID]
	if !got.DailyEnabled || got.DailyTime != "22:00" || !got.FreedEnabled || got.FreedDailyCap != 10 {
		t.Fatalf("stored settings = %+v", got)
	}
}

// Both routes follow connect's rule: off, or for an owner off the allow list,
// they answer 501 and store nothing.
func TestStoryRoutesAnswer501WhenInstagramIsNotOffered(t *testing.T) {
	h, store := newStoryRoutesHarness(t, false)
	put := `{"daily_enabled":true,"daily_time":"10:00","freed_enabled":true,"freed_daily_cap":3}`
	if w := storyRequest(t, h, http.MethodGet, "", "owner@vibe.test"); w.Code != http.StatusNotImplemented {
		t.Errorf("GET with the feature off = %d, want 501", w.Code)
	}
	if w := storyRequest(t, h, http.MethodPut, put, "owner@vibe.test"); w.Code != http.StatusNotImplemented {
		t.Errorf("PUT with the feature off = %d, want 501", w.Code)
	}

	h.ig.cfg.Available = true
	h.ig.cfg.AllowedEmails = []string{"tester@vibe.test"}
	if w := storyRequest(t, h, http.MethodPut, put, "other@vibe.test"); w.Code != http.StatusNotImplemented {
		t.Errorf("PUT for an owner off the list = %d, want 501", w.Code)
	}
	if len(store.settings) != 0 {
		t.Fatalf("a refused PUT stored settings: %+v", store.settings)
	}
	if w := storyRequest(t, h, http.MethodPut, put, "Tester@vibe.test"); w.Code != http.StatusOK {
		t.Errorf("PUT for an owner on the list = %d, want 200", w.Code)
	}
}

// --- Freed stories ----------------------------------------------------------

// A cancellation queues one story naming the slot, and the same slot freed a
// second time, by another booking, is not queued again while the first waits.
func TestAFreedSlotQueuesOneStoryWithItsImage(t *testing.T) {
	h := newStoryHarness(t)
	court := uuid.New()
	starts := venueTime(18, 30)
	h.cancel(t, court, starts)
	h.cancel(t, court, starts)

	st := h.store.only(t)
	u, err := url.Parse(st.ImageURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Path != "/historias/c/club-padel/liberado.jpg" || q.Get("fecha") != "2026-11-20" || q.Get("hora") != "18:30" ||
		q.Get("cancha") != court.String() || q.Get("duracion") != "90" {
		t.Fatalf("image URL = %s", st.ImageURL)
	}
	if !st.ScheduledFor.Equal(h.now) {
		t.Fatalf("scheduled for %s, want now (%s)", st.ScheduledFor, h.now)
	}

	// Three hours after the first went out, the slot booked and cancelled again
	// is news.
	published := h.now.Add(-3*time.Hour - time.Minute)
	st.State.Status, st.State.PublishedAt = complexstore.StoryPublished, &published
	h.cancel(t, court, starts)
	if n := len(h.store.stories); n != 2 {
		t.Fatalf("%d stories after the slot was freed again, want 2", n)
	}
}

// A freed story needs freed stories on and a usable connection, and a slot
// from an hour to 48 hours away.
func TestAFreedSlotIsQueuedOnlyWhenItMayBePublished(t *testing.T) {
	cases := []struct {
		name    string
		starts  time.Duration // after now
		prepare func(h *storyHarness)
		want    bool
	}{
		{"an hour away", time.Hour, nil, true},
		{"48 hours away", 48 * time.Hour, nil, true},
		{"59 minutes away", 59 * time.Minute, nil, false},
		{"in the past", -time.Hour, nil, false},
		{"more than 48 hours away", 48*time.Hour + time.Minute, nil, false},
		{"freed stories off", 3 * time.Hour, func(h *storyHarness) {
			s := h.store.settings[h.complex]
			s.FreedEnabled = false
			h.store.settings[h.complex] = s
		}, false},
		{"not connected", 3 * time.Hour, func(h *storyHarness) { delete(h.store.accounts, h.complex) }, false},
		{"needs reconnect", 3 * time.Hour, func(h *storyHarness) { h.store.accounts[h.complex].NeedsReconnect = true }, false},
		{"token expired", 3 * time.Hour, func(h *storyHarness) { h.store.accounts[h.complex].ExpiresAt = h.now.Add(-time.Minute) }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newStoryHarness(t)
			if tc.prepare != nil {
				tc.prepare(h)
			}
			h.cancel(t, uuid.New(), h.now.Add(tc.starts))
			if got := len(h.store.stories) == 1; got != tc.want {
				t.Fatalf("queued = %v, want %v", got, tc.want)
			}
		})
	}
}

// In quiet hours a freed story waits for 08:00, and a slot that would then be
// less than an hour away is not queued at all.
func TestAFreedSlotInQuietHoursWaitsForEightOClock(t *testing.T) {
	h := newStoryHarness(t)
	h.now = venueTime(23, 30)
	h.cancel(t, uuid.New(), venueTime(23, 30).Add(9*time.Hour)) // 08:30 next day
	if len(h.store.stories) != 0 {
		t.Fatal("a slot 30 minutes after quiet hours end was queued")
	}

	h.cancel(t, uuid.New(), venueTime(23, 30).Add(10*time.Hour+30*time.Minute)) // 10:00 next day
	st := h.store.only(t)
	if want := time.Date(2026, 11, 21, 8, 0, 0, 0, timezone.Argentina); !st.ScheduledFor.Equal(want) {
		t.Fatalf("scheduled for %s, want %s", st.ScheduledFor, want)
	}

	// The publisher holds it until 08:00 without spending an attempt.
	h.stories.PublishDue(t.Context())
	if h.meta.instagramCalls() != 0 {
		t.Fatal("Instagram was called during quiet hours")
	}
}

// A queued freed story whose slot is less than an hour away by the time it
// would be published is skipped, not published.
func TestAFreedStoryIsSkippedWhenItsSlotIsUnderAnHourAway(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(2*time.Hour))
	h.now = h.now.Add(66 * time.Minute) // under the hour and its grace
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StorySkipped {
		t.Fatalf("status = %s, want skipped", st.State.Status)
	}
	if h.meta.instagramCalls() != 0 {
		t.Fatal("Instagram was called for a slot under an hour away")
	}
}

// --- Publishing -------------------------------------------------------------

// The happy path: the image is there, the quota is not full, the container is
// created with the image URL and FINISHED, and it is published.
func TestAStoryIsPublished(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	out := h.stories.PublishDue(t.Context())

	if st.State.Status != complexstore.StoryPublished || st.State.PublishedAt == nil || st.State.MediaID != "media-9" {
		t.Fatalf("state = %+v, want published with media-9", st.State)
	}
	if out.Published != 1 {
		t.Fatalf("outcome = %+v", out)
	}
	if got := withoutCacheBuster(t, h.meta.sentImageURL); got != st.ImageURL {
		t.Fatalf("container image_url = %q, want %q plus its cache buster", h.meta.sentImageURL, st.ImageURL)
	}
	h.assertNoToken(t)
}

// A container still processing is kept and checked by a later run, which
// publishes it without creating another.
func TestAContainerStillProcessingIsPublishedByALaterRun(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.meta.containerStatus = instagram.ContainerInProgress
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryPending || st.State.ContainerID != "container-1" || st.State.Attempts != 0 {
		t.Fatalf("after the first run: %+v, want pending with its container and no attempt spent", st.State)
	}

	h.meta.containerStatus = instagram.ContainerFinished
	h.now = h.now.Add(time.Minute)
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryPublished {
		t.Fatalf("after the second run: %+v, want published", st.State)
	}
	creates := 0
	for _, c := range h.meta.calls {
		if c == "POST /v27.0/1784/media" {
			creates++
		}
	}
	if creates != 1 {
		t.Fatalf("containers created = %d, want 1", creates)
	}
}

// The image route's 404 means nothing true to show: skipped, and Instagram is
// never asked.
func TestAStoryWhoseImageIsGoneIsSkippedWithoutCallingInstagram(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.imageStatus = http.StatusNotFound
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StorySkipped {
		t.Fatalf("status = %s, want skipped", st.State.Status)
	}
	if h.meta.instagramCalls() != 0 {
		t.Fatalf("Instagram received %v", h.meta.calls)
	}
}

// 9007 (media not ready) and 5xx are retried after 5m, 15m and 1h; the fourth
// failure fails the story.
func TestRetryableFailuresBackOffThenFail(t *testing.T) {
	for _, fail := range []graphFailure{{status: http.StatusBadRequest, code: instagram.CodeMediaNotReady}, {status: http.StatusInternalServerError, code: 1}} {
		h := newStoryHarness(t)
		h.meta.publishFail = &fail
		st := h.queueFreed(t, h.now.Add(40*time.Hour))
		for i, wait := range []time.Duration{5 * time.Minute, 15 * time.Minute, time.Hour} {
			h.stories.PublishDue(t.Context())
			if st.State.Status != complexstore.StoryPending || st.State.Attempts != i+1 || !st.State.NextAttemptAt.Equal(h.now.Add(wait)) {
				t.Fatalf("%+v attempt %d: %+v, want pending, next in %s", fail, i+1, st.State, wait)
			}
			h.now = st.State.NextAttemptAt
		}
		h.stories.PublishDue(t.Context())
		if st.State.Status != complexstore.StoryFailed || st.State.Attempts != 4 {
			t.Fatalf("%+v after the last attempt: %+v, want failed", fail, st.State)
		}
		h.assertNoToken(t)
	}
}

// Any other refusal fails the story at once.
func TestOtherRefusalsFailAtOnce(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.createFail = &graphFailure{status: http.StatusBadRequest, code: 100}
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryFailed || st.State.Attempts != 1 || st.State.Reason == "" {
		t.Fatalf("state = %+v, want failed with a reason", st.State)
	}
	if h.store.accounts[h.complex].NeedsReconnect {
		t.Fatal("a refusal that is not about the token flagged the connection")
	}
	h.assertNoToken(t)
}

// An invalid token (code 190) fails the story and flags the connection, so the
// owner is asked to connect again and nothing else is attempted.
func TestAnInvalidTokenFailsAndFlagsTheConnection(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.createFail = &graphFailure{status: http.StatusBadRequest, code: instagram.CodeInvalidToken}
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	other := h.queueSecondFreed(t, h.now.Add(4*time.Hour))
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryFailed {
		t.Fatalf("status = %s, want failed", st.State.Status)
	}
	if !h.store.accounts[h.complex].NeedsReconnect {
		t.Fatal("the connection was not flagged for reconnect")
	}
	if other.State.Status != complexstore.StorySkipped {
		t.Fatalf("the next story of the same complex = %s, want skipped once the connection is flagged", other.State.Status)
	}
	h.assertNoToken(t)
}

func (h *storyHarness) queueSecondFreed(t *testing.T, startsAt time.Time) *memStory {
	t.Helper()
	h.cancel(t, uuid.New(), startsAt)
	return h.store.stories[len(h.store.stories)-1]
}

// A full publishing quota waits an hour without spending an attempt or
// creating a container.
func TestAFullQuotaWaitsAnHourWithoutSpendingAnAttempt(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.quotaUsed = 100
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryPending || st.State.Attempts != 0 || !st.State.NextAttemptAt.Equal(h.now.Add(time.Hour)) {
		t.Fatalf("state = %+v, want pending, no attempt spent, next in an hour", st.State)
	}
	for _, c := range h.meta.calls {
		if c == "POST /v27.0/1784/media" {
			t.Fatal("a container was created with the quota full")
		}
	}
}

// --- Daily stories ----------------------------------------------------------

// A daily story is published only on its own day and while daily stories are
// on; nothing is queued in quiet hours.
func TestADailyStoryIsPublishedOnlyOnItsDay(t *testing.T) {
	h := newStoryHarness(t)
	queue := func() *memStory {
		_, _ = h.store.QueueStory(t.Context(), complexstore.NewStory{
			ComplexID: h.complex, Kind: complexstore.StoryKindDaily, DedupKey: "daily:2026-11-20",
			ImageURL:  h.meta.srv.URL + "/historias/c/club-padel/libres.jpg?fecha=2026-11-20",
			QueuedDay: timezone.Day(venueTime(0, 0)), ScheduledFor: venueTime(10, 0),
		})
		return h.store.only(t)
	}
	st := queue()
	h.now = venueTime(22, 59).AddDate(0, 0, 1) // the next day
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StorySkipped {
		t.Fatalf("a daily story published the next day: %+v", st.State)
	}

	h2 := newStoryHarness(t)
	h = h2
	st = queue()
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryPublished {
		t.Fatalf("today's daily story: %+v, want published", st.State)
	}

	h.now = venueTime(23, 0)
	if n := h.stories.QueueDailyStories(t.Context()); n != 0 {
		t.Fatalf("queued %d daily stories in quiet hours", n)
	}
}

// A complex whose sports do not fit one image gets the other stories queued by
// the first one, once: a retry of the first and the other parts add none.
func TestTheFirstDailyStoryQueuesTheOtherParts(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.imageParts = "3"
	h.meta.createFail = &graphFailure{status: http.StatusServiceUnavailable, code: 2}
	_, _ = h.store.QueueStory(t.Context(), complexstore.NewStory{
		ComplexID: h.complex, Kind: complexstore.StoryKindDaily, DedupKey: "daily:2026-11-20",
		ImageURL:  h.meta.srv.URL + "/historias/c/club-padel/libres.jpg?fecha=2026-11-20",
		QueuedDay: timezone.Day(venueTime(0, 0)), ScheduledFor: venueTime(10, 0),
	})
	h.stories.PublishDue(t.Context()) // the first part fails and will be retried
	h.now = h.now.Add(10 * time.Minute)
	h.stories.PublishDue(t.Context()) // every part runs

	var got []string
	for _, st := range h.store.stories {
		u, err := url.Parse(st.ImageURL)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, st.DedupKey+" fecha="+u.Query().Get("fecha")+" parte="+u.Query().Get("parte"))
	}
	want := []string{
		"daily:2026-11-20 fecha=2026-11-20 parte=",
		"daily:2026-11-20:2 fecha=2026-11-20 parte=2",
		"daily:2026-11-20:3 fecha=2026-11-20 parte=3",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("queued %q, want %q", got, want)
	}
}

// --- Never twice ------------------------------------------------------------

const (
	callCreate  = "POST /v27.0/1784/media"
	callPublish = "POST /v27.0/1784/media_publish"
)

// A retry whose container Meta already reports PUBLISHED is published: no
// second media_publish and no new container.
func TestARetryWhoseContainerIsAlreadyPublishedIsNotPublishedAgain(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	created := h.now.Add(-10 * time.Minute)
	st.State.Attempts, st.State.ContainerID, st.State.ContainerCreatedAt = 1, "container-1", &created
	h.meta.containerStatus = instagram.ContainerPublished

	h.stories.PublishDue(t.Context())

	if st.State.Status != complexstore.StoryPublished || st.State.PublishedAt == nil {
		t.Fatalf("state = %+v, want published", st.State)
	}
	if n, c := h.meta.count(callPublish), h.meta.count(callCreate); n != 0 || c != 0 {
		t.Fatalf("media_publish sent %d times and %d containers created, want none", n, c)
	}
}

// The container id is stored before media_publish, so a save that fails after
// Meta published leaves the next run a container it finds PUBLISHED: exactly
// one media_publish ever.
func TestAFailedSaveAfterPublishingDoesNotPublishAgain(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.meta.onPublish = func() {
		if st.State.ContainerID != "container-1" {
			t.Errorf("media_publish arrived before the container id was stored (stored %q)", st.State.ContainerID)
		}
	}
	h.store.failSaves = 1

	h.stories.PublishDue(t.Context())
	h.now = h.now.Add(time.Minute)
	h.stories.PublishDue(t.Context())

	if n := h.meta.count(callPublish); n != 1 {
		t.Fatalf("media_publish sent %d times, want 1", n)
	}
	if c := h.meta.count(callCreate); c != 1 {
		t.Fatalf("%d containers created, want 1", c)
	}
	if st.State.Status != complexstore.StoryPublished {
		t.Fatalf("state = %+v, want published", st.State)
	}
}

// A run cancelled while media_publish is in flight (SIGTERM, the job deadline)
// still stores the story's state with its container, so the next run finds it
// PUBLISHED instead of publishing it again.
func TestTheStateIsSavedWhenTheRunIsCancelled(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	ctx, cancel := context.WithCancel(t.Context())
	h.meta.onPublish = cancel

	h.stories.PublishDue(ctx)
	if st.State.Attempts != 1 || st.State.ContainerID != "container-1" {
		t.Fatalf("after the cancelled run: %+v, want the attempt and the container stored", st.State)
	}

	h.meta.onPublish = nil
	h.now = st.State.NextAttemptAt
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryPublished || h.meta.count(callPublish) != 1 {
		t.Fatalf("state %+v after %d media_publish, want published by exactly one", st.State, h.meta.count(callPublish))
	}
}

// A run with less time left than one story's worst case starts no story.
func TestARunWithoutTimeForAWholeStoryStartsNone(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()

	h.stories.PublishDue(ctx)

	if h.meta.instagramCalls() != 0 || st.State.Status != complexstore.StoryPending || st.State.Attempts != 0 {
		t.Fatalf("calls %v, state %+v: want nothing started and no attempt spent", h.meta.calls, st.State)
	}
}

// Throttling Meta answers as HTTP 400 (codes 4, 17, 32, 613, 80002, or any
// error marked is_transient) is retried with backoff, not failed at once.
func TestThrottlingAnsweredAs400IsRetried(t *testing.T) {
	for _, fail := range []graphFailure{
		{status: http.StatusBadRequest, code: 4}, {status: http.StatusBadRequest, code: 17},
		{status: http.StatusBadRequest, code: 32}, {status: http.StatusBadRequest, code: 613},
		{status: http.StatusBadRequest, code: 80002}, {status: http.StatusBadRequest, code: 1, transient: true},
	} {
		h := newStoryHarness(t)
		h.meta.createFail = &fail
		st := h.queueFreed(t, h.now.Add(3*time.Hour))
		h.stories.PublishDue(t.Context())
		if st.State.Status != complexstore.StoryPending || st.State.Attempts != 1 || !st.State.NextAttemptAt.Equal(h.now.Add(5*time.Minute)) {
			t.Errorf("%+v: state = %+v, want pending, retried in 5m", fail, st.State)
		}
		if h.store.accounts[h.complex].NeedsReconnect {
			t.Errorf("%+v flagged the connection", fail)
		}
	}
}

// A long reason made of multi-byte characters is cut on a character boundary:
// Postgres refuses invalid UTF-8, which would leave the story looping.
func TestALongMultiByteReasonIsStoredAsValidUTF8(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.message = strings.Repeat("ñ€", 400)
	h.meta.createFail = &graphFailure{status: http.StatusBadRequest, code: 100}
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StoryFailed {
		t.Fatalf("state = %+v, want failed", st.State)
	}
	if !utf8.ValidString(st.State.Reason) || len(st.State.Reason) > maxStoryReason || len(st.State.Reason) < maxStoryReason-4 {
		t.Fatalf("reason of %d bytes, valid UTF-8 %v", len(st.State.Reason), utf8.ValidString(st.State.Reason))
	}
}

// withoutCacheBuster is u without its v parameter.
func withoutCacheBuster(t *testing.T, u string) string {
	t.Helper()
	parsed, err := url.Parse(u)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Del("v")
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

// --- S8 fixes ---------------------------------------------------------------

// S8.2: a container kept from an earlier run is published only after the image
// is fetched again; a 404 then (the slot was taken meanwhile) skips the story
// with nothing_to_show and media_publish is never sent.
func TestAKeptContainerIsCheckedAgainBeforePublishing(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.meta.containerStatus = instagram.ContainerInProgress
	h.stories.PublishDue(t.Context())
	if st.State.ContainerID != "container-1" {
		t.Fatalf("after the first run: %+v, want the container kept", st.State)
	}

	h.meta.containerStatus = instagram.ContainerFinished
	h.meta.imageStatus = http.StatusNotFound
	h.now = h.now.Add(3 * time.Minute)
	h.stories.PublishDue(t.Context())

	if st.State.Status != complexstore.StorySkipped || st.State.Reason != "nothing_to_show" {
		t.Fatalf("state = %+v, want skipped with nothing_to_show", st.State)
	}
	if n := h.meta.count(callPublish); n != 0 {
		t.Fatalf("media_publish sent %d times for a slot that was taken again", n)
	}
	if n := len(h.meta.imageFetches); n != 2 {
		t.Fatalf("image fetched %d times, want 2 (create, then before publishing)", n)
	}
}

// S8.2: a container created on an earlier venue day is dropped: the story is
// skipped with day_passed and never published, even though its slot is still
// ahead.
func TestAContainerFromAnEarlierVenueDayIsDropped(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	created := venueTime(22, 58).AddDate(0, 0, -1)
	st.State.ContainerID, st.State.ContainerCreatedAt = "container-1", &created

	h.stories.PublishDue(t.Context())

	if st.State.Status != complexstore.StorySkipped || st.State.Reason != "day_passed" {
		t.Fatalf("state = %+v, want skipped with day_passed", st.State)
	}
	if n := h.meta.count(callPublish); n != 0 {
		t.Fatalf("media_publish sent %d times for yesterday's container", n)
	}
}

// S8.8: skipped stories carry a stable code the panel maps.
func TestSkippedStoriesCarryStableCodes(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(h *storyHarness, st *memStory)
		want    string
	}{
		{"turned off", func(h *storyHarness, _ *memStory) {
			s := h.store.settings[h.complex]
			s.FreedEnabled = false
			h.store.settings[h.complex] = s
		}, "disabled"},
		{"slot under an hour away", func(h *storyHarness, _ *memStory) { h.now = h.now.Add(2*time.Hour + 6*time.Minute) }, "too_close"},
		{"not connected", func(h *storyHarness, _ *memStory) { delete(h.store.accounts, h.complex) }, "account_unusable"},
		{"needs reconnect", func(h *storyHarness, _ *memStory) { h.store.accounts[h.complex].NeedsReconnect = true }, "account_unusable"},
		{"nothing to show", func(h *storyHarness, _ *memStory) { h.meta.imageStatus = http.StatusNotFound }, "nothing_to_show"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newStoryHarness(t)
			st := h.queueFreed(t, h.now.Add(3*time.Hour))
			tc.prepare(h, st)
			h.stories.PublishDue(t.Context())
			if st.State.Status != complexstore.StorySkipped || st.State.Reason != tc.want {
				t.Fatalf("state = %+v, want skipped with %q", st.State, tc.want)
			}
		})
	}

	// A daily story of a day that is over.
	h := newStoryHarness(t)
	_, _ = h.store.QueueStory(t.Context(), complexstore.NewStory{
		ComplexID: h.complex, Kind: complexstore.StoryKindDaily, DedupKey: "daily:2026-11-20",
		ImageURL:  h.meta.srv.URL + "/historias/c/club-padel/libres.jpg?fecha=2026-11-20",
		QueuedDay: timezone.Day(venueTime(0, 0)), ScheduledFor: venueTime(10, 0),
	})
	st := h.store.only(t)
	h.now = venueTime(12, 0).AddDate(0, 0, 1)
	h.stories.PublishDue(t.Context())
	if st.State.Status != complexstore.StorySkipped || st.State.Reason != "day_passed" {
		t.Fatalf("yesterday's daily story: %+v, want skipped with day_passed", st.State)
	}
}

// S8.9: the publisher's code 190 flags only the token that failed. An owner
// who reconnected while the story was in flight keeps the new connection.
func TestAnInvalidOldTokenDoesNotFlagAConnectionRenewedMeanwhile(t *testing.T) {
	h := newStoryHarness(t)
	h.meta.createFail = &graphFailure{status: http.StatusBadRequest, code: instagram.CodeInvalidToken}
	renewed := h.now.Add(60 * 24 * time.Hour)
	h.meta.onCreate = func() {
		h.store.mu.Lock()
		h.store.accounts[h.complex].ExpiresAt = renewed // the owner reconnected
		h.store.mu.Unlock()
	}
	st := h.queueFreed(t, h.now.Add(3*time.Hour))

	h.stories.PublishDue(t.Context())

	if st.State.Status != complexstore.StoryFailed {
		t.Fatalf("state = %+v, want failed", st.State)
	}
	if h.store.accounts[h.complex].NeedsReconnect {
		t.Fatal("the old token's 190 flagged the connection the owner just renewed")
	}
}

// S8.10: the image is fetched and sent to Instagram with the same URL, which
// carries a cache buster so neither gets a cached copy of an older image.
func TestTheImageIsCheckedAndSentWithTheSameFreshURL(t *testing.T) {
	h := newStoryHarness(t)
	st := h.queueFreed(t, h.now.Add(3*time.Hour))
	h.stories.PublishDue(t.Context())

	if st.State.Status != complexstore.StoryPublished {
		t.Fatalf("state = %+v, want published", st.State)
	}
	sent, err := url.Parse(h.meta.sentImageURL)
	if err != nil {
		t.Fatal(err)
	}
	if sent.Query().Get("v") == "" {
		t.Fatalf("container image_url %q has no cache buster", h.meta.sentImageURL)
	}
	if len(h.meta.imageFetches) != 1 || h.meta.imageFetches[0] != sent.RequestURI() {
		t.Fatalf("image fetched as %v, sent to Instagram as %s", h.meta.imageFetches, sent.RequestURI())
	}
}

// S8.5: turning the daily story on at or after today's daily_time starts it
// the next venue day; before the time, it starts today. (Which save stores
// the start, and the cron honouring it, are SQL: see the store's integration
// tests.)
func TestTurningTheDailyStoryOnAfterItsTimeStartsItTomorrow(t *testing.T) {
	for _, tc := range []struct {
		now       time.Time
		dailyTime string
		want      time.Time
	}{
		{venueTime(9, 59), "10:00", timezone.Day(venueTime(0, 0))},
		{venueTime(10, 0), "10:00", timezone.Day(venueTime(0, 0).AddDate(0, 0, 1))},
		{venueTime(15, 0), "10:00", timezone.Day(venueTime(0, 0).AddDate(0, 0, 1))},
		{venueTime(23, 30), "22:00", timezone.Day(venueTime(0, 0).AddDate(0, 0, 1))},
		{venueTime(0, 30), "08:00", timezone.Day(venueTime(0, 0))},
	} {
		h, store := newStoryRoutesHarness(t, true)
		h.ig.cfg.Now = func() time.Time { return tc.now }
		body := `{"daily_enabled":true,"daily_time":"` + tc.dailyTime + `","freed_enabled":false,"freed_daily_cap":5}`
		if w := storyRequest(t, h, http.MethodPut, body, "owner@vibe.test"); w.Code != http.StatusOK {
			t.Fatalf("PUT = %d %s", w.Code, w.Body.String())
		}
		if !store.dailyStartsOn.Equal(tc.want) {
			t.Errorf("turned on at %s with daily_time %s: starts on %s, want %s",
				tc.now.Format("15:04"), tc.dailyTime, store.dailyStartsOn.Format("2006-01-02"), tc.want.Format("2006-01-02"))
		}
	}
}

// Courts of one sport freed for the same day, hour and length announce one
// story: none while it waits, nor for three hours after it went out.
func TestFreedSlotsAlikeAreOneStory(t *testing.T) {
	starts := venueTime(18, 30)
	cases := []struct {
		name    string
		sport   string
		starts  time.Time
		length  time.Duration
		settled func(h *storyHarness, st *memStory)
		want    int
	}{
		{"another court, first pending", "padel", starts, 90 * time.Minute, nil, 1},
		{"another sport", "tenis", starts, 90 * time.Minute, nil, 2},
		{"another day", "padel", starts.AddDate(0, 0, 1), 90 * time.Minute, nil, 2},
		{"another hour", "padel", starts.Add(time.Hour), 90 * time.Minute, nil, 2},
		{"another duration", "padel", starts, 60 * time.Minute, nil, 2},
		{"published under 3 hours ago", "padel", starts, 90 * time.Minute, publishedAgo(3*time.Hour - time.Minute), 1},
		{"published over 3 hours ago", "padel", starts, 90 * time.Minute, publishedAgo(3*time.Hour + time.Minute), 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newStoryHarness(t)
			h.cancel(t, uuid.New(), starts)
			if tc.settled != nil {
				tc.settled(h, h.store.only(t))
			}
			h.cancelSlot(t, uuid.New(), tc.sport, tc.starts, tc.length)
			if got := len(h.store.stories); got != tc.want {
				t.Fatalf("stories = %d, want %d", got, tc.want)
			}
		})
	}
}

func publishedAgo(d time.Duration) func(*storyHarness, *memStory) {
	return func(h *storyHarness, st *memStory) {
		published := h.now.Add(-d)
		st.State.Status, st.State.PublishedAt = complexstore.StoryPublished, &published
	}
}

// A duration that another one starts with (60 and 600 minutes) is a different
// slot.
func TestAFreedSlotIsNotMatchedByTheStartOfItsDuration(t *testing.T) {
	h := newStoryHarness(t)
	starts := venueTime(18, 0)
	h.cancelSlot(t, uuid.New(), "futbol", starts, 600*time.Minute)
	h.cancelSlot(t, uuid.New(), "futbol", starts, 60*time.Minute)
	if got := len(h.store.stories); got != 2 {
		t.Fatalf("stories = %d, want 2", got)
	}
}

// Without the court's sport (it could not be read) the court stands for it, so
// courts of different sports are never merged.
func TestAFreedSlotWithoutItsSportIsKeyedByCourt(t *testing.T) {
	h := newStoryHarness(t)
	court := uuid.New()
	starts := venueTime(18, 30)
	h.cancelSlot(t, court, "", starts, 90*time.Minute)
	h.cancelSlot(t, court, "", starts, 90*time.Minute)
	h.cancelSlot(t, uuid.New(), "", starts, 90*time.Minute)
	if got := len(h.store.stories); got != 2 {
		t.Fatalf("stories = %d, want 2", got)
	}
}

// Without MercadoPago the public page books nothing, so neither kind of story
// goes out; a story the owner turned off still says so.
func TestStoriesAreSkippedWhileTheComplexCannotTakeBookings(t *testing.T) {
	for _, kind := range []string{complexstore.StoryKindDaily, complexstore.StoryKindFreed} {
		for _, tc := range []struct {
			enabled bool
			want    string
		}{{true, "bookings_offline"}, {false, "disabled"}} {
			h := newStoryHarness(t)
			h.store.accounts[h.complex].MPConnected = false
			h.store.settings[h.complex] = complexstore.StorySettings{DailyEnabled: true, DailyTime: "10:00", FreedEnabled: true, FreedDailyCap: 5}
			starts := h.now.Add(3 * time.Hour)
			if _, err := h.store.QueueStory(t.Context(), complexstore.NewStory{
				ComplexID: h.complex, Kind: kind, DedupKey: "k", ImageURL: h.meta.srv.URL + "/historias/c/x/libres.jpg",
				QueuedDay: timezone.Day(venueTime(0, 0)), SlotStartsAt: &starts, ScheduledFor: h.now,
			}); err != nil {
				t.Fatal(err)
			}
			h.store.settings[h.complex] = complexstore.StorySettings{DailyEnabled: tc.enabled, FreedEnabled: tc.enabled, DailyTime: "10:00"}
			h.stories.PublishDue(t.Context())
			st := h.store.only(t)
			if st.State.Status != complexstore.StorySkipped || st.State.Reason != tc.want {
				t.Errorf("%s enabled=%v: %s %q, want skipped %q", kind, tc.enabled, st.State.Status, st.State.Reason, tc.want)
			}
			if h.meta.instagramCalls() != 0 {
				t.Errorf("%s: Instagram was called", kind)
			}
		}
	}
}

// A run with failed stories logs one error, with how many failed and one
// reason without the token; a run with none logs no error.
func TestARunWithFailedStoriesLogsOneError(t *testing.T) {
	h := newStoryHarness(t)
	h.cancel(t, uuid.New(), h.now.Add(3*time.Hour))
	h.cancel(t, uuid.New(), h.now.Add(4*time.Hour))
	h.stories.PublishDue(t.Context())
	if strings.Contains(h.logs.String(), "level=ERROR") {
		t.Fatalf("a run with no failures logged an error:\n%s", h.logs.String())
	}

	h.meta.createFail = &graphFailure{status: http.StatusBadRequest, code: 100}
	h.meta.containerStatus = instagram.ContainerFinished
	h.cancel(t, uuid.New(), h.now.Add(5*time.Hour))
	h.cancel(t, uuid.New(), h.now.Add(6*time.Hour))
	h.logs.Reset()
	if out := h.stories.PublishDue(t.Context()); out.Failed != 2 {
		t.Fatalf("outcome = %+v, want 2 failed", out)
	}
	var lines []string
	for line := range strings.SplitSeq(h.logs.String(), "\n") {
		if strings.Contains(line, "level=ERROR") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("%d error lines, want 1:\n%s", len(lines), h.logs.String())
	}
	for _, want := range []string{`msg="instagram stories: a run had failed stories"`, "failed=2", "refused for [redacted]"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("error line lacks %q: %s", want, lines[0])
		}
	}
	h.assertNoToken(t)
}

// A slot freed at night counts against the cap of the venue day its story goes
// out.
func TestAFreedStoryCountsOnTheDayItIsPublished(t *testing.T) {
	for _, tc := range []struct {
		name string
		now  time.Time
		want int
	}{
		{"by day", venueTime(12, 0), 20},
		{"before midnight", venueTime(23, 30), 21},
		{"early morning", venueTime(3, 0), 20},
	} {
		h := newStoryHarness(t)
		h.now = tc.now
		h.cancel(t, uuid.New(), tc.now.Add(12*time.Hour))
		if got := h.store.only(t).QueuedDay.Day(); got != tc.want {
			t.Errorf("%s: queued on day %d, want %d", tc.name, got, tc.want)
		}
	}
}

// A 9:00 slot freed in the night goes out at 08:00 or a few minutes later; past
// five minutes it is too close. Queueing still asks for the full hour.
func TestAFreedStoryHasFiveMinutesOfGrace(t *testing.T) {
	for _, tc := range []struct {
		publish time.Time
		want    string
	}{
		{venueTime(8, 5), complexstore.StoryPublished},
		{venueTime(8, 6), complexstore.StorySkipped},
	} {
		h := newStoryHarness(t)
		h.now = venueTime(3, 0)
		st := h.queueFreed(t, venueTime(9, 0))
		h.now = tc.publish
		h.stories.PublishDue(t.Context())
		if st.State.Status != tc.want {
			t.Errorf("published at %s: %s %q, want %s", tc.publish.Format("15:04"), st.State.Status, st.State.Reason, tc.want)
		}
	}
}
