// Command emailpreview renders the two owner engagement emails ("compartí tu link"
// and the Monday weekly summary) to files, so they can be read in a browser before
// anything is sent.
//
// It only renders. It never calls Brevo, never reads the environment or the
// database and never enqueues anything: it builds the HTML and the subject with the
// same functions the mailer sends with (mailer.RenderShareLinkNudge and
// mailer.RenderWeeklySummary) and writes them under -out.
//
// Usage:
//
//	go run ./cmd/emailpreview -out /tmp/email-preview
//	go run ./cmd/emailpreview -out /tmp/email-preview -input numbers.json
//	go run ./cmd/emailpreview -out /tmp/email-preview -complex "Padel Norte" -slug padel-norte \
//	    -first-name Ana -bookings 38 -collected 1250000 -free "Cancha 1=18:00,19:30,21:00;Cancha 2=20:00"
//
// Values come from, in increasing priority: the built-in fixture, the -input JSON
// file and the flags given on the command line. The JSON file has the shape
//
//	{
//	  "first_name": "Ana", "complex_name": "Padel Norte", "slug": "padel-norte",
//	  "bookings": 38, "collected_centavos": 125000000,
//	  "free_today": [{"court": "Cancha 1", "starts": ["18:00", "19:30"]}]
//	}
//
// -collected is in pesos, -collected-centavos in centavos (what the database
// holds); the weekly email leaves the money line out when it is zero.
//
// Output, for each email: <name>.html (open it in a browser) and <name>.txt
// (the subject and the preheader). The names are share-link and weekly-summary.
// The links in the files are placeholders: the unsubscribe token is not a real one.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/stodulski/vibe-server/internal/mailer"
	"github.com/stodulski/vibe-server/internal/notifications"
)

// input is everything the two emails need that varies per owner.
type input struct {
	FirstName         string                  `json:"first_name"`
	ComplexName       string                  `json:"complex_name"`
	Slug              string                  `json:"slug"`
	Bookings          int                     `json:"bookings"`
	CollectedCentavos int64                   `json:"collected_centavos"`
	WeekStart         string                  `json:"week_start"`
	FreeToday         []mailer.CourtFreeSlots `json:"free_today"`
}

// fixture is what the previews show when nothing else is given.
func fixture() input {
	return input{
		FirstName: "Ana", ComplexName: "Padel Norte", Slug: "padel-norte",
		Bookings: 38, CollectedCentavos: 125_000_000, WeekStart: "2026-11-23",
		FreeToday: []mailer.CourtFreeSlots{
			{Court: "Cancha 1", Starts: []string{"18:00", "19:30", "21:00", "22:30"}},
			{Court: "Cancha 2", Starts: []string{"20:00"}},
		},
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "emailpreview:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("emailpreview", flag.ContinueOnError)
	out := fs.String("out", "", "directory to write the previews to (required, created if missing)")
	inputPath := fs.String("input", "", "JSON file with the owner's numbers")
	firstName := fs.String("first-name", "", "owner's first name")
	complexName := fs.String("complex", "", "complex name")
	slug := fs.String("slug", "", "complex slug, for the public link")
	bookings := fs.Int("bookings", 0, "bookings played last week")
	collectedPesos := fs.Float64("collected", 0, "money collected last week, in pesos")
	collectedCentavos := fs.Int64("collected-centavos", 0, "money collected last week, in centavos")
	free := fs.String("free", "", `free start times today, optionally with the court's hours: "Cancha 1@08:00-23:00=18:00,19:30;Cancha 2=20:00"`)
	week := fs.String("week", "", "Monday of the summarized week (2006-01-02)")
	publicBase := fs.String("public-url", "https://vibe.com.ar", "storefront origin")
	appBase := fs.String("app-url", "https://app.vibe.com.ar", "panel origin")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parsing flags: %w", err)
	}
	if *out == "" {
		return errors.New("-out is required")
	}

	in, err := load(*inputPath)
	if err != nil {
		return err
	}
	var flagErr error
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "first-name":
			in.FirstName = *firstName
		case "complex":
			in.ComplexName = *complexName
		case "slug":
			in.Slug = *slug
		case "bookings":
			in.Bookings = *bookings
		case "collected":
			in.CollectedCentavos = int64(*collectedPesos*100 + 0.5)
		case "collected-centavos":
			in.CollectedCentavos = *collectedCentavos
		case "week":
			in.WeekStart = *week
		case "free":
			in.FreeToday, flagErr = parseFree(*free)
		}
	})
	if flagErr != nil {
		return flagErr
	}
	if in.Slug == "" {
		return errors.New("a slug is needed for the public link")
	}

	return write(*out, render(in, *publicBase, *appBase), stdout)
}

