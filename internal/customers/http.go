package customers

import (
	"context"
	"encoding/json"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Tony5897/opsgrid/internal/api/gen"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

// Handler maps OpenAPI DTOs to the customers Service.
type Handler struct {
	Svc *Service
}

// NewHandler returns an HTTP adapter for customers.
func NewHandler(svc *Service) *Handler { return &Handler{Svc: svc} }

// ListCustomers implements gen.StrictServerInterface.
func (h *Handler) ListCustomers(ctx context.Context, req gen.ListCustomersRequestObject) (gen.ListCustomersResponseObject, error) {
	limit := pagination.ClampLimit((*int)(req.Params.Limit))
	page, err := h.Svc.List(ctx, req.OrgId, limit, req.Params.Cursor)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Customer, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, toGenCustomer(c))
	}
	return gen.ListCustomers200JSONResponse{Items: items, NextCursor: page.NextCursor}, nil
}

// CreateCustomer implements gen.StrictServerInterface.
func (h *Handler) CreateCustomer(ctx context.Context, req gen.CreateCustomerRequestObject) (gen.CreateCustomerResponseObject, error) {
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
	c, _, err := h.Svc.Create(ctx, req.OrgId, CreateInput{Name: req.Body.Name, Status: status},
		req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx), body)
	if err != nil {
		return nil, err
	}
	return gen.CreateCustomer201JSONResponse(toGenCustomer(c)), nil
}

// GetCustomer implements gen.StrictServerInterface.
func (h *Handler) GetCustomer(ctx context.Context, req gen.GetCustomerRequestObject) (gen.GetCustomerResponseObject, error) {
	c, err := h.Svc.Get(ctx, req.OrgId, req.CustomerId)
	if err != nil {
		return nil, err
	}
	return gen.GetCustomer200JSONResponse(toGenCustomer(c)), nil
}

// UpdateCustomer implements gen.StrictServerInterface.
func (h *Handler) UpdateCustomer(ctx context.Context, req gen.UpdateCustomerRequestObject) (gen.UpdateCustomerResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	in := UpdateInput{Version: req.Body.Version, Name: req.Body.Name}
	if req.Body.Status != nil {
		s := string(*req.Body.Status)
		in.Status = &s
	}
	c, err := h.Svc.Update(ctx, req.OrgId, req.CustomerId, in, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.UpdateCustomer200JSONResponse(toGenCustomer(c)), nil
}

// DeleteCustomer implements gen.StrictServerInterface.
func (h *Handler) DeleteCustomer(ctx context.Context, req gen.DeleteCustomerRequestObject) (gen.DeleteCustomerResponseObject, error) {
	if err := h.Svc.Delete(ctx, req.OrgId, req.CustomerId, httpx.RequestIDFromContext(ctx)); err != nil {
		return nil, err
	}
	return gen.DeleteCustomer204Response{}, nil
}

// ListCustomerContacts implements gen.StrictServerInterface.
func (h *Handler) ListCustomerContacts(ctx context.Context, req gen.ListCustomerContactsRequestObject) (gen.ListCustomerContactsResponseObject, error) {
	items, err := h.Svc.ListContacts(ctx, req.OrgId, req.CustomerId)
	if err != nil {
		return nil, err
	}
	out := make([]gen.CustomerContact, 0, len(items))
	for _, c := range items {
		out = append(out, toGenContact(c))
	}
	return gen.ListCustomerContacts200JSONResponse{Items: out}, nil
}

// CreateCustomerContact implements gen.StrictServerInterface.
func (h *Handler) CreateCustomerContact(ctx context.Context, req gen.CreateCustomerContactRequestObject) (gen.CreateCustomerContactResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	body, err := json.Marshal(req.Body)
	if err != nil {
		return nil, err
	}
	var email *string
	if req.Body.Email != nil {
		e := string(*req.Body.Email)
		email = &e
	}
	in := ContactCreateInput{
		Name: req.Body.Name, Email: email, Phone: req.Body.Phone, Title: req.Body.Title,
	}
	if req.Body.IsPrimary != nil {
		in.IsPrimary = *req.Body.IsPrimary
	}
	c, _, err := h.Svc.CreateContact(ctx, req.OrgId, req.CustomerId, in,
		req.Params.IdempotencyKey, httpx.RequestIDFromContext(ctx), body)
	if err != nil {
		return nil, err
	}
	return gen.CreateCustomerContact201JSONResponse(toGenContact(c)), nil
}

// UpdateCustomerContact implements gen.StrictServerInterface.
func (h *Handler) UpdateCustomerContact(ctx context.Context, req gen.UpdateCustomerContactRequestObject) (gen.UpdateCustomerContactResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.Validation(apperr.FieldError{Field: "body", Message: "required"})
	}
	in := ContactUpdateInput{
		Name: req.Body.Name, Phone: req.Body.Phone, Title: req.Body.Title, IsPrimary: req.Body.IsPrimary,
	}
	if req.Body.Email != nil {
		e := string(*req.Body.Email)
		in.Email = &e
	}
	c, err := h.Svc.UpdateContact(ctx, req.OrgId, req.CustomerId, req.ContactId, in, httpx.RequestIDFromContext(ctx))
	if err != nil {
		return nil, err
	}
	return gen.UpdateCustomerContact200JSONResponse(toGenContact(c)), nil
}

// DeleteCustomerContact implements gen.StrictServerInterface.
func (h *Handler) DeleteCustomerContact(ctx context.Context, req gen.DeleteCustomerContactRequestObject) (gen.DeleteCustomerContactResponseObject, error) {
	if err := h.Svc.DeleteContact(ctx, req.OrgId, req.CustomerId, req.ContactId, httpx.RequestIDFromContext(ctx)); err != nil {
		return nil, err
	}
	return gen.DeleteCustomerContact204Response{}, nil
}

func toGenCustomer(c Customer) gen.Customer {
	return gen.Customer{
		Id:             c.ID,
		OrganizationId: c.OrganizationID,
		Name:           c.Name,
		Status:         gen.CustomerStatus(c.Status),
		Version:        c.Version,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
}

func toGenContact(c Contact) gen.CustomerContact {
	out := gen.CustomerContact{
		Id:             c.ID,
		OrganizationId: c.OrganizationID,
		CustomerId:     c.CustomerID,
		Name:           c.Name,
		Phone:          c.Phone,
		Title:          c.Title,
		IsPrimary:      c.IsPrimary,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
	if c.Email != nil && *c.Email != "" {
		e := openapi_types.Email(*c.Email)
		out.Email = &e
	}
	return out
}
