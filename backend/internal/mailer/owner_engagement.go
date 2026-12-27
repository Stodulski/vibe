package mailer

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/stodulski/vibe-server/internal/slots"
)

// The owner engagement emails: the one-off "compartí tu link" nudge and the
// weekly summary. Both are lifecycle mail, so both carry the signed one-click
// unsubscribe, the /baja link and the reply-to address the nudges use, and both
// are rendered by a method that sends nothing, which is what the preview command
// (cmd/emailpreview) calls.

// Rendered is one finished email, before any transport touches it.
type Rendered struct {
	Subject   string
	Preheader string
	HTML      string
}

// The weekly summary's caps. An owner reads this at 9 in the morning: three
// free windows a court, four courts, and a count of what was left out.
const (
	weeklyMaxCourts  = 4
	weeklyMaxWindows = 3
)

// Colors the two engagement emails add to the shared palette.
const (
	emailMuted     = "#5f6368"
	emailCardBg    = "#f2fbf5"
	emailCardLine  = "#cdeed8"
	emailBusyCell  = "#e4e6e8"
	emailPanelLine = "#e6e6e6"
)

// CourtFreeSlots is one court's free start times for the day, in the order they
// happen ("18:00"). Open and Close, when known, are the first start and the end
// of the last slot the court offers that day, booked or not; the summary's bar
// spans them. Without them the bar spans the free time alone.
type CourtFreeSlots struct {
	Court  string   `json:"court"`
	Starts []string `json:"starts"`
	Open   string   `json:"open,omitempty"`
	Close  string   `json:"close,omitempty"`
}

// WeeklySummary is what one owner's Monday email says.
type WeeklySummary struct {
	FirstName   string `json:"first_name"`
	ComplexName string `json:"complex_name"`
	// WeekStart and WeekEnd are the summarized Monday and Sunday ("2006-01-02").
	// The heading names them when both parse.
	WeekStart string `json:"week_start,omitempty"`
	WeekEnd   string `json:"week_end,omitempty"`
	// Bookings is the week's booking count, always at least one.
	Bookings int `json:"bookings"`
	// Collected is the week's money already formatted as pesos ("$450.000"); empty
	// when nothing was collected, and its card is then left out.
	Collected string `json:"collected"`
	// FreeToday is each court's free start times for the day the email goes out.
	FreeToday []CourtFreeSlots `json:"free_today"`
	// PublicURL is the complex's booking page, offered at the end to fill the
	// free time. Empty leaves the line out.
	PublicURL string `json:"public_url,omitempty"`
}

// nudgeFooter is the opt-out line every lifecycle email ends with.
func nudgeFooter(optOutURL string) string {
	return p("Máximo, de Vibe", 16, 24) +
		p("Para no recibir más estos mails: "+link(optOutURL, "darse de baja")+".", 13, 0)
}

// RenderShareLinkNudge builds the "compartí tu link" email. publicURL is the
// complex's page on the storefront, and also the button's target: an email cannot
// copy anything, so the button opens the page the owner is asked to share. ctaURL
// is kept for the caller's signature and unused here.
func (m *Mailer) RenderShareLinkNudge(firstName, complexName, publicURL, ctaURL, optOutURL string) Rendered {
	hi := nudgeGreeting(displayName(firstName))
	venue := html.EscapeString(displayName(complexName))
	if venue == "" {
		venue = "tu complejo"
	}

	const subject = "Compartir el link de reservas"
	const preheader = "Los clientes reservan solos desde tu página de Vibe."

	content := heading("Tu página de reservas ya está lista") +
		p(hi+" "+sentenceStart(venue)+" ya carga sus turnos en Vibe. Ahora falta que los clientes reserven solos, a cualquier hora.", 16, 20) +
		pageCard(venue, publicURL) +
		button(publicURL, "Ver mi página") +
		sectionTitle("Dónde compartirla") +
		channelRow("Instagram", "Ponerla en la bio y subirla a una historia con el sticker de link.") +
		channelRow("WhatsApp", "Mandarla cuando te piden turno, y dejarla en el estado y en el perfil.") +
		channelRow("Google Maps", "Cargarla como sitio web del perfil de Google, así aparece al buscarte.") +
		fallback(publicURL) +
		nudgeFooter(optOutURL)

	return Rendered{Subject: subject, Preheader: preheader, HTML: m.wrap(subject, preheader, content)}
}