// parseFree reads "Cancha 1=18:00,19:30;Cancha 2=20:00".
func parseFree(s string) ([]mailer.CourtFreeSlots, error) {
	var out []mailer.CourtFreeSlots
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		court, starts, ok := strings.Cut(part, "=")
		if !ok || strings.TrimSpace(court) == "" {
			return nil, fmt.Errorf("-free: %q is not \"Court=HH:MM,HH:MM\"", part)
		}
		var list []string
		for _, st := range strings.Split(starts, ",") {
			if st = strings.TrimSpace(st); st != "" {
				list = append(list, st)
			}
		}
		c := mailer.CourtFreeSlots{Court: strings.TrimSpace(court), Starts: list}
		if name, hours, ok := strings.Cut(c.Court, "@"); ok {
			c.Court = strings.TrimSpace(name)
			c.Open, c.Close, _ = strings.Cut(strings.TrimSpace(hours), "-")
		}
		out = append(out, c)
	}
	return out, nil
}

// write saves each email's HTML and its subject and preheader under dir. The
// files are only for the person previewing, so they are private to them.
func write(dir string, emails map[string]mailer.Rendered, stdout io.Writer) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}
	for name, r := range emails {
		html := filepath.Join(dir, name+".html")
		meta := filepath.Join(dir, name+".txt")
		if err := os.WriteFile(html, []byte(r.HTML), 0o600); err != nil {
			return fmt.Errorf("writing %s: %w", html, err)
		}
		if err := os.WriteFile(meta, []byte("Subject: "+r.Subject+"\nPreheader: "+r.Preheader+"\n"), 0o600); err != nil {
			return fmt.Errorf("writing %s: %w", meta, err)
		}
		fmt.Fprintf(stdout, "%s\n  subject:   %s\n  preheader: %s\n  html:      %s\n", name, r.Subject, r.Preheader, html)
	}
	return nil
}

// render builds both emails for in. The Mailer has no API key and no transport:
// it can render and cannot send.
func render(in input, publicBase, appBase string) map[string]mailer.Rendered {
	m := mailer.New(mailer.Config{LogoURL: strings.TrimSuffix(appBase, "/") + "/logo.png"})
	optOut := strings.TrimSuffix(publicBase, "/") + "/baja?token=PREVIEW-NOT-A-REAL-TOKEN"

	share := m.RenderShareLinkNudge(in.FirstName, in.ComplexName,
		strings.TrimSuffix(publicBase, "/")+"/c/"+in.Slug, strings.TrimSuffix(appBase, "/")+"/dashboard", optOut)

	publicURL := strings.TrimSuffix(publicBase, "/") + "/c/" + in.Slug
	summary := mailer.WeeklySummary{
		FirstName: in.FirstName, ComplexName: in.ComplexName, Bookings: in.Bookings, FreeToday: in.FreeToday,
		PublicURL: publicURL,
	}
	if start, err := time.Parse(time.DateOnly, in.WeekStart); err == nil {
		summary.WeekStart, summary.WeekEnd = in.WeekStart, start.AddDate(0, 0, 6).Format(time.DateOnly)
	}
	if in.CollectedCentavos > 0 {
		summary.Collected = notifications.FormatARS(int(in.CollectedCentavos))
	}
	weekly := m.RenderWeeklySummary(summary, strings.TrimSuffix(appBase, "/")+"/bookings", optOut)

	return map[string]mailer.Rendered{"share-link": share, "weekly-summary": weekly}
}

// load starts from the fixture and, when path is given, overlays the JSON file.
func load(path string) (input, error) {
	in := fixture()
	if path == "" {
		return in, nil
	}
	raw, err := os.ReadFile(filepath.Clean(path)) // the operator names their own input file
	if err != nil {
		return in, fmt.Errorf("reading %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return in, fmt.Errorf("reading %s: %w", path, err)
	}
	return in, nil
}
