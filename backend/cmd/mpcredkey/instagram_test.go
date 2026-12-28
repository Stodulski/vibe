package main

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/crypto"
)

func testKeyring(t *testing.T, kids ...string) *crypto.Keyring {
	t.Helper()
	entries := make([]string, len(kids))
	for i, kid := range kids {
		entries[i] = kid + ":" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat(kid[:1], 32)))
	}
	keyring, err := crypto.ParseKeyring(strings.Join(entries, ","))
	if err != nil {
		t.Fatalf("ParseKeyring: %v", err)
	}
	return keyring
}

const token = "IGQ-secret-token"

func sealedUnder(t *testing.T, kid string, complexID uuid.UUID) string {
	t.Helper()
	sealed, err := testKeyring(t, kid).Seal(complexstore.InstagramTokenAAD(complexID), token)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	return sealed
}

// write records what would be stored, and refuses the rows in changed as a
// concurrent refresh would.
type write struct {
	stored  map[uuid.UUID]string
	changed map[uuid.UUID]bool
}

func (w *write) row(row instagramRow, resealed string) (bool, error) {
	if w.changed[row.complexID] {
		return false, nil
	}
	w.stored[row.complexID] = resealed
	return true, nil
}

func newWrite() *write {
	return &write{stored: map[uuid.UUID]string{}, changed: map[uuid.UUID]bool{}}
}

func TestRekeyResealsAnInstagramTokenUnderTheNewKey(t *testing.T) {
	id := uuid.New()
	w := newWrite()

	converted, skipped, err := rekeyInstagramRows(testKeyring(t, "new", "old"),
		[]instagramRow{{id, sealedUnder(t, "old", id)}}, w.row)
	if err != nil || converted != 1 || skipped != 0 {
		t.Fatalf("converted, skipped, err = %d, %d, %v", converted, skipped, err)
	}
	// The old key is gone: this is the deploy that drops it.
	opened, err := testKeyring(t, "new").Open(complexstore.InstagramTokenAAD(id), w.stored[id])
	if err != nil || opened != token {
		t.Fatalf("Open = %q, %v", opened, err)
	}
}

func TestRekeyLeavesAnInstagramTokenAlreadyUnderTheActiveKey(t *testing.T) {
	id := uuid.New()
	w := newWrite()

	converted, skipped, err := rekeyInstagramRows(testKeyring(t, "new", "old"),
		[]instagramRow{{id, sealedUnder(t, "new", id)}}, w.row)
	if err != nil || converted != 0 || skipped != 0 || len(w.stored) != 0 {
		t.Fatalf("converted, skipped, err, writes = %d, %d, %v, %d", converted, skipped, err, len(w.stored))
	}
}

func TestRekeyStopsOnAnInstagramTokenItCannotOpen(t *testing.T) {
	id := uuid.New()
	for name, stored := range map[string]string{
		"sealed for another complex": sealedUnder(t, "old", uuid.New()),
		"not sealed":                 token,
	} {
		t.Run(name, func(t *testing.T) {
			w := newWrite()
			_, _, err := rekeyInstagramRows(testKeyring(t, "new", "old"), []instagramRow{{id, stored}}, w.row)
			if err == nil || len(w.stored) != 0 {
				t.Fatalf("err, writes = %v, %d", err, len(w.stored))
			}
			if !strings.Contains(err.Error(), id.String()) {
				t.Errorf("error does not name the complex: %v", err)
			}
			if strings.Contains(err.Error(), token) || strings.Contains(err.Error(), stored) {
				t.Errorf("error leaks the token: %v", err)
			}
		})
	}
}

func TestRekeyCountsTheInstagramRowsThatChangedUnderIt(t *testing.T) {
	refreshed, other := uuid.New(), uuid.New()
	w := newWrite()
	w.changed[refreshed] = true

	converted, skipped, err := rekeyInstagramRows(testKeyring(t, "new", "old"), []instagramRow{
		{refreshed, sealedUnder(t, "old", refreshed)},
		{other, sealedUnder(t, "old", other)},
	}, w.row)
	if err != nil || converted != 1 || skipped != 1 {
		t.Fatalf("converted, skipped, err = %d, %d, %v", converted, skipped, err)
	}
}

func TestRekeyNamesTheComplexWhoseInstagramWriteFailed(t *testing.T) {
	id := uuid.New()
	boom := errors.New("boom")
	_, _, err := rekeyInstagramRows(testKeyring(t, "new", "old"), []instagramRow{{id, sealedUnder(t, "old", id)}},
		func(instagramRow, string) (bool, error) { return false, boom })
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), id.String()) {
		t.Fatalf("err = %v", err)
	}
}

// The default DSN is the API's, whose role is bound by row level security:
// unscoped it sees no rows, and the run would report nothing left to convert.
func TestTheToolReadsAcrossTenants(t *testing.T) {
	config, err := poolConfig("postgres://u:p@localhost:5432/db")
	if err != nil {
		t.Fatalf("poolConfig: %v", err)
	}
	if got := config.ConnConfig.RuntimeParams["app.bypass_tenant"]; got != "on" {
		t.Fatalf("app.bypass_tenant = %q, want on", got)
	}
}
