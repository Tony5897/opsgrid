package pagination_test

import (
	"strings"
	"testing"

	"github.com/Tony5897/opsgrid/internal/platform/pagination"
)

func TestCursorRoundTrip(t *testing.T) {
	t.Parallel()
	secret := []byte("test-cursor-secret-32bytes-long!!")
	in := pagination.Payload{
		SortKeyValues: []any{"2026-10-17T00:00:00Z", float64(3)},
		ID:            "01939a2e-7c4a-7000-8000-000000000001",
		SortSpec:      "created_at_desc",
	}
	cur, err := pagination.Encode(secret, in)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if cur == "" || !strings.Contains(cur, ".") {
		t.Fatalf("Encode returned unexpected token %q", cur)
	}
	out, err := pagination.Decode(secret, cur)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if out.ID != in.ID || out.SortSpec != in.SortSpec {
		t.Fatalf("Decode payload mismatch: got %+v want %+v", out, in)
	}
	if len(out.SortKeyValues) != len(in.SortKeyValues) {
		t.Fatalf("SortKeyValues len = %d, want %d", len(out.SortKeyValues), len(in.SortKeyValues))
	}
}

func TestCursorRejectsTamper(t *testing.T) {
	t.Parallel()
	secret := []byte("test-cursor-secret-32bytes-long!!")
	cur, err := pagination.Encode(secret, pagination.Payload{
		SortKeyValues: []any{"a"},
		ID:            "01939a2e-7c4a-7000-8000-000000000002",
		SortSpec:      "name_asc",
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// Flip a character in the payload segment.
	dot := strings.IndexByte(cur, '.')
	tampered := cur[:dot-1] + flip(cur[dot-1]) + cur[dot:]
	if _, err := pagination.Decode(secret, tampered); err == nil {
		t.Fatal("Decode accepted tampered payload")
	}

	// Flip a character in the MAC segment.
	tamperedSig := cur[:len(cur)-1] + flip(cur[len(cur)-1])
	if _, err := pagination.Decode(secret, tamperedSig); err == nil {
		t.Fatal("Decode accepted tampered MAC")
	}

	// Wrong secret.
	if _, err := pagination.Decode([]byte("other-secret-not-the-same!!!!"), cur); err == nil {
		t.Fatal("Decode accepted wrong secret")
	}

	// Malformed (no separator).
	if _, err := pagination.Decode(secret, "not-a-cursor"); err == nil {
		t.Fatal("Decode accepted malformed cursor")
	}
}

func TestCursorRejectsEmptySecret(t *testing.T) {
	t.Parallel()
	if _, err := pagination.Encode(nil, pagination.Payload{ID: "x"}); err == nil {
		t.Fatal("Encode accepted empty secret")
	}
	if _, err := pagination.Decode(nil, "a.b"); err == nil {
		t.Fatal("Decode accepted empty secret")
	}
}

func flip(b byte) string {
	if b == 'A' {
		return "B"
	}
	return "A"
}
