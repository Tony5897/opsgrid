package httpx_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/platform/httpx"
)

func FuzzDecodeJSON(f *testing.F) {
	f.Add([]byte(`{"title":"ok"}`), "application/json")
	f.Add([]byte(`{"title":`), "application/json")
	f.Add([]byte(`{"title":"ok"}`), "text/plain")
	f.Add([]byte{}, "")

	f.Fuzz(func(t *testing.T, body []byte, contentType string) {
		_ = decodeFuzzBody(body, contentType, 1024)

		if code := apperr.CodeOf(decodeFuzzBody(body, "text/plain", 1024)); code != apperr.CodeUnsupportedMediaType {
			t.Fatalf("wrong content type returned %s, want %s", code, apperr.CodeUnsupportedMediaType)
		}
		oversized := []byte(`{"title":"this body is deliberately larger than the limit"}`)
		if code := apperr.CodeOf(decodeFuzzBody(oversized, "application/json", 16)); code != apperr.CodeRequestTooLarge {
			t.Fatalf("oversized body returned %s, want %s", code, apperr.CodeRequestTooLarge)
		}
	})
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
