package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/stodulski/vibe-server/internal/crypto"
	socialstore "github.com/stodulski/vibe-server/internal/social/store"
)

// rekeyThreads re-seals the token of Vibe's own Threads account, the one row of
// social_threads_connection, under the active key. It writes only while the row
// still holds what was read: skipped is 1 when a refresh stored a newer token.
func rekeyThreads(ctx context.Context, db database, keyring *crypto.Keyring) (converted, skipped int, err error) {
	var stored string
	err = db.QueryRow(ctx, `SELECT access_token FROM social_threads_connection WHERE id = 1`).Scan(&stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("reading the threads connection: %w", err)
	}

	resealed, changed, err := resealThreads(keyring, stored)
	if err != nil || !changed {
		return 0, 0, err
	}
	tag, err := db.Exec(ctx,
		`UPDATE social_threads_connection SET access_token = $1 WHERE id = 1 AND access_token = $2`, resealed, stored)
	if err != nil {
		return 0, 0, fmt.Errorf("writing the threads access_token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return 0, 1, nil
	}
	return 1, 0, nil
}

// resealThreads seals stored under the active key; changed is false when it
// already is. The token was never stored as plain text, so a value that cannot
// be opened is an error.
func resealThreads(keyring *crypto.Keyring, stored string) (resealed string, changed bool, err error) {
	if alreadyUnderActiveKey(keyring, stored) {
		return stored, false, nil
	}
	aad := socialstore.ThreadsTokenAAD()
	plain, err := keyring.Open(aad, stored)
	if err != nil {
		return "", false, fmt.Errorf("rekey threads access_token: %w", err)
	}
	resealed, err = keyring.Seal(aad, plain)
	if err != nil {
		return "", false, fmt.Errorf("rekey threads access_token: %w", err)
	}
	return resealed, true, nil
}
