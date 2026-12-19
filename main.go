package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
type CreateTaskRequest struct {
	Title string `json:"title"`
}
type UpdateTaskRequest struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(HealthResponse{Status: "ok", Message: "Task manager API is running"})
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		search := strings.TrimSpace(r.URL.Query().Get("search"))
		sort := r.URL.Query().Get("sort")
		orderBy := "id ASC"
		switch sort {
		case "newest":
			orderBy = "id DESC"
		case "title":
			orderBy = "title ASC"
		}

		query := `SELECT id, title, completed FROM tasks`
		args := []any{}
		if search != "" {
			query += ` WHERE title ILIKE $1`
			args = append(args, "%"+search+"%")
		}
		query += " ORDER BY " + orderBy
		rows, err := database.Query(r.Context(), query, args...)
		if err != nil {
			http.Error(w, "failed to fetch tasks", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		result := make([]Task, 0)
		for rows.Next() {
			var task Task
			if err := rows.Scan(&task.ID, &task.Title, &task.Completed); err != nil {
				http.Error(w, "failed to read task", http.StatusInternalServerError)
				return
			}
			result = append(result, task)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "failed while reading tasks", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(result)
	case http.MethodPost:
		var request CreateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		request.Title = strings.TrimSpace(request.Title)
		if request.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		var task Task
		err := database.QueryRow(r.Context(), `INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, completed`, request.Title).Scan(&task.ID, &task.Title, &task.Completed)
		if err != nil {
			http.Error(w, "failed to create task", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(task)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func taskByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	taskID, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/tasks/"))
	if err != nil || taskID < 1 {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut:
		var request UpdateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		if request.Title == nil && request.Completed == nil {
			http.Error(w, "title or completed is required", http.StatusBadRequest)
			return
		}
		if request.Title != nil {
			title := strings.TrimSpace(*request.Title)
			if title == "" {
				http.Error(w, "title is required", http.StatusBadRequest)
				return
			}
			request.Title = &title
		}
		var task Task
		err := database.QueryRow(r.Context(), `
			UPDATE tasks
			SET title = COALESCE($1, title),
			    completed = COALESCE($2, completed)
			WHERE id = $3
			RETURNING id, title, completed`,
			request.Title, request.Completed, taskID,
		).Scan(&task.ID, &task.Title, &task.Completed)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "failed to update task", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(task)
	case http.MethodDelete:
		result, err := database.Exec(r.Context(), `DELETE FROM tasks WHERE id = $1`, taskID)
		if err != nil {
			http.Error(w, "failed to delete task", http.StatusInternalServerError)
			return
		}
		if result.RowsAffected() == 0 {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	var err error
	database, err = connectDatabase()
	if err != nil {
		fmt.Println("Database connection failed:", err)
		return
	}
	defer database.Close()

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", taskByIDHandler)
	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server is running on http://localhost:" + port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Println("Server failed:", err)
	}
}
