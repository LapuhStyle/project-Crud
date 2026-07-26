package tasks

import (
	"context"
	"project-crud/internal/models"
)

type TaskManipulation interface {
	MakeTask(ctx context.Context, userTask *TaskUP, data []byte) error
	UpdateStatus(ctx context.Context, taskId, statusId int) error
	TakeTasks(ctx context.Context, filt *models.TaskFilter) ([]models.TaskDetails, error)
}

type TaskUP struct {
	TypeId   int
	Payload  Payload
	Email    string
	UserId   int
	StatusId int
	TaskId   int
}

type Payload struct {
	Text string
}

type TaskInter struct {
	Ctx     context.Context
	Repo    TaskManipulation
	Payload string
	TaskId  int
}

type ReverseInter struct {
	Ctx     context.Context
	Repo    TaskManipulation
	Payload string
	TaskId  int
}

type Service struct {
	repo TaskManipulation
}

func NewService(repo TaskManipulation) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetTasks(ctx context.Context, filt *models.TaskFilter) ([]models.TaskDetails, error) {
	return s.repo.TakeTasks(ctx, filt)
}
