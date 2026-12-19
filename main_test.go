package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

	var body HealthResponse

	err := json.NewDecoder(response.Body).Decode(&body)
	if err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if body.Status != "ok" {
		t.Fatalf("expected status %q, got %q", "ok", body.Status)
	}
}

func TestCreateTask(t *testing.T) {
	tasks = []Task{}
	nextTaskID = 1

	requestBody := `{"title":"Learn Go"}`
	request := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()

	tasksHandler(responseRecorder, request)

	response := responseRecorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, response.StatusCode)
	}

	var task Task

	err := json.NewDecoder(response.Body).Decode(&task)
	if err != nil {
		t.Fatalf("failed to decode task response: %v", err)
	}

	if task.ID != 1 {
		t.Fatalf("expected task ID 1, got %d", task.ID)
	}

	if task.Title != "Learn Go" {
		t.Fatalf("expected title %q, got %q", "Learn Go", task.Title)
	}
}

func TestUpdateTask(t *testing.T) {
	tasks = []Task{
		{
			ID:        1,
			Title:     "Learn Go",
			Completed: false,
		},
	}

	requestBody := `{"completed":true}`
	request := httptest.NewRequest(
		http.MethodPut,
		"/tasks/1",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()

	taskByIDHandler(responseRecorder, request)

	response := responseRecorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.StatusCode)
	}

	var task Task

	err := json.NewDecoder(response.Body).Decode(&task)
	if err != nil {
		t.Fatalf("failed to decode task response: %v", err)
	}

	if task.ID != 1 {
		t.Fatalf("expected task ID 1, got %d", task.ID)
	}

	if !task.Completed {
		t.Fatal("expected task to be completed")
	}
}

func TestDeleteTask(t *testing.T) {
	tasks = []Task{
		{
			ID:        1,
			Title:     "Learn Go",
			Completed: false,
		},
	}

	request := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/1",
		nil,
	)

	responseRecorder := httptest.NewRecorder()

	taskByIDHandler(responseRecorder, request)

	response := responseRecorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.StatusCode)
	}

	if len(tasks) != 0 {
		t.Fatalf("expected no tasks, got %d", len(tasks))
	}
}
