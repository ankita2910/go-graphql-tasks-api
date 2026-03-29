package graph

import (
	"context"
	"go-graphql-tasks/internal/service"
	"go-graphql-tasks/internal/model"
)
// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
    TaskService *service.TaskService
}

func (r *queryResolver) Tasks(ctx context.Context) ([]*model.Task, error) {

	tasks, err := r.TaskService.GetTasks(ctx)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}