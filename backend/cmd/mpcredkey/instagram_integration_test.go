//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
)

// The guard is the WHERE clause, so only a real database can prove it: a token
// the refresh cron rewrote between the read and the write stays.
func TestRekeyDoesNotOverwriteARefreshedInstagramToken(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())

	stored := func() string {
		t.Helper()
		rows, err := fetchInstagramRows(ctx, f.DB)
		if err != nil {
			t.Fatalf("fetchInstagramRows: %v", err)
		}
		for _, row := range rows {
			if row.complexID == f.ComplexID {
				return row.token
			}
		}
		t.Fatal("connection not found")
		return ""
	}

	save := func(token string) {
		t.Helper()
		err := f.Stores.Instagram.SaveInstagramConnection(ctx, &complexstore.InstagramConnection{
			ComplexID: f.ComplexID, InstagramUserID: "1", Username: "club", AccessToken: token,
			ExpiresAt: time.Now().Add(time.Hour), ConnectedAt: time.Now(),
		})
		if err != nil {
			t.Fatalf("SaveInstagramConnection: %v", err)
		}
	}

	save("first")
	read := stored()
	save("refreshed")
	current := stored()

	written, err := writeInstagramToken(ctx, f.DB, instagramRow{f.ComplexID, read}, "v1.k.stale")
	if err != nil || written || stored() != current {
		t.Fatalf("stale write: written = %v, err = %v", written, err)
	}
	written, err = writeInstagramToken(ctx, f.DB, instagramRow{f.ComplexID, current}, "v1.k.fresh")
	if err != nil || !written || stored() != "v1.k.fresh" {
		t.Fatalf("current write: written = %v, err = %v", written, err)
	}
}
