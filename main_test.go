package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRootHandlerReturnsOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	rootHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Body.String() != "OK" {
		t.Fatalf("expected body %q, got %q", "OK", recorder.Body.String())
	}
}
