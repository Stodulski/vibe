package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(b)
}

func TestPreviewWritesBothEmailsFromFlagsOverTheFixture(t *testing.T) {
	dir := t.TempDir()
	var stdout bytes.Buffer
	err := run([]string{"-out", dir, "-complex", "Los Álamos", "-slug", "los-alamos", "-first-name", "Luis",
		"-bookings", "7", "-collected", "12345.5", "-free", "Cancha 1=18:00,19:30;Cancha 2=20:00"}, &stdout)
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	share := read(t, dir, "share-link.html")
	for _, want := range []string{"https://vibe.com.ar/c/los-alamos", "Hola Luis.", "Los Álamos"} {
		if !strings.Contains(share, want) {
			t.Errorf("share-link.html lacks %q", want)
		}
	}
	weekly := read(t, dir, "weekly-summary.html")
	for _, want := range []string{">7</p>", "$12.345,50", "<strong>Cancha 1</strong>: de 18:00 a 21:00", "<strong>Cancha 2</strong>: de 20:00 a 21:30", "Semana del 23 al 29 de noviembre"} {
		if !strings.Contains(weekly, want) {
			t.Errorf("weekly-summary.html lacks %q", want)
		}
	}
	if meta := read(t, dir, "weekly-summary.txt"); !strings.Contains(meta, "Subject: Tu semana en Vibe: 7 reservas") {
		t.Errorf("weekly-summary.txt = %q", meta)
	}
	if !strings.Contains(stdout.String(), "share-link") || !strings.Contains(stdout.String(), "weekly-summary") {
		t.Errorf("stdout = %q, want both previews listed", stdout.String())
	}
}

func TestPreviewReadsAJSONFileAndFlagsWinOverIt(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.json")
	if err := os.WriteFile(in, []byte(`{"first_name":"Rita","complex_name":"Sur","slug":"sur","bookings":3,"collected_centavos":500000,
		"free_today":[{"court":"A","starts":["10:00"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if err := run([]string{"-out", out, "-input", in, "-bookings", "9"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	weekly := read(t, out, "weekly-summary.html")
	if !strings.Contains(weekly, ">9</p>") || !strings.Contains(weekly, "$5.000") || !strings.Contains(weekly, "<strong>A</strong>: de 10:00 a 11:30") {
		t.Error("the JSON values and the flag override did not both reach the email")
	}
}

func TestPreviewNeedsAnOutputDirectoryAndRejectsABadFreeList(t *testing.T) {
	if err := run(nil, &bytes.Buffer{}); err == nil {
		t.Error("run without -out succeeded")
	}
	if err := run([]string{"-out", t.TempDir(), "-free", "Cancha 1 18:00"}, &bytes.Buffer{}); err == nil {
		t.Error("a malformed -free was accepted")
	}
}
