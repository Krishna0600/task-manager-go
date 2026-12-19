package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setupTestDatabase(t *testing.T) {
	t.Helper()
	testDatabase, err := connectDatabase()
	if err != nil {
		t.Skipf("PostgreSQL is not available: %v", err)
	}
	database = testDatabase
	t.Cleanup(func() { database.Close() })
	if _, err := database.Exec(context.Background(), "TRUNCATE tasks RESTART IDENTITY"); err != nil {
		t.Fatalf("failed to reset tasks table: %v", err)
	}
}

func TestHealthHandler(t *testing.T) {
	responseRecorder := httptest.NewRecorder()
	healthHandler(responseRecorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, responseRecorder.Code)
	}
	var body HealthResponse
	if err := json.NewDecoder(responseRecorder.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("expected status %q, got %q", "ok", body.Status)
	}
}

func TestTaskCRUDUsesDatabase(t *testing.T) {
	setupTestDatabase(t)

	createRequest := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"Learn Go"}`))
	createResponse := httptest.NewRecorder()
	tasksHandler(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected create status %d, got %d", http.StatusCreated, createResponse.Code)
	}
	var created Task
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("failed to decode create response: %v", err)
	}
	if created.ID != 1 || created.Title != "Learn Go" || created.Completed {
		t.Fatalf("unexpected created task: %+v", created)
	}

	updateRequest := httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(`{"completed":true}`))
	updateResponse := httptest.NewRecorder()
	taskByIDHandler(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("expected update status %d, got %d", http.StatusOK, updateResponse.Code)
	}
	var updated Task
	if err := json.NewDecoder(updateResponse.Body).Decode(&updated); err != nil {
		t.Fatalf("failed to decode update response: %v", err)
	}
	if !updated.Completed {
		t.Fatal("expected task to be completed")
	}

	listResponse := httptest.NewRecorder()
	tasksHandler(listResponse, httptest.NewRequest(http.MethodGet, "/tasks", nil))
	var listed []Task
	if err := json.NewDecoder(listResponse.Body).Decode(&listed); err != nil {
		t.Fatalf("failed to decode list response: %v", err)
	}
	if len(listed) != 1 || !listed[0].Completed {
		t.Fatalf("unexpected list response: %+v", listed)
	}

	deleteResponse := httptest.NewRecorder()
	taskByIDHandler(deleteResponse, httptest.NewRequest(http.MethodDelete, "/tasks/1", nil))
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("expected delete status %d, got %d", http.StatusNoContent, deleteResponse.Code)
	}
}

func TestCreateTaskRequiresTitle(t *testing.T) {
	setupTestDatabase(t)
	response := httptest.NewRecorder()
	tasksHandler(response, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"   "}`)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestTaskNotFound(t *testing.T) {
	setupTestDatabase(t)
	response := httptest.NewRecorder()
	taskByIDHandler(response, httptest.NewRequest(http.MethodDelete, "/tasks/999", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}
}

func TestUpdateTaskTitle(t *testing.T) {
	setupTestDatabase(t)

	createResponse := httptest.NewRecorder()
	tasksHandler(createResponse, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"Old title"}`)))
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected create status %d, got %d", http.StatusCreated, createResponse.Code)
	}

	updateResponse := httptest.NewRecorder()
	taskByIDHandler(updateResponse, httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(`{"title":"New title"}`)))
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("expected update status %d, got %d", http.StatusOK, updateResponse.Code)
	}

	var updated Task
	if err := json.NewDecoder(updateResponse.Body).Decode(&updated); err != nil {
		t.Fatalf("failed to decode update response: %v", err)
	}
	if updated.Title != "New title" {
		t.Fatalf("expected updated title %q, got %q", "New title", updated.Title)
	}
	if updated.Completed {
		t.Fatal("title update should preserve the completion state")
	}
}

func TestUpdateTaskRequiresTitleOrCompleted(t *testing.T) {
	setupTestDatabase(t)

	emptyTitleResponse := httptest.NewRecorder()
	taskByIDHandler(emptyTitleResponse, httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(`{"title":"   "}`)))
	if emptyTitleResponse.Code != http.StatusBadRequest {
		t.Fatalf("expected empty title status %d, got %d", http.StatusBadRequest, emptyTitleResponse.Code)
	}

	emptyBodyResponse := httptest.NewRecorder()
	taskByIDHandler(emptyBodyResponse, httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(`{}`)))
	if emptyBodyResponse.Code != http.StatusBadRequest {
		t.Fatalf("expected empty update status %d, got %d", http.StatusBadRequest, emptyBodyResponse.Code)
	}
}

func TestSearchAndSortTasks(t *testing.T) {
	setupTestDatabase(t)

	for _, title := range []string{"Learn Go", "Buy groceries", "Learn PostgreSQL"} {
		response := httptest.NewRecorder()
		tasksHandler(response, httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"`+title+`"}`)))
		if response.Code != http.StatusCreated {
			t.Fatalf("expected create status %d, got %d", http.StatusCreated, response.Code)
		}
	}

	searchResponse := httptest.NewRecorder()
	tasksHandler(searchResponse, httptest.NewRequest(http.MethodGet, "/tasks?search=learn&sort=title", nil))
	if searchResponse.Code != http.StatusOK {
		t.Fatalf("expected search status %d, got %d", http.StatusOK, searchResponse.Code)
	}

	var searched []Task
	if err := json.NewDecoder(searchResponse.Body).Decode(&searched); err != nil {
		t.Fatalf("failed to decode search response: %v", err)
	}
	if len(searched) != 2 {
		t.Fatalf("expected 2 matching tasks, got %+v", searched)
	}
	if searched[0].Title != "Learn Go" || searched[1].Title != "Learn PostgreSQL" {
		t.Fatalf("unexpected title sort: %+v", searched)
	}

	newestResponse := httptest.NewRecorder()
	tasksHandler(newestResponse, httptest.NewRequest(http.MethodGet, "/tasks?sort=newest", nil))
	var newest []Task
	if err := json.NewDecoder(newestResponse.Body).Decode(&newest); err != nil {
		t.Fatalf("failed to decode newest response: %v", err)
	}
	if len(newest) != 3 || newest[0].Title != "Learn PostgreSQL" {
		t.Fatalf("unexpected newest sort: %+v", newest)
	}
}