// heading is the email's headline, in the shared ink.
func heading(text string) string {
	return fmt.Sprintf(`<h1 style="margin:0 0 12px;font-family:%s;font-size:24px;line-height:1.25;color:%s;font-weight:700;">%s</h1>`,
		emailFont, emailInk, text)
}

// sectionTitle opens a section of the email. text is this file's own copy.
func sectionTitle(text string) string {
	return fmt.Sprintf(`<p style="margin:8px 0 12px;font-family:%s;font-size:17px;line-height:1.3;color:%s;font-weight:700;">%s</p>`,
		emailFont, emailInk, text)
}

// pageCard frames the complex's link the way a visitor meets it: the venue's
// name over its address on Vibe. venue is already escaped.
func pageCard(venue, publicURL string) string {
	return fmt.Sprintf(`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 16px;"><tr>`+
		`<td bgcolor="%s" style="background-color:%s;border:1px solid %s;border-radius:12px;padding:20px;">`+
		`<p style="margin:0 0 4px;font-family:%s;font-size:18px;line-height:1.3;font-weight:700;color:%s;">%s</p>`+
		`<p style="margin:0 0 10px;font-family:%s;font-size:16px;line-height:1.4;">%s</p>`+
		`<p style="margin:0;font-family:%s;font-size:14px;line-height:1.5;color:%s;">Los clientes ven las canchas y los horarios libres, y reservan desde el celular.</p>`+
		`</td></tr></table>`,
		emailCardBg, emailCardBg, emailCardLine,
		emailFont, emailInk, sentenceStart(venue),
		emailFont, link(publicURL, html.EscapeString(strings.TrimPrefix(strings.TrimPrefix(publicURL, "https://"), "http://"))),
		emailFont, emailMuted)
}

// channelRow is one place to share the link: the channel in bold, then how.
func channelRow(channel, how string) string {
	return fmt.Sprintf(`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 10px;"><tr>`+
		`<td width="4" bgcolor="%s" style="background-color:%s;width:4px;font-size:0;line-height:0;">&nbsp;</td>`+
		`<td style="padding:2px 0 2px 12px;font-family:%s;font-size:15px;line-height:1.5;color:%s;"><strong>%s</strong><br>%s</td>`+
		`</tr></table>`,
		emailAccent, emailAccent, emailFont, emailInk, channel, how)
}

// SendShareLinkNudge emails the "compartí tu link" nudge. See RenderShareLinkNudge.
func (m *Mailer) SendShareLinkNudge(ctx context.Context, to, firstName, complexName, publicURL, ctaURL, unsubscribeURL, optOutURL string) error {
	r := m.RenderShareLinkNudge(firstName, complexName, publicURL, ctaURL, optOutURL)
	return m.sendWith(ctx, to, r.Subject, r.HTML, outbound{headers: listHeaders(unsubscribeURL), replyTo: supportEmail})
}

// RenderWeeklySummary builds the Monday summary. ctaURL is the panel.
func (m *Mailer) RenderWeeklySummary(s WeeklySummary, ctaURL, optOutURL string) Rendered {
	hi := nudgeGreeting(displayName(s.FirstName))
	venue := html.EscapeString(displayName(s.ComplexName))
	if venue == "" {
		venue = "tu complejo"
	}

	subject := "Tu semana en Vibe: " + bookingsPhrase(s.Bookings)
	preheader := "Lo que pasó en tu complejo y los horarios libres de hoy."

	head := heading("Así le fue a " + venue)
	if span := weekSpan(s.WeekStart, s.WeekEnd); span != "" {
		head = fmt.Sprintf(`<p style="margin:0 0 6px;font-family:%s;font-size:14px;line-height:1.4;color:%s;">Semana del %s</p>`,
			emailFont, emailMuted, span) + head
	}

	content := head +
		p(hi+" Este es el resumen de tu semana en Vibe.", 16, 20) +
		statCards(s.Bookings, s.Collected) +
		freeTodayBlock(s.FreeToday, s.PublicURL) +
		button(ctaURL, "Abrir mi turnero") +
		fallback(ctaURL) +
		nudgeFooter(optOutURL)

	return Rendered{Subject: subject, Preheader: preheader, HTML: m.wrap(subject, preheader, content)}
}

// SendWeeklySummary emails the Monday summary. See RenderWeeklySummary.
func (m *Mailer) SendWeeklySummary(ctx context.Context, to string, s WeeklySummary, ctaURL, unsubscribeURL, optOutURL string) error {
	r := m.RenderWeeklySummary(s, ctaURL, optOutURL)
	return m.sendWith(ctx, to, r.Subject, r.HTML, outbound{headers: listHeaders(unsubscribeURL), replyTo: supportEmail})
}

