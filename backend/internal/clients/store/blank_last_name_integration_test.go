//go:build integration

package store_test

import (
	"context"
	"testing"

	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
)

// The owner can now book a regular by first name only. That booking reuses
// the client found by phone, and a blank surname must not erase the one
// already on file, while a typed one still corrects it.
func TestOwnerBookingWithoutASurnameKeepsTheStoredOne(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	const phone = "+541155550111"

	if _, err := f.Stores.Clients.GetOrCreate(ctx, f.ComplexID, "Juan", "Perez", phone, "", true); err != nil {
		t.Fatalf("creating the client: %v", err)
	}

	got, err := f.Stores.Clients.GetOrCreate(ctx, f.ComplexID, "Juan", "", phone, "", true)
	if err != nil {
		t.Fatalf("booking by first name only: %v", err)
	}
	if got.LastName != "Perez" {
		t.Errorf("last name = %q after a blank one, want the stored %q", got.LastName, "Perez")
	}

	got, err = f.Stores.Clients.GetOrCreate(ctx, f.ComplexID, "Juan", "Pérez", phone, "", true)
	if err != nil {
		t.Fatalf("correcting the surname: %v", err)
	}
	if got.LastName != "Pérez" {
		t.Errorf("last name = %q after a correction, want %q", got.LastName, "Pérez")
	}
}
