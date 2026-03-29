// handlers/tasks.go
package handlers

import (
    "encoding/json"
    "net/http"
    "github.com/google/uuid"
    "go-graphql-tasks/models"
)

var tasks []models.Task

func CreateTask(w http.ResponseWriter, r *http.Request) {
    var t models.Task
    json.NewDecoder(r.Body).Decode(&t)
    t.ID = uuid.New().String()
    tasks = append(tasks, t)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(t)
}

func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("X-API-KEY") != "secret" {
            http.Error(w, "Forbidden", http.StatusForbidden)
            return
        }
        next.ServeHTTP(w, r)
    })
}