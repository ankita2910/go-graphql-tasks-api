package service

import (
	"context"
	// "errors"
	"go-graphql-tasks/internal/model"
	"go-graphql-tasks/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}
func (s *TaskService) GetTasks(ctx context.Context) ([]*model.Task, error) {
	return s.repo.GetTasks(ctx)
}
func NewTaskService(r repository.TaskRepository) *TaskService {
	return &TaskService{repo: r}
}
func (s *TaskService) CreateTask(ctx context.Context, title string) (*model.Task, error) {
	return s.repo.Create(ctx, title)
}