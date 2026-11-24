// Package idempotency claims and completes idempotency_keys inside InTenantTx.
package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
)

const defaultTTL = 24 * time.Hour

// ClaimResult is the outcome of Claim.
type ClaimResult struct {
	// Proceed is true when this request owns the in_flight row and should run the command.
	Proceed bool
	// Replay is set when a completed prior request should be returned as-is.
	Replay *Replay
}

// Replay is a stored completed response.
type Replay struct {
	Status int
	Body   json.RawMessage
}

// Fingerprint hashes method + route + canonical body for conflict detection.
func Fingerprint(method, routeTemplate string, body []byte) []byte {
	h := sha256.New()
	_, _ = h.Write([]byte(method))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(routeTemplate))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(body)
	return h.Sum(nil)
}

// Claim inserts an in_flight row or returns a replay / conflict.
// Must run inside InTenantTx scoped to orgID.
func Claim(
	ctx context.Context,
	tx pgx.Tx,
	orgID, actorID uuid.UUID,
	operation, key string,
	fingerprint []byte,
	now time.Time,
) (ClaimResult, error) {
	if key == "" {
		return ClaimResult{}, apperr.New(apperr.CodeIdempotencyKeyRequired, "Idempotency-Key header is required.")
	}
	if orgID == uuid.Nil || actorID == uuid.Nil || operation == "" {
		return ClaimResult{}, fmt.Errorf("idempotency: missing claim identity")
	}
	expires := now.UTC().Add(defaultTTL)
	tag, err := tx.Exec(ctx, `
		INSERT INTO app.idempotency_keys (
			organization_id, actor_user_id, operation, idempotency_key,
			request_fingerprint, state, expires_at
		) VALUES ($1, $2, $3, $4, $5, 'in_flight', $6)
		ON CONFLICT DO NOTHING`,
		orgID, actorID, operation, key, fingerprint, expires,
	)
	if err != nil {
		return ClaimResult{}, fmt.Errorf("idempotency: claim insert: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return ClaimResult{Proceed: true}, nil
	}

	var (
		fp     []byte
		state  string
		status *int
		body   []byte
	)
	err = tx.QueryRow(ctx, `
		SELECT request_fingerprint, state, response_status, response_body
		FROM app.idempotency_keys
		WHERE organization_id = $1 AND actor_user_id = $2
		  AND operation = $3 AND idempotency_key = $4
		FOR UPDATE`,
		orgID, actorID, operation, key,
	).Scan(&fp, &state, &status, &body)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClaimResult{}, fmt.Errorf("idempotency: conflict row vanished")
		}
		return ClaimResult{}, fmt.Errorf("idempotency: select claim: %w", err)
	}
	if string(fp) != string(fingerprint) {
		return ClaimResult{}, apperr.New(apperr.CodeIdempotencyConflict, "Idempotency-Key was reused with a different request body.")
	}
	if state == "completed" {
		st := 200
		if status != nil {
			st = *status
		}
		return ClaimResult{Replay: &Replay{Status: st, Body: json.RawMessage(body)}}, nil
	}
	// in_flight held by a concurrent tx — after FOR UPDATE we should see completed or re-claim.
	// Treat lingering in_flight after lock as conflict to be safe.
	return ClaimResult{}, apperr.New(apperr.CodeIdempotencyConflict, "A request with this Idempotency-Key is already in progress.")
}

// Complete stores the response on the in_flight claim.
func Complete(
	ctx context.Context,
	tx pgx.Tx,
	orgID, actorID uuid.UUID,
	operation, key string,
	status int,
	body any,
) error {
	var raw []byte
	var err error
	if body != nil {
		raw, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("idempotency: marshal response: %w", err)
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE app.idempotency_keys
		SET state = 'completed', response_status = $5, response_body = $6
		WHERE organization_id = $1 AND actor_user_id = $2
		  AND operation = $3 AND idempotency_key = $4
		  AND state = 'in_flight'`,
		orgID, actorID, operation, key, status, raw,
	)
	if err != nil {
		return fmt.Errorf("idempotency: complete: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("idempotency: complete matched %d rows", tag.RowsAffected())
	}
	return nil
}
