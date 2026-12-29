package main

import (
	"strings"
	"testing"

	socialstore "github.com/stodulski/vibe-server/internal/social/store"
)

func TestTheThreadsTokenIsResealedUnderTheNewKey(t *testing.T) {
	stored, err := testKeyring(t, "old").Seal(socialstore.ThreadsTokenAAD(), token)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}

	resealed, changed, err := resealThreads(testKeyring(t, "new", "old"), stored)
	if err != nil || !changed {
		t.Fatalf("changed, err = %v, %v", changed, err)
	}
	// The old key is gone: this is the deploy that drops it.
	if opened, err := testKeyring(t, "new").Open(socialstore.ThreadsTokenAAD(), resealed); err != nil || opened != token {
		t.Fatalf("Open = %q, %v", opened, err)
	}
	if _, changed, err := resealThreads(testKeyring(t, "new", "old"), resealed); err != nil || changed {
		t.Fatalf("second run: changed, err = %v, %v", changed, err)
	}
}

func TestAThreadsTokenThatCannotBeOpenedStopsTheRunWithoutLeaking(t *testing.T) {
	_, _, err := resealThreads(testKeyring(t, "new", "old"), token)
	if err == nil || strings.Contains(err.Error(), token) {
		t.Fatalf("err = %v, want a failure that does not carry the token", err)
	}
}
