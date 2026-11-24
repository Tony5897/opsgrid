package sites

import (
	"context"
	"encoding/json"

	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

// Handler maps OpenAPI DTOs to the sites Service.
type Handler struct {
	Svc *Service
}

// NewHandler returns an HTTP adapter for sites.
func NewHandler(svc *Service) *Handler { return &Handler{Svc: svc} }

// ListSites implements gen.StrictServerInterface.
func (h *Handler) ListSites(ctx context.Context, req gen.ListSitesRequestObject) (gen.ListSitesResponseObject, error) {
	limit := pagination.ClampLimit((*int)(req.Params.Limit))
	page, err := h.Svc.List(ctx, req.OrgId, limit, req.Params.Cursor)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Site, 0, len(page.Items))
	for _, s := range page.Items {
		items = append(items, toGen(s))
	}
	return gen.ListSites200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

// CreateSite implements gen.StrictServerInterface.
func (h *Handler) CreateSite(ctx context.Context, req gen.CreateSiteRequestObject) (gen.CreateSiteResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	body, err := json.Marshal(req.Body)
	if err != nil {
		return nil, err
	}
	in := CreateInput{
		CustomerID: req.Body.CustomerId, Name: req.Body.Name, Timezone: req.Body.Timezone,
		AddressLine1: req.Body.AddressLine1, AddressLine2: req.Body.AddressLine2,
		City: req.Body.City, Region: req.Body.Region, PostalCode: req.Body.PostalCode, Country: req.Body.Country,
	}
	s, _, err := h.Svc.Create(ctx, req.OrgId, in, req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx), body)
	if err != nil {
		return nil, err
	}
	return gen.CreateSite201JSONResponse(toGen(s)), nil
}

// GetSite implements gen.StrictServerInterface.
func (h *Handler) GetSite(ctx context.Context, req gen.GetSiteRequestObject) (gen.GetSiteResponseObject, error) {
	s, err := h.Svc.Get(ctx, req.OrgId, req.SiteId)
	if err != nil {
		return nil, err
	}
	return gen.GetSite200JSONResponse(toGen(s)), nil
}

// UpdateSite implements gen.StrictServerInterface.
func (h *Handler) UpdateSite(ctx context.Context, req gen.UpdateSiteRequestObject) (gen.UpdateSiteResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	in := UpdateInput{
		Name: req.Body.Name, Timezone: req.Body.Timezone, Version: req.Body.Version,
		AddressLine1: req.Body.AddressLine1, AddressLine2: req.Body.AddressLine2,
		City: req.Body.City, Region: req.Body.Region, PostalCode: req.Body.PostalCode, Country: req.Body.Country,
	}
	s, err := h.Svc.Update(ctx, req.OrgId, req.SiteId, in, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.UpdateSite200JSONResponse(toGen(s)), nil
}

// DeleteSite implements gen.StrictServerInterface.
func (h *Handler) DeleteSite(ctx context.Context, req gen.DeleteSiteRequestObject) (gen.DeleteSiteResponseObject, error) {
	if err := h.Svc.Delete(ctx, req.OrgId, req.SiteId, httpx.RequestIDFromContext(ctx)); err != nil {
		return nil, err
	}
	return gen.DeleteSite204Response{}, nil
}

func toGen(s Site) gen.Site {
	return gen.Site{
		Id: s.ID, OrganizationId: s.OrganizationID, CustomerId: s.CustomerID,
		Name: s.Name, Timezone: s.Timezone,
		AddressLine1: s.AddressLine1, AddressLine2: s.AddressLine2,
		City: s.City, Region: s.Region, PostalCode: s.PostalCode, Country: s.Country,
		Version: s.Version, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}