// statCards shows the week's two numbers side by side, big. Without money
// collected the bookings card takes the whole row.
func statCards(bookings int, collected string) string {
	label := "reservas jugadas"
	if bookings == 1 {
		label = "reserva jugada"
	}
	cards := statCard(strconv.Itoa(bookings), label)
	if collected != "" {
		cards += `<td width="12" style="width:12px;font-size:0;line-height:0;">&nbsp;</td>` +
			statCard(html.EscapeString(collected), "cobrado en Vibe")
	}
	return `<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 24px;"><tr>` +
		cards + `</tr></table>`
}

func statCard(value, label string) string {
	return fmt.Sprintf(`<td valign="top" bgcolor="%s" style="background-color:%s;border:1px solid %s;border-radius:12px;padding:18px 16px;">`+
		`<p style="margin:0;font-family:%s;font-size:30px;line-height:1.1;font-weight:700;color:%s;">%s</p>`+
		`<p style="margin:6px 0 0;font-family:%s;font-size:14px;line-height:1.3;color:%s;">%s</p></td>`,
		emailCardBg, emailCardBg, emailCardLine, emailFont, emailAccentInk, value, emailFont, emailMuted, label)
}

// bookingsPhrase is "1 reserva" or "12 reservas".
func bookingsPhrase(n int) string {
	if n == 1 {
		return "1 reserva"
	}
	return fmt.Sprintf("%d reservas", n)
}

// span is a stretch of the day in minutes from midnight; a venue open past
// midnight runs past 1440.
type span struct{ from, to int }

// freeTodayBlock shows each court's free time today: a bar over the court's
// hours, green where it is free, and the windows in words under it. A court with
// nothing free is left out, and the whole block is when no court has anything.
func freeTodayBlock(courts []CourtFreeSlots, publicURL string) string {
	type row struct {
		court   string
		windows []span
		day     span
	}
	var rows []row
	for _, c := range courts {
		w := freeSpans(c.Starts, slots.DefaultDuration)
		if len(w) == 0 {
			continue
		}
		day := span{w[0].from, w[len(w)-1].to}
		if o, ok := clockMinutes(c.Open); ok {
			cl, okc := clockMinutes(c.Close)
			if okc && cl <= o {
				cl += 24 * 60
			}
			if okc && o <= day.from && cl >= day.to {
				day = span{o, cl}
			}
		}
		rows = append(rows, row{court: c.Court, windows: w, day: day})
	}
	if len(rows) == 0 {
		return ""
	}

	out := sectionTitle("Horarios libres hoy")
	for i, r := range rows {
		if i == weeklyMaxCourts {
			out += p(fmt.Sprintf("Y %s más con horarios libres.", courtsPhrase(len(rows)-weeklyMaxCourts)), 15, 12)
			break
		}
		shown := r.windows
		if len(shown) > weeklyMaxWindows {
			shown = shown[:weeklyMaxWindows]
		}
		words := make([]string, len(shown))
		for j, w := range shown {
			words[j] = "de " + clock(w.from) + " a " + clock(w.to)
		}
		out += courtBar(html.EscapeString(displayName(r.court)), r.day, r.windows, strings.Join(words, " y "))
	}
	out += fmt.Sprintf(`<p style="margin:4px 0 20px;font-family:%s;font-size:13px;line-height:1.4;color:%s;">`+
		`<span style="color:%s;">&#9632;</span> Libre &nbsp; <span style="color:%s;">&#9632;</span> Ocupado</p>`,
		emailFont, emailMuted, emailAccent, emailBusyCell)
	if publicURL != "" {
		out += p("Para llenarlos, conviene compartir el link de reservas: "+
			link(publicURL, html.EscapeString(strings.TrimPrefix(strings.TrimPrefix(publicURL, "https://"), "http://"))), 15, 16)
	}
	return out
}

