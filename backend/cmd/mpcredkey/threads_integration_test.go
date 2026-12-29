//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
	"github.com/stodulski/vibe-server/internal/social"
	socialstore "github.com/stodulski/vibe-server/internal/social/store"
)

// refreshedBeforeWrite stores another token between the tool's read and write.
type refreshedBeforeWrite struct {
	database
	refresh func()
}

func (d refreshedBeforeWrite) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	d.refresh()
	return d.database.Exec(ctx, sql, args...)
}

// After a rekey the key that sealed the token can be dropped, and a token the
// refresh stored during the run is never overwritten with the older one.
func TestRekeyCoversTheThreadsToken(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	both := testKeyring(t, "new", "old")

	if converted, skipped, err := rekeyThreads(ctx, f.DB, both); err != nil || converted != 0 || skipped != 0 {
		t.Fatalf("no connection: converted, skipped, err = %d, %d, %v", converted, skipped, err)
	}

	save := func(token string) {
		t.Helper()
		err := socialstore.NewThreads(f.DB, testKeyring(t, "old")).SaveThreads(ctx, social.ThreadsConnection{
			UserID: "1", Username: "vibe", AccessToken: token,
			ConnectedAt: time.Now(), RefreshedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("SaveThreads: %v", err)
		}
	}
	readWith := func(kids ...string) string {
		t.Helper()
		conn, ok, err := socialstore.NewThreads(f.DB, testKeyring(t, kids...)).LoadThreads(ctx)
		if err != nil || !ok {
			t.Fatalf("LoadThreads: ok = %v, err = %v", ok, err)
		}
		return conn.AccessToken
	}

	save("first")
	racing := refreshedBeforeWrite{database: f.DB, refresh: func() { save("refreshed") }}
	if converted, skipped, err := rekeyThreads(ctx, racing, both); err != nil || converted != 0 || skipped != 1 {
		t.Fatalf("racing a refresh: converted, skipped, err = %d, %d, %v", converted, skipped, err)
	}
	if got := readWith("old"); got != "refreshed" {
		t.Fatalf("token = %q, want the refreshed one kept", got)
	}

	if converted, skipped, err := rekeyThreads(ctx, f.DB, both); err != nil || converted != 1 || skipped != 0 {
		t.Fatalf("converted, skipped, err = %d, %d, %v", converted, skipped, err)
	}
	if got := readWith("new"); got != "refreshed" {
		t.Fatalf("token under the new key alone = %q", got)
	}
	if converted, _, err := rekeyThreads(ctx, f.DB, both); err != nil || converted != 0 {
		t.Fatalf("second run: converted = %d, err = %v, want nothing left", converted, err)
	}
}
