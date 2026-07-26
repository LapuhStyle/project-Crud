package tasks

import (
	"context"
	"errors"
	"project-crud/internal/models"
	"project-crud/internal/workers"
)

func (s *Service) TasksHub(ctx context.Context, userTask *TaskUP, goals chan<- workers.WorkerI) (int, int, error) {
	if err := s.MakeTask(ctx, userTask); err != nil {
		return 0, 0, err
	}

	var worker workers.WorkerI
	switch userTask.TypeId {
	case models.Uppercase:
		worker = &TaskInter{
			Ctx:     context.Background(),
			Repo:    s.repo,
			Payload: userTask.Payload.Text,
			TaskId:  userTask.TaskId,
		}
	case models.ReverseText:
		worker = &ReverseInter{
			Ctx:     context.Background(),
			Repo:    s.repo,
			Payload: userTask.Payload.Text,
			TaskId:  userTask.TaskId,
		}
	default:
		return 0, 0, errors.New("unknown task type")
	}

	goals <- worker
	return userTask.TaskId, models.Pending, nil
}
