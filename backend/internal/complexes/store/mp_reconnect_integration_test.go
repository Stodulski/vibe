//go:build integration

package store_test

import (
	"context"
	"testing"
	"time"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
)

// Recording the end of a connection keeps the credentials and the seller id, only
// writes over the row version that was refused, and is undone by whatever makes the connection
// good again or removes it.
func TestIntegration_MPConnectionEndIsSetAndCleared(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	complexes := f.Stores.Complexes

	read := func() *complexstore.Complex {
		t.Helper()
		c, err := complexes.GetByID(ctx, f.ComplexID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		return c
	}
	flag := func(version int, endsAt time.Time) bool {
		t.Helper()
		flagged, err := complexes.RecordMPConnectionEnd(ctx, f.ComplexID, version, endsAt)
		if err != nil {
			t.Fatalf("RecordMPConnectionEnd: %v", err)
		}
		return flagged
	}
	connect := func() error {
		return complexes.ConnectMPCredentials(ctx, f.ComplexID, "access", "refresh", "seller-1", 3600)
	}

	if err := connect(); err != nil {
		t.Fatalf("ConnectMPCredentials: %v", err)
	}
	refused := read().Version
	if err := connect(); err != nil {
		t.Fatalf("reconnecting: %v", err)
	}
	if flag(refused, time.Now()) || read().MPReconnectRequired() {
		t.Fatal("a refusal of the old credentials ended the reconnected complex's connection")
	}

	for name, clear := range map[string]func() error{
		"refresh": func() error {
			return complexes.UpdateMPCredentials(ctx, f.ComplexID, "access-2", "refresh-2", "seller-1", 3600)
		},
		"reconnect":  connect,
		"disconnect": func() error { return complexes.DisconnectMPCredentials(ctx, f.ComplexID) },
	} {
		if err := connect(); err != nil {
			t.Fatalf("%s: connecting: %v", name, err)
		}
		if later := time.Now().Add(time.Hour); !flag(read().Version, later) || !read().MPConnected() {
			t.Fatalf("%s: an end in the future was not written, or cut payments early", name)
		}
		if !flag(read().Version, time.Now().Add(-time.Second)) {
			t.Fatalf("%s: the end was not brought forward", name)
		}
		c := read()
		if !c.MPReconnectRequired() || c.MPConnected() || c.PaymentsEnabled {
			t.Errorf("%s: an ended connection reads as connected", name)
		}
		if token, err := c.SellerAccessToken(); err != nil || token != "access" || c.MPUserID == nil || *c.MPUserID != "seller-1" {
			t.Errorf("%s: recording the end lost the credentials (err=%v, seller=%v)", name, err, c.MPUserID)
		}
		if flag(c.Version, time.Now()) {
			t.Errorf("%s: a later end replaced the recorded one", name)
		}
		if err := clear(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if read().MPReconnectRequired() {
			t.Errorf("%s left the end recorded", name)
		}
	}
}