// courtBar is one court: its name and free windows in words, over a bar of
// half-hour cells across its day.
func courtBar(court string, day span, free []span, words string) string {
	var cells strings.Builder
	n := (day.to - day.from) / 30
	if n < 1 {
		n = 1
	}
	width := 100.0 / float64(n)
	for k := 0; k < n; k++ {
		at := day.from + k*30
		color := emailBusyCell
		for _, f := range free {
			if at >= f.from && at+30 <= f.to {
				color = emailAccent
				break
			}
		}
		fmt.Fprintf(&cells, `<td width="%.2f%%" bgcolor="%s" style="background-color:%s;height:10px;font-size:0;line-height:0;">&nbsp;</td>`,
			width, color, color)
	}
	return fmt.Sprintf(`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 14px;">`+
		`<tr><td style="padding:0 0 6px;font-family:%s;font-size:15px;line-height:1.4;color:%s;"><strong>%s</strong>: %s</td></tr>`+
		`<tr><td><table role="presentation" width="100%%" cellpadding="0" cellspacing="1" border="0" style="border-collapse:separate;"><tr>%s</tr></table></td></tr>`+
		`<tr><td style="padding:4px 0 0;font-family:%s;font-size:12px;line-height:1;color:%s;">`+
		`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0"><tr>`+
		`<td align="left" style="font-family:%s;font-size:12px;color:%s;">%s</td><td align="right" style="font-family:%s;font-size:12px;color:%s;">%s</td>`+
		`</tr></table></td></tr></table>`,
		emailFont, emailInk, court, words, cells.String(),
		emailFont, emailMuted, emailFont, emailMuted, clock(day.from), emailFont, emailMuted, clock(day.to))
}

// freeWindows is freeSpans in words: "de 18:00 a 21:00".
func freeWindows(starts []string, minutes int) []string {
	var out []string
	for _, w := range freeSpans(starts, minutes) {
		out = append(out, "de "+clock(w.from)+" a "+clock(w.to))
	}
	return out
}

// freeSpans merges free start times ("HH:MM", in trading order) into the spans
// a court is free: a start that begins before the previous booking would end
// continues the same span, which ends one booking length after its last start. A
// venue open past midnight lists 00:30 after 23:30; a start earlier on the clock
// than the one before it is read as the next day. Unparseable starts are skipped.
func freeSpans(starts []string, minutes int) []span {
	var out []span
	from, last, prev := -1, -1, -1
	for _, st := range starts {
		m, ok := clockMinutes(st)
		if !ok {
			continue
		}
		for prev >= 0 && m < prev {
			m += 24 * 60
		}
		prev = m
		if from >= 0 && m <= last+minutes {
			last = m
			continue
		}
		if from >= 0 {
			out = append(out, span{from, last + minutes})
		}
		from, last = m, m
	}
	if from >= 0 {
		out = append(out, span{from, last + minutes})
	}
	return out
}

func clockMinutes(s string) (int, bool) {
	h, mm, ok := strings.Cut(strings.TrimSpace(s), ":")
	if !ok {
		return 0, false
	}
	hi, err1 := strconv.Atoi(h)
	mi, err2 := strconv.Atoi(mm)
	if err1 != nil || err2 != nil || hi < 0 || hi > 23 || mi < 0 || mi > 59 {
		return 0, false
	}
	return hi*60 + mi, true
}

func clock(m int) string {
	m %= 24 * 60
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func courtsPhrase(n int) string {
	if n == 1 {
		return "1 cancha"
	}
	return fmt.Sprintf("%d canchas", n)
}

var monthsES = [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio",
	"agosto", "septiembre", "octubre", "noviembre", "diciembre"}

// weekSpan is "23 al 29 de noviembre", or "29 de diciembre al 4 de enero" across
// a month. Empty when either date does not parse.
func weekSpan(start, end string) string {
	a, err1 := time.Parse(time.DateOnly, start)
	b, err2 := time.Parse(time.DateOnly, end)
	if err1 != nil || err2 != nil {
		return ""
	}
	if a.Month() == b.Month() {
		return fmt.Sprintf("%d al %d de %s", a.Day(), b.Day(), monthsES[b.Month()-1])
	}
	return fmt.Sprintf("%d de %s al %d de %s", a.Day(), monthsES[a.Month()-1], b.Day(), monthsES[b.Month()-1])
}

// displayName softens a name typed in capitals ("JOTA F5", "JUAN JOSE") into
// "Jota F5", "Juan Jose" for a greeting or a headline. Only words of three or
// more letters change, so "F5" or "A&B" keep their capitals. A name with any
// lower-case letter is left exactly as its owner wrote it.
func displayName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.ToUpper(s) != s || strings.ToLower(s) == s {
		return s
	}
	words := strings.Fields(s)
	for i, w := range words {
		letters := 0
		for _, r := range w {
			if unicode.IsLetter(r) {
				letters++
			}
		}
		if letters < 3 {
			continue
		}
		r := []rune(strings.ToLower(w))
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
