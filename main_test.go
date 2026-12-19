package main

import (
	"encoding/json"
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

	contentType := response.Header.Get("Content-Type")
	expectedContentType := "application/json"

	if contentType != expectedContentType {
		t.Fatalf("expected content type %q, got %q", expectedContentType, contentType)
	}

	var body HealthResponse

	err := json.NewDecoder(response.Body).Decode(&body)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if body.Status != "ok" {
		t.Fatalf("expected status %q, got %q", "ok", body.Status)
	}

	if body.Message != "Task manager API is running" {
		t.Fatalf("unexpected message: %q", body.Message)
	}
}
