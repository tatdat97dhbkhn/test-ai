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

func TestInfoHandlerReturnsDemoRepositoryMessage(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/info", nil)

	infoHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected Content-Type %q, got %q", "application/json", recorder.Header().Get("Content-Type"))
	}
	if recorder.Body.String() != `{"message":"This is a demo repository."}` {
		t.Fatalf("expected body %q, got %q", `{"message":"This is a demo repository."}`, recorder.Body.String())
	}
}
