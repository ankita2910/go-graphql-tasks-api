package repository

import (
	"context"
	"github.com/google/uuid"
	"go-graphql-tasks/internal/model"
)

type MemoryRepo struct {
	tasks []*model.Task
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{}
}

func (r *MemoryRepo) GetAll(ctx context.Context) ([]*model.Task, error) {
	return r.tasks, nil
}

func (r *MemoryRepo) Create(ctx context.Context, title string) (*model.Task, error) {
	task := &model.Task{
		ID:    uuid.NewString(),
		Title: title,
	}

	r.tasks = append(r.tasks, task)
	return task, nil
}

func (r *MemoryRepo) GetTasks(ctx context.Context) ([]*model.Task, error) {
	return r.tasks, nil
}