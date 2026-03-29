package main

import (
	"log"
	"net/http"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
    "github.com/99designs/gqlgen/graphql/handler/transport"
	"go-graphql-tasks/internal/graph"
	"go-graphql-tasks/internal/graph/generated"
	"go-graphql-tasks/internal/repository"
	"go-graphql-tasks/internal/service"
	resthandler "go-graphql-tasks/internal/handler"
)

func main() {

	// Repository
	repo := repository.NewMemoryRepo()

	// Service
	taskService := service.NewTaskService(repo)

	// GraphQL Resolver
	resolver := &graph.Resolver{
		TaskService: taskService,
	}

	// GraphQL Server
	srv := gqlhandler.New(
		generated.NewExecutableSchema(
			generated.Config{Resolvers: resolver},
		),
	)
    // Enable POST transport
    srv.AddTransport(transport.POST{})

    // Optional: add GET for Playground
    srv.AddTransport(transport.GET{})

	// REST Handler
	taskHandler := &resthandler.TaskHandler{
		Service: taskService,
	}

	// Routes
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)
	http.HandleFunc("/tasks", taskHandler.CreateTask)

	log.Println("server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}