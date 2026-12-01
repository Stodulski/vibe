package mailer

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const (
	engagementCTA   = "https://app.vibe.test/dashboard"
	engagementOptIn = "https://vibe.test/baja?token=tok"
	engagementPage  = "https://vibe.test/c/padel-norte"
)

func TestShareLinkNudgeShowsThePublicLinkTwiceAndTheCopyIsInTone(t *testing.T) {
	r := New(Config{}).RenderShareLinkNudge("Ana", "Padel Norte", engagementPage, engagementCTA, engagementOptIn)

	if got := strings.Count(r.HTML, engagementPage); got < 3 {
		t.Errorf("the public link appears %d times, want it as a link, its text and inside the paste text", got)
	}
	if !strings.Contains(r.HTML, "Reservá tu cancha en Padel Norte cuando quieras: "+engagementPage) {
		t.Error("the ready-to-paste text is missing or does not carry the complex and its link")
	}
	if !strings.Contains(r.HTML, `href="`+engagementPage+`"`) || !strings.Contains(r.HTML, "Ver mi página") || !strings.Contains(r.HTML, engagementOptIn) {
		t.Error("the panel button or the opt-out link is missing")
	}
	if !strings.Contains(r.HTML, "Hola Ana.") {
		t.Error("the greeting is missing")
	}
	for _, s := range []string{r.Subject, r.Preheader} {
		if strings.ContainsAny(s, "!¡—") {
			t.Errorf("%q has an exclamation mark or an em dash", s)
		}
	}
	if strings.ContainsAny(r.HTML, "—") {
		t.Error("the body has an em dash")
	}
}

func TestShareLinkNudgeEscapesNamesAndTheLink(t *testing.T) {
	r := New(Config{}).RenderShareLinkNudge("<b>Ana</b>", `A&B <script>`, `https://vibe.test/c/a"b`, engagementCTA, engagementOptIn)

	if strings.Contains(r.HTML, "<script>") || strings.Contains(r.HTML, "<b>Ana</b>") {
		t.Fatal("a name reached the HTML unescaped")
	}
	if !strings.Contains(r.HTML, "A&amp;B &lt;script&gt;") {
		t.Error("the complex name was not escaped in the body")
	}
	if strings.Contains(r.HTML, `c/a"b`) {
		t.Error("a quote in the link broke out of its attribute or text")
	}
}

func TestShareLinkNudgeWithoutANamesDropsThePhraseInsteadOfLeavingAGap(t *testing.T) {
	r := New(Config{}).RenderShareLinkNudge("", "  ", engagementPage, engagementCTA, engagementOptIn)

	if !strings.Contains(r.HTML, "Hola. Tu complejo ya carga") {
		t.Error("the greeting or the venue fallback is wrong")
	}
	if !strings.Contains(r.HTML, "Reservá tu cancha cuando quieras: "+engagementPage) {
		t.Error("the paste text must not say \"en \" with nothing after it")
	}
}

func TestWeeklySummaryShowsCountMoneyAndCappedFreeHours(t *testing.T) {
	s := WeeklySummary{
		FirstName: "Ana", ComplexName: "Padel Norte", Bookings: 12, Collected: "$450.000",
		FreeToday: []CourtFreeSlots{
			{Court: "Cancha 1", Starts: []string{"08:00", "08:30", "09:00", "13:00", "16:00", "18:00", "18:30"}},
			{Court: "Cancha 2 & 3", Starts: []string{"10:00"}},
			{Court: "Llena", Starts: nil},
			{Court: "Cancha 4", Starts: []string{"11:00"}},
			{Court: "Cancha 5", Starts: []string{"12:00"}},
			{Court: "Cancha 6", Starts: []string{"13:00"}},
			{Court: "Cancha 7", Starts: []string{"14:00"}},
		},
	}
	r := New(Config{}).RenderWeeklySummary(s, "https://app.vibe.test/bookings", engagementOptIn)

	if r.Subject != "Tu semana en Vibe: 12 reservas" {
		t.Errorf("subject = %q", r.Subject)
	}
	for _, want := range []string{
		"Reservas: <strong>12</strong>", "Cobrado: <strong>$450.000</strong>",
		"Cancha 1: de 08:00 a 10:30 y de 13:00 a 14:30 y de 16:00 a 17:30<", "Cancha 2 &amp; 3: de 10:00 a 11:30<", "Cancha 5: de 12:00 a 13:30<",
		"y 2 canchas más",
	} {
		if !strings.Contains(r.HTML, want) {
			t.Errorf("the email lacks %q", want)
		}
	}
	for _, unwanted := range []string{"de 18:00", "Llena", "Cancha 6", "Cancha 7"} {
		if strings.Contains(r.HTML, unwanted) {
			t.Errorf("the email shows %q, which the caps or the empty court rule leave out", unwanted)
		}
	}
	if strings.ContainsAny(r.Subject+r.Preheader, "!¡—") || strings.ContainsAny(r.HTML, "—") {
		t.Error("the copy has an exclamation mark or an em dash")
	}
}

func TestWeeklySummaryOmitsMoneyAndFreeHoursWhenThereAreNone(t *testing.T) {
	r := New(Config{}).RenderWeeklySummary(WeeklySummary{FirstName: "", ComplexName: "Padel Norte", Bookings: 1}, "https://app.vibe.test/bookings", engagementOptIn)

	if r.Subject != "Tu semana en Vibe: 1 reserva" || !strings.Contains(r.HTML, "Reservas: <strong>1</strong>") {
		t.Errorf("singular booking not handled: %q", r.Subject)
	}
	if strings.Contains(r.HTML, "Cobrado") || strings.Contains(r.HTML, "Horarios libres") {
		t.Error("a line with nothing to say was rendered")
	}
	if !strings.Contains(r.HTML, "Hola. Así le fue a Padel Norte") {
		t.Error("the greeting without a name is wrong")
	}
}

func TestWeeklySummaryEscapesNames(t *testing.T) {
	r := New(Config{}).RenderWeeklySummary(WeeklySummary{
		FirstName: "<i>Ana</i>", ComplexName: "A&B", Bookings: 2, Collected: "$1",
		FreeToday: []CourtFreeSlots{{Court: "<b>C</b>", Starts: []string{"10:00"}}},
	}, "https://app.vibe.test/bookings", engagementOptIn)
	if strings.Contains(r.HTML, "<i>Ana</i>") || strings.Contains(r.HTML, "<b>C</b>") || !strings.Contains(r.HTML, "A&amp;B") {
		t.Fatal("a name reached the HTML unescaped")
	}
}

// Both emails go out as lifecycle mail: the one-click headers and the reply-to
// address a nudge carries.
func TestEngagementEmailsSendWithTheUnsubscribeHeaders(t *testing.T) {
	var bodies []map[string]any
	brevo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var got map[string]any
		_ = json.Unmarshal(raw, &got)
		bodies = append(bodies, got)
		w.WriteHeader(http.StatusCreated)
	}))
	defer brevo.Close()
	m := New(Config{BrevoAPIKey: "k", Sender: "Vibe <noreply@vibe.com.ar>"})
	m.apiURL = brevo.URL
	ctx := context.Background()

	if err := m.SendShareLinkNudge(ctx, "ana@example.com", "Ana", "Padel Norte", engagementPage, engagementCTA, nudgeUnsub, engagementOptIn); err != nil {
		t.Fatalf("SendShareLinkNudge: %v", err)
	}
	if err := m.SendWeeklySummary(ctx, "ana@example.com", WeeklySummary{Bookings: 3}, engagementCTA, nudgeUnsub, engagementOptIn); err != nil {
		t.Fatalf("SendWeeklySummary: %v", err)
	}
	if len(bodies) != 2 {
		t.Fatalf("sent %d messages, want 2", len(bodies))
	}
	for _, b := range bodies {
		headers, _ := b["headers"].(map[string]any)
		if headers["List-Unsubscribe-Post"] != "List-Unsubscribe=One-Click" || !strings.Contains(headers["List-Unsubscribe"].(string), nudgeUnsub) {
			t.Errorf("headers = %v, want the one-click unsubscribe", headers)
		}
		if reply, _ := b["replyTo"].(map[string]any); reply["email"] != supportEmail {
			t.Errorf("replyTo = %v, want %s", b["replyTo"], supportEmail)
		}
	}
}

// share_link is not a plain-copy kind: asking SendLifecycleNudge for it is a bug.
func TestShareLinkIsNotAPlainCopyKind(t *testing.T) {
	err := New(Config{}).SendLifecycleNudge(context.Background(), "a@b.test", "share_link", "Ana", "X", nudgeCTA, nudgeUnsub, nudgeOptIn)
	if !isPermanent(err) {
		t.Fatalf("err = %v, want a permanent error so the queue does not retry a mis-routed task", err)
	}
}

func TestFreeWindowsMergesOverlappingStartsAndCrossesMidnight(t *testing.T) {
	cases := []struct {
		name   string
		starts []string
		want   []string
	}{
		{"one start", []string{"10:00"}, []string{"de 10:00 a 11:30"}},
		{"30-minute steps make one span", []string{"08:00", "08:30", "09:00", "09:30"}, []string{"de 08:00 a 11:00"}},
		{"a start right when the last booking ends joins it", []string{"18:00", "19:30"}, []string{"de 18:00 a 21:00"}},
		{"a gap splits the span", []string{"13:00", "13:30", "23:00"}, []string{"de 13:00 a 15:00", "de 23:00 a 00:30"}},
		{"past midnight continues the night", []string{"23:00", "23:30", "00:00", "00:30"}, []string{"de 23:00 a 02:00"}},
		{"garbage is skipped", []string{"x", "25:00", "10:00"}, []string{"de 10:00 a 11:30"}},
		{"nothing free", nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := freeWindows(c.starts, 90); !slices.Equal(got, c.want) {
				t.Errorf("freeWindows(%v) = %v, want %v", c.starts, got, c.want)
			}
		})
	}
}
