package repository

import (
	"context"
	"go-graphql-tasks/internal/model"
)

type TaskRepository interface {
	GetTasks(ctx context.Context) ([]*model.Task, error)
	Create(ctx context.Context, title string) (*model.Task, error)
}