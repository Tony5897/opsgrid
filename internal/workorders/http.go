package workorders

import (
	"context"
	"encoding/json"

	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

// Handler maps OpenAPI DTOs to the workorders Service.
type Handler struct {
	Svc *Service
}

// NewHandler returns an HTTP adapter for work orders.
func NewHandler(svc *Service) *Handler { return &Handler{Svc: svc} }

// ListWorkOrders implements gen.StrictServerInterface.
func (h *Handler) ListWorkOrders(ctx context.Context, req gen.ListWorkOrdersRequestObject) (gen.ListWorkOrdersResponseObject, error) {
	limit := pagination.ClampLimit((*int)(req.Params.Limit))
	var status *Status
	if req.Params.Status != nil {
		s := Status(*req.Params.Status)
		status = &s
	}
	page, err := h.Svc.List(ctx, req.OrgId, limit, req.Params.Cursor, status, req.Params.Q)
	if err != nil {
		return nil, err
	}
	items := make([]gen.WorkOrder, 0, len(page.Items))
	for _, wo := range page.Items {
		items = append(items, toGenWO(wo))
	}
	return gen.ListWorkOrders200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

// CreateWorkOrder implements gen.StrictServerInterface.
func (h *Handler) CreateWorkOrder(ctx context.Context, req gen.CreateWorkOrderRequestObject) (gen.CreateWorkOrderResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	body, err := json.Marshal(req.Body)
	if err != nil {
		return nil, err
	}
	in := CreateInput{
		Title: req.Body.Title, Description: req.Body.Description,
		CustomerID: req.Body.CustomerId, SiteID: req.Body.SiteId,
		AssetID: req.Body.AssetId, LocationID: req.Body.LocationId,
	}
	if req.Body.Priority != nil {
		in.Priority = string(*req.Body.Priority)
	}
	wo, _, err := h.Svc.Create(ctx, req.OrgId, in, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx), body)
	if err != nil {
		return nil, err
	}
	return gen.CreateWorkOrder201JSONResponse(toGenWO(wo)), nil
}

// GetWorkOrder implements gen.StrictServerInterface.
func (h *Handler) GetWorkOrder(ctx context.Context, req gen.GetWorkOrderRequestObject) (gen.GetWorkOrderResponseObject, error) {
	wo, err := h.Svc.Get(ctx, req.OrgId, req.WorkOrderId)
	if err != nil {
		return nil, err
	}
	return gen.GetWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// ScheduleWorkOrder implements gen.StrictServerInterface.
func (h *Handler) ScheduleWorkOrder(ctx context.Context, req gen.ScheduleWorkOrderRequestObject) (gen.ScheduleWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdSchedule, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.ScheduleWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// UnscheduleWorkOrder implements gen.StrictServerInterface.
func (h *Handler) UnscheduleWorkOrder(ctx context.Context, req gen.UnscheduleWorkOrderRequestObject) (gen.UnscheduleWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdUnschedule, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.UnscheduleWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// DispatchWorkOrder implements gen.StrictServerInterface.
func (h *Handler) DispatchWorkOrder(ctx context.Context, req gen.DispatchWorkOrderRequestObject) (gen.DispatchWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdDispatch, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.DispatchWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// StartWorkOrder implements gen.StrictServerInterface.
func (h *Handler) StartWorkOrder(ctx context.Context, req gen.StartWorkOrderRequestObject) (gen.StartWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdStart, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.StartWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// BlockWorkOrder implements gen.StrictServerInterface.
func (h *Handler) BlockWorkOrder(ctx context.Context, req gen.BlockWorkOrderRequestObject) (gen.BlockWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdBlock, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.BlockWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// ResumeWorkOrder implements gen.StrictServerInterface.
func (h *Handler) ResumeWorkOrder(ctx context.Context, req gen.ResumeWorkOrderRequestObject) (gen.ResumeWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdResume, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.ResumeWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// CompleteWorkOrder implements gen.StrictServerInterface.
func (h *Handler) CompleteWorkOrder(ctx context.Context, req gen.CompleteWorkOrderRequestObject) (gen.CompleteWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdComplete, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.CompleteWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// CancelWorkOrder implements gen.StrictServerInterface.
func (h *Handler) CancelWorkOrder(ctx context.Context, req gen.CancelWorkOrderRequestObject) (gen.CancelWorkOrderResponseObject, error) {
	wo, err := h.Svc.Transition(ctx, req.OrgId, req.WorkOrderId, CmdCancel, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.CancelWorkOrder200JSONResponse(toGenWO(wo)), nil
}

// ListWorkOrderNotes implements gen.StrictServerInterface.
func (h *Handler) ListWorkOrderNotes(ctx context.Context, req gen.ListWorkOrderNotesRequestObject) (gen.ListWorkOrderNotesResponseObject, error) {
	notes, err := h.Svc.ListNotes(ctx, req.OrgId, req.WorkOrderId)
	if err != nil {
		return nil, err
	}
	items := make([]gen.WorkOrderNote, 0, len(notes))
	for _, n := range notes {
		items = append(items, toGenNote(n))
	}
	return gen.ListWorkOrderNotes200JSONResponse{Items: items}, nil
}

// CreateWorkOrderNote implements gen.StrictServerInterface.
func (h *Handler) CreateWorkOrderNote(ctx context.Context, req gen.CreateWorkOrderNoteRequestObject) (gen.CreateWorkOrderNoteResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	raw, err := json.Marshal(req.Body)
	if err != nil {
		return nil, err
	}
	n, _, err := h.Svc.CreateNote(ctx, req.OrgId, req.WorkOrderId, req.Body.Body,
		req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx), raw)
	if err != nil {
		return nil, err
	}
	return gen.CreateWorkOrderNote201JSONResponse(toGenNote(n)), nil
}

func toGenWO(wo WorkOrder) gen.WorkOrder {
	cmds := make([]gen.WorkOrderCommand, 0, len(wo.AllowedCommands))
	for _, c := range wo.AllowedCommands {
		cmds = append(cmds, gen.WorkOrderCommand(c))
	}
	return gen.WorkOrder{
		Id: wo.ID, OrganizationId: wo.OrganizationID, Number: wo.Number,
		Title: wo.Title, Description: wo.Description,
		Status: gen.WorkOrderStatus(wo.Status), Priority: gen.WorkOrderPriority(wo.Priority),
		CustomerId: wo.CustomerID, SiteId: wo.SiteID, AssetId: wo.AssetID, LocationId: wo.LocationID,
		Version: wo.Version, CreatedAt: wo.CreatedAt, UpdatedAt: wo.UpdatedAt,
		AllowedCommands: cmds,
	}
}

func toGenNote(n Note) gen.WorkOrderNote {
	return gen.WorkOrderNote{
		Id: n.ID, OrganizationId: n.OrganizationID, WorkOrderId: n.WorkOrderID,
		AuthorUserId: n.AuthorUserID, Body: n.Body, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
	}
}
