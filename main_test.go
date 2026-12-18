package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()

	healthHandler(responseRecorder, request)

	response := responseRecorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.StatusCode)
	}

	expectedBody := "Task manager API is running\n"
	actualBody := responseRecorder.Body.String()

	if actualBody != expectedBody {
		t.Fatalf("expected body %q, got %q", expectedBody, actualBody)
	}
}
