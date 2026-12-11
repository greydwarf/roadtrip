package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"roadtrip/internal/httpapi"
)

func TestHealthEndpoint(t *testing.T) {
	response := httptest.NewRecorder()
	httpapi.NewHandler(func(_ context.Context) error { return nil }).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	if got := response.Body.String(); got != `{"status":"ok"}` {
		t.Fatalf("body = %q, want JSON health response", got)
	}
}
