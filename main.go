package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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
	Completed bool `json:"completed"`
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
		rows, err := database.Query(
			r.Context(),
			`SELECT id, title, completed FROM tasks ORDER BY id`,
		)
		if err != nil {
			http.Error(w, "failed to fetch tasks", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		databaseTasks := []Task{}

		for rows.Next() {
			var task Task

			err := rows.Scan(&task.ID, &task.Title, &task.Completed)
			if err != nil {
				http.Error(w, "failed to read task", http.StatusInternalServerError)
				return
			}

			databaseTasks = append(databaseTasks, task)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "failed while reading tasks", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(databaseTasks)
		if err != nil {
			fmt.Println("Failed to encode database tasks:", err)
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
			ID:        nextTaskID,
			Title:     request.Title,
			Completed: false,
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

func taskByIDHandler(w http.ResponseWriter, r *http.Request) {
	idText := strings.TrimPrefix(r.URL.Path, "/tasks/")
	taskID, err := strconv.Atoi(idText)
	if err != nil {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var request UpdateTaskRequest

		err = json.NewDecoder(r.Body).Decode(&request)
		if err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		for index := range tasks {
			if tasks[index].ID == taskID {
				tasks[index].Completed = request.Completed

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(tasks[index])
				return
			}
		}

		http.Error(w, "task not found", http.StatusNotFound)

	case http.MethodDelete:
		for index := range tasks {
			if tasks[index].ID == taskID {
				tasks = append(tasks[:index], tasks[index+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		http.Error(w, "task not found", http.StatusNotFound)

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

	fmt.Println("Database connection successful")

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", taskByIDHandler)

	fmt.Println("Server is running on http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server failed:", err)
	}
}
