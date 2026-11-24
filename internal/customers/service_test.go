package customers_test

import (
	"testing"

	"github.com/Tony5897/opsgrid/internal/customers"
	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/clock"
	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

func TestClampLimitUsedByServiceDefaults(t *testing.T) {
	t.Parallel()
	if got := pagination.ClampLimit(nil); got != 50 {
		t.Fatalf("default limit = %d", got)
	}
	n := 200
	if got := pagination.ClampLimit(&n); got != 100 {
		t.Fatalf("max limit = %d", got)
	}
}

func TestCreateRequiresPrincipal(t *testing.T) {
	t.Parallel()
	svc := customers.New(nil, clock.Real{}, []byte("01234567890123456789012345678901"))
	_, _, err := svc.Create(t.Context(), [16]byte{}, customers.CreateInput{Name: "Acme"}, "k", "req", []byte(`{}`))
	if apperr.CodeOf(err) != apperr.CodeAuthenticationRequired {
		t.Fatalf("err = %v, want AUTHENTICATION_REQUIRED", err)
	}
}

func TestNewWiresAuthorizer(t *testing.T) {
	t.Parallel()
	svc := customers.New(nil, nil, []byte("secret-key-32-bytes-long!!!!!!!!"))
	if svc == nil {
		t.Fatal("New returned nil")
	}
}
