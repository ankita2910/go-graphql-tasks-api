package handler

import (
	"encoding/json"
	"net/http"

	"go-graphql-tasks/internal/service"
)
type CreateTaskRequest struct {
	Title string `json:"title"`
}
type TaskHandler struct {
	Service *service.TaskService
}
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	task, err := h.Service.CreateTask(r.Context(), req.Title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(task)
}