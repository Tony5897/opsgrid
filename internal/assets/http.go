package assets

import (
	"context"
	"encoding/json"

	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

// Handler maps OpenAPI DTOs to the assets Service.
type Handler struct {
	Svc *Service
}

// NewHandler returns an HTTP adapter for assets.
func NewHandler(svc *Service) *Handler { return &Handler{Svc: svc} }

// ListAssets implements gen.StrictServerInterface.
func (h *Handler) ListAssets(ctx context.Context, req gen.ListAssetsRequestObject) (gen.ListAssetsResponseObject, error) {
	limit := pagination.ClampLimit((*int)(req.Params.Limit))
	page, err := h.Svc.List(ctx, req.OrgId, limit, req.Params.Cursor)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Asset, 0, len(page.Items))
	for _, a := range page.Items {
		items = append(items, toGen(a))
	}
	return gen.ListAssets200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

// CreateAsset implements gen.StrictServerInterface.
func (h *Handler) CreateAsset(ctx context.Context, req gen.CreateAssetRequestObject) (gen.CreateAssetResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	body, err := json.Marshal(req.Body)
	if err != nil {
		return nil, err
	}
	status := ""
	if req.Body.Status != nil {
		status = string(*req.Body.Status)
	}
	a, _, err := h.Svc.Create(ctx, req.OrgId, CreateInput{
		SiteID: req.Body.SiteId, Name: req.Body.Name, Status: status,
	}, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx), body)
	if err != nil {
		return nil, err
	}
	return gen.CreateAsset201JSONResponse(toGen(a)), nil
}

// GetAsset implements gen.StrictServerInterface.
func (h *Handler) GetAsset(ctx context.Context, req gen.GetAssetRequestObject) (gen.GetAssetResponseObject, error) {
	a, err := h.Svc.Get(ctx, req.OrgId, req.AssetId)
	if err != nil {
		return nil, err
	}
	return gen.GetAsset200JSONResponse(toGen(a)), nil
}

// UpdateAsset implements gen.StrictServerInterface.
func (h *Handler) UpdateAsset(ctx context.Context, req gen.UpdateAssetRequestObject) (gen.UpdateAssetResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	in := UpdateInput{Name: req.Body.Name, Version: req.Body.Version}
	if req.Body.Status != nil {
		s := string(*req.Body.Status)
		in.Status = &s
	}
	a, err := h.Svc.Update(ctx, req.OrgId, req.AssetId, in, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.UpdateAsset200JSONResponse(toGen(a)), nil
}

// DeleteAsset implements gen.StrictServerInterface.
func (h *Handler) DeleteAsset(ctx context.Context, req gen.DeleteAssetRequestObject) (gen.DeleteAssetResponseObject, error) {
	if err := h.Svc.Delete(ctx, req.OrgId, req.AssetId, httpx.RequestIDFromContext(ctx)); err != nil {
		return nil, err
	}
	return gen.DeleteAsset204Response{}, nil
}

func toGen(a Asset) gen.Asset {
	return gen.Asset{
		Id: a.ID, OrganizationId: a.OrganizationID, SiteId: a.SiteID,
		Name: a.Name, Status: gen.AssetStatus(a.Status), Version: a.Version,
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}
