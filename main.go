package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type CreateTaskRequest struct {
	Title string `json:"title"`
}

var tasks = []Task{}
var nextTaskID = 1

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:  "ok",
		Message: "Task manager API is running",
	}

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		fmt.Println("Failed to encode response:", err)
	}
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		err := json.NewEncoder(w).Encode(tasks)
		if err != nil {
			fmt.Println("Failed to encode tasks:", err)
		}

	case http.MethodPost:
		var request CreateTaskRequest

		err := json.NewDecoder(r.Body).Decode(&request)
		if err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(request.Title) == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}

		task := Task{
			ID:    nextTaskID,
			Title: request.Title,
		}

		nextTaskID++
		tasks = append(tasks, task)

		w.WriteHeader(http.StatusCreated)

		err = json.NewEncoder(w).Encode(task)
		if err != nil {
			fmt.Println("Failed to encode task:", err)
		}

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/tasks", tasksHandler)

	fmt.Println("Server is running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server failed:", err)
	}
}
