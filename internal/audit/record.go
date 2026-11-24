// Package audit appends immutable audit_events rows inside the caller's tenant tx.
package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Event is one append-only audit row.
type Event struct {
	OrganizationID uuid.UUID
	ActorUserID    uuid.UUID
	EntityType     string
	EntityID       uuid.UUID
	Action         string
	RequestID      string
	Before         any
	After          any
}

// Record inserts an audit_events row. Caller must already be inside InTenantTx
// for OrganizationID. Before/After are JSON-encoded (nil → SQL NULL).
func Record(ctx context.Context, tx pgx.Tx, e Event) error {
	if e.OrganizationID == uuid.Nil || e.EntityType == "" || e.EntityID == uuid.Nil || e.Action == "" {
		return fmt.Errorf("audit: missing required fields")
	}
	var before, after []byte
	var err error
	if e.Before != nil {
		before, err = json.Marshal(e.Before)
		if err != nil {
			return fmt.Errorf("audit: marshal before: %w", err)
		}
	}
	if e.After != nil {
		after, err = json.Marshal(e.After)
		if err != nil {
			return fmt.Errorf("audit: marshal after: %w", err)
		}
	}
	var actor any
	if e.ActorUserID != uuid.Nil {
		actor = e.ActorUserID
	}
	var reqID any
	if e.RequestID != "" {
		reqID = e.RequestID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO app.audit_events (
			organization_id, actor_user_id, entity_type, entity_id, action, request_id, before, after
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		e.OrganizationID, actor, e.EntityType, e.EntityID, e.Action, reqID, before, after,
	)
	if err != nil {
		return fmt.Errorf("audit: insert: %w", err)
	}
	return nil
}
