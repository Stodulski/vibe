package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/crypto"
)

// database is what the conversions need from *pgxpool.Pool.
type database interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// instagramRow is one connection's sealed token, as read.
type instagramRow struct {
	complexID uuid.UUID
	token     string
}

// poolConfig crosses tenants: every table this tool walks is under row level
// security, and DATABASE_URL is normally the API's role, which is bound by it.
// Unscoped it would read no rows and report nothing left to convert.
func poolConfig(dsn string) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	config.ConnConfig.RuntimeParams["app.bypass_tenant"] = "on"
	return config, nil
}

// requireBypass stops the run when the server did not take the setting: a
// connection pooler may drop it, and the tool would then see no rows.
func requireBypass(ctx context.Context, db database) error {
	var on bool
	if err := db.QueryRow(ctx, `SELECT COALESCE(current_setting('app.bypass_tenant', true), '') = 'on'`).Scan(&on); err != nil {
		return fmt.Errorf("checking the tenant bypass: %w", err)
	}
	if !on {
		return errors.New("the connection dropped app.bypass_tenant; connect to PostgreSQL directly, not through a pooler")
	}
	return nil
}

// rekeyInstagram re-seals every Instagram token under the active key. skipped
// counts the rows that changed between the read and the write.
func rekeyInstagram(ctx context.Context, db database, keyring *crypto.Keyring) (converted, skipped int, err error) {
	rows, err := fetchInstagramRows(ctx, db)
	if err != nil {
		return 0, 0, fmt.Errorf("reading instagram connections: %w", err)
	}
	return rekeyInstagramRows(keyring, rows, func(row instagramRow, resealed string) (bool, error) {
		return writeInstagramToken(ctx, db, row, resealed)
	})
}

// rekeyInstagramRows opens every token not under the active key, so a value
// that cannot be opened stops the run. These tokens were never stored as plain
// text, so there is no such value to pass over.
func rekeyInstagramRows(keyring *crypto.Keyring, rows []instagramRow, write func(instagramRow, string) (bool, error)) (converted, skipped int, err error) {
	for _, row := range rows {
		if alreadyUnderActiveKey(keyring, row.token) {
			continue
		}
		aad := complexstore.InstagramTokenAAD(row.complexID)
		plain, err := keyring.Open(aad, row.token)
		if err != nil {
			return converted, skipped, fmt.Errorf("complex %s: rekey instagram access_token: %w", row.complexID, err)
		}
		resealed, err := keyring.Seal(aad, plain)
		if err != nil {
			return converted, skipped, fmt.Errorf("complex %s: rekey instagram access_token: %w", row.complexID, err)
		}
		written, err := write(row, resealed)
		if err != nil {
			return converted, skipped, fmt.Errorf("complex %s: writing instagram access_token: %w", row.complexID, err)
		}
		if written {
			converted++
		} else {
			skipped++
		}
	}
	return converted, skipped, nil
}

func fetchInstagramRows(ctx context.Context, db database) ([]instagramRow, error) {
	rows, err := db.Query(ctx, `SELECT complex_id, access_token FROM instagram_connections`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []instagramRow
	for rows.Next() {
		var row instagramRow
		if err := rows.Scan(&row.complexID, &row.token); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// writeInstagramToken stores resealed only while the row still holds the value
// it was read with: the refresh sweep or a reconnect may have stored a newer
// token since, and false reports that nothing was written.
func writeInstagramToken(ctx context.Context, db database, row instagramRow, resealed string) (bool, error) {
	tag, err := db.Exec(ctx,
		`UPDATE instagram_connections SET access_token = $1 WHERE complex_id = $2 AND access_token = $3`,
		resealed, row.complexID, row.token)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
