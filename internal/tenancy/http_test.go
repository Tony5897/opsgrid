package tenancy

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/authz"
)

func TestPrincipalForOrg(t *testing.T) {
	t.Parallel()
	orgA := uuid.MustParse("01939a00-0001-7000-8000-000000000001")
	orgB := uuid.MustParse("01939a00-0002-7000-8000-000000000002")
	resolvedForA := context.WithValue(context.Background(), authzPrincipalKey{}, authz.Principal{
		UserID:         uuid.MustParse("01939a00-0000-7000-8000-0000000000aa"),
		OrganizationID: orgA,
		Role:           authz.RoleDispatcher,
	})

	cases := []struct {
		name string
		ctx  context.Context
		org  uuid.UUID
		want apperr.Code
	}{
		{"no principal", context.Background(), orgA, apperr.CodeAuthenticationRequired},
		{"different org fails closed", resolvedForA, orgB, apperr.CodeTenantNotFound},
		{"same org", resolvedForA, orgA, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, err := PrincipalForOrg(tc.ctx, tc.org)
			if tc.want == "" {
				if err != nil || p.OrganizationID != tc.org {
					t.Fatalf("got %+v, %v", p, err)
				}
				return
			}
			if got := apperr.CodeOf(err); got != tc.want {
				t.Fatalf("code %q, want %q (err %v)", got, tc.want, err)
			}
		})
	}
}
