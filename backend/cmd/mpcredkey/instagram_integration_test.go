//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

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

// The same guard for Mercado Pago: a refresh that lands during the run wins,
// and so does a disconnect, which leaves both columns NULL.
func TestConvertDoesNotOverwriteChangedMercadoPagoCredentials(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	text := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

	set := func(access, refresh string) {
		t.Helper()
		if _, err := f.DB.Exec(ctx, `UPDATE complexes SET mp_access_token = $1, mp_refresh_token = $2 WHERE id = $3`,
			text(access), text(refresh), f.ComplexID); err != nil {
			t.Fatalf("storing credentials: %v", err)
		}
	}

	read := credentialRow{id: f.ComplexID, accessToken: text("v1.old.a"), refreshToken: text("v1.old.r")}
	for name, now := range map[string][2]string{
		"refreshed":    {"v1.old.a2", "v1.old.r2"},
		"disconnected": {"", ""},
	} {
		set(now[0], now[1])
		written, err := writeCredentialRow(ctx, f.DB, read, text("v1.new.a"), text("v1.new.r"))
		if err != nil || written {
			t.Fatalf("%s: written = %v, err = %v, want the row left alone", name, written, err)
		}
	}

	// Unchanged rows are written, one with no refresh token included.
	set("v1.old.a", "")
	read.refreshToken = pgtype.Text{}
	written, err := writeCredentialRow(ctx, f.DB, read, text("v1.new.a"), pgtype.Text{})
	if err != nil || !written {
		t.Fatalf("unchanged: written = %v, err = %v, want it written", written, err)
	}
}
