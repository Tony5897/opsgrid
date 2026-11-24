package audit

import (
	"context"

	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

// Handler maps OpenAPI DTOs to the audit Service.
type Handler struct {
	Svc *Service
}

// NewHandler returns an HTTP adapter for audit listing.
func NewHandler(svc *Service) *Handler { return &Handler{Svc: svc} }

// ListAuditEvents implements gen.StrictServerInterface.
func (h *Handler) ListAuditEvents(ctx context.Context, req gen.ListAuditEventsRequestObject) (gen.ListAuditEventsResponseObject, error) {
	limit := pagination.ClampLimit((*int)(req.Params.Limit))
	page, err := h.Svc.List(ctx, req.OrgId, limit, req.Params.Cursor)
	if err != nil {
		return nil, err
	}
	items := make([]gen.AuditEvent, 0, len(page.Items))
	for _, e := range page.Items {
		items = append(items, toGen(e))
	}
	return gen.ListAuditEvents200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

func toGen(e ListedEvent) gen.AuditEvent {
	out := gen.AuditEvent{
		Id: e.ID, OrganizationId: e.OrganizationID, ActorUserId: e.ActorUserID,
		EntityType: e.EntityType, EntityId: e.EntityID, Action: e.Action,
		RequestId: e.RequestID, CreatedAt: e.CreatedAt,
	}
	if e.Before != nil {
		b := e.Before
		out.Before = &b
	}
	if e.After != nil {
		a := e.After
		out.After = &a
	}
	return out
}
