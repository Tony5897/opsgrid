package httpx_test

import (
	"bytes"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
)

func FuzzDecodeJSON(f *testing.F) {
	f.Add([]byte(`{"title":"ok"}`), "application/json")
	f.Add([]byte(`{"title":`), "application/json")
	f.Add([]byte(`{"title":"ok"}`), "text/plain")
	f.Add([]byte{}, "")
	f.Add([]byte(`{"extra":true}`), "application/json")
	f.Add([]byte(`{"title":"ok"} {}`), "application/json")

	f.Fuzz(func(t *testing.T, body []byte, contentType string) {
		err := decodeFuzzBody(body, contentType, 1024)
		if contentType != "" {
			mediaType, _, parseErr := mime.ParseMediaType(contentType)
			if parseErr != nil || mediaType != "application/json" {
				if code := apperr.CodeOf(err); code != apperr.CodeUnsupportedMediaType {
					t.Fatalf("unsupported media type returned %s", code)
				}
				return
			}
		}

		if len(body) <= 1024 {
			if wantValid := validFuzzBody(body); (err == nil) != wantValid {
				t.Fatalf("single-value validation: got %v, want valid=%t", err, wantValid)
			}
		} else if err == nil {
			t.Fatal("accepted body over the limit")
		}

		oversized := []byte(`{"title":"this body is deliberately larger than the limit"}`)
		if code := apperr.CodeOf(decodeFuzzBody(oversized, "application/json", 16)); code != apperr.CodeRequestTooLarge {
			t.Fatalf("oversized body returned %s, want %s", code, apperr.CodeRequestTooLarge)
		}
	})
}

func validFuzzBody(body []byte) bool {
	if !json.Valid(body) {
		return false
	}
	trimmed := bytes.TrimSpace(body)
	if bytes.Equal(trimmed, []byte("null")) {
		return true // The current struct decoder accepts top-level null.
	}
	if trimmed[0] != '{' {
		return false
	}
	// Check each member separately so duplicate keys cannot hide an earlier
	// member with the wrong type.
	dec := json.NewDecoder(bytes.NewReader(body))
	if _, err := dec.Token(); err != nil {
		return false
	}
	for dec.More() {
		key, err := dec.Token()
		name, ok := key.(string)
		if err != nil || !ok || !strings.EqualFold(name, "title") {
			return false
		}
		var title string
		if err := dec.Decode(&title); err != nil {
			return false
		}
	}
	return true
}

func decodeFuzzBody(body []byte, contentType string, limit int64) error {
	type input struct {
		Title string `json:"title"`
	}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	req.Body = http.MaxBytesReader(recorder, req.Body, limit)
	var dst input
	return httpx.DecodeJSON(req, &dst)
}
