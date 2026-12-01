package mailer

import (
	"context"
	"fmt"
	"html"
	"strings"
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
// start times a court, four courts, and a count of what was left out.
const (
	weeklyMaxCourts = 4
	weeklyMaxStarts = 3
)

// CourtFreeSlots is one court's free start times for the day, in the order they
// happen ("18:00"). The summary shows the first few.
type CourtFreeSlots struct {
	Court  string   `json:"court"`
	Starts []string `json:"starts"`
}

// WeeklySummary is what one owner's Monday email says.
type WeeklySummary struct {
	FirstName   string `json:"first_name"`
	ComplexName string `json:"complex_name"`
	// Bookings is the week's booking count, always at least one.
	Bookings int `json:"bookings"`
	// Collected is the week's money already formatted as pesos ("$450.000"); empty
	// when nothing was collected, and the line is then left out.
	Collected string `json:"collected"`
	// FreeToday is each court's free start times for the day the email goes out.
	FreeToday []CourtFreeSlots `json:"free_today"`
}

// nudgeFooter is the opt-out line every lifecycle email ends with.
func nudgeFooter(optOutURL string) string {
	return p("Máximo, de Vibe", 16, 24) +
		p("Si no querés recibir más estos mails, "+link(optOutURL, "date de baja acá")+".", 13, 0)
}

// RenderShareLinkNudge builds the "compartí tu link" email. publicURL is the
// complex's page on the storefront; ctaURL is the panel page where the owner
// copies it. Names are escaped here, and so is the URL, because both go into the
// HTML and into the paste text.
func (m *Mailer) RenderShareLinkNudge(firstName, complexName, publicURL, ctaURL, optOutURL string) Rendered {
	hi := nudgeGreeting(firstName)
	venue := html.EscapeString(strings.TrimSpace(complexName))
	pasteVenue := " en " + venue
	if venue == "" {
		venue = "tu complejo"
		pasteVenue = ""
	}
	page := html.EscapeString(publicURL)

	const subject = "Compartí tu link de reservas"
	const preheader = "Tus clientes reservan solos desde tu página de Vibe."

	paste := fmt.Sprintf("Reservá tu cancha%s cuando quieras: %s", pasteVenue, page)
	content := p(hi+" "+sentenceStart(venue)+" ya carga sus turnos en Vibe. Falta que tus clientes reserven solos desde tu página.", 16, 16) +
		p("Este es tu link:<br>"+link(publicURL, page), 16, 16) +
		p("Texto listo para pegar en Instagram:", 16, 8) +
		pasteBox(paste) +
		p("Pegalo en una historia y dejá el link en tu bio.", 16, 16) +
		button(ctaURL, "Copiar mi link") +
		fallback(ctaURL) +
		nudgeFooter(optOutURL)

	return Rendered{Subject: subject, Preheader: preheader, HTML: m.wrap(subject, preheader, content)}
}

// pasteBox frames text the owner is meant to copy. text is already escaped.
func pasteBox(text string) string {
	return fmt.Sprintf(`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 16px;"><tr>`+
		`<td bgcolor="#f4f4f4" style="background-color:#f4f4f4;padding:14px 16px;font-family:%s;font-size:15px;line-height:1.5;color:%s;">%s</td>`+
		`</tr></table>`, emailFont, emailInk, text)
}

// SendShareLinkNudge emails the "compartí tu link" nudge. See RenderShareLinkNudge.
func (m *Mailer) SendShareLinkNudge(ctx context.Context, to, firstName, complexName, publicURL, ctaURL, unsubscribeURL, optOutURL string) error {
	r := m.RenderShareLinkNudge(firstName, complexName, publicURL, ctaURL, optOutURL)
	return m.sendWith(ctx, to, r.Subject, r.HTML, outbound{headers: listHeaders(unsubscribeURL), replyTo: supportEmail})
}

// RenderWeeklySummary builds the Monday summary. ctaURL is the panel.
func (m *Mailer) RenderWeeklySummary(s WeeklySummary, ctaURL, optOutURL string) Rendered {
	hi := nudgeGreeting(s.FirstName)
	venue := html.EscapeString(strings.TrimSpace(s.ComplexName))
	if venue == "" {
		venue = "tu complejo"
	}

	subject := "Tu semana en Vibe: " + bookingsPhrase(s.Bookings)
	preheader := "Lo que pasó en tu complejo y los horarios libres de hoy."

	reservas := p("Reservas: <strong>"+bookingsPhrase(s.Bookings)+"</strong>", 16, 16)
	cobrado := ""
	if s.Collected != "" {
		reservas = p("Reservas: <strong>"+bookingsPhrase(s.Bookings)+"</strong>", 16, 4)
		cobrado = p("Cobrado: <strong>"+html.EscapeString(s.Collected)+"</strong>", 16, 16)
	}
	content := p(hi+" Así le fue a "+venue+" la semana pasada.", 16, 12) + reservas + cobrado +
		freeTodayBlock(s.FreeToday) +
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

// bookingsPhrase is "1 reserva" or "12 reservas".
func bookingsPhrase(n int) string {
	if n == 1 {
		return "1 reserva"
	}
	return fmt.Sprintf("%d reservas", n)
}

// freeTodayBlock lists the free start times, capped. A court with none is left
// out, and the whole block is when no court has any.
func freeTodayBlock(courts []CourtFreeSlots) string {
	var rows []CourtFreeSlots
	for _, c := range courts {
		if len(c.Starts) > 0 {
			rows = append(rows, c)
		}
	}
	if len(rows) == 0 {
		return ""
	}

	out := p("Horarios libres hoy:", 16, 4)
	for i, c := range rows {
		if i == weeklyMaxCourts {
			out += p(fmt.Sprintf("y %s más", courtsPhrase(len(rows)-weeklyMaxCourts)), 16, 4)
			break
		}
		starts := c.Starts
		if len(starts) > weeklyMaxStarts {
			starts = starts[:weeklyMaxStarts]
		}
		out += p(html.EscapeString(c.Court)+": "+html.EscapeString(strings.Join(starts, ", ")), 16, 4)
	}
	return out + p("Compartí tu link de reservas para llenarlos.", 16, 16)
}

func courtsPhrase(n int) string {
	if n == 1 {
		return "1 cancha"
	}
	return fmt.Sprintf("%d canchas", n)
}
