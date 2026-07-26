package tasks

import (
	"errors"
	"log"
	"project-crud/internal/models"
	"project-crud/internal/workers"
)

func (r *ReverseInter) DoTask() (workers.TaskResult, error) {
	var err error
	if err := r.Repo.UpdateStatus(r.Ctx, r.TaskId, models.Processing); err != nil {
		log.Println(err.Error())
		return workers.TaskResult{}, models.ErrInternal
	}

	var att int
	var runes []rune
	for i := 0; i <= models.MaxAttempts; i++ {
		if len(runes) != 0 {
			break
		}
		runes = reverse(r.Payload)
		att++
		if len(runes) == 0 && i == models.MaxAttempts {
			err = errors.New("task func not work")
			break
		}
	}
	if err != nil {
		return workers.TaskResult{
			Result:   string(runes),
			Error:    err.Error(),
			Attempts: att,
			StatusId: models.Failed,
			TaskId:   r.TaskId,
		}, err
	}

	return workers.TaskResult{
		Result:   string(runes),
		TaskId:   r.TaskId,
		StatusId: models.Done,
		Attempts: 1,
	}, nil
}

///

func reverse(payload string) []rune {
	runes := []rune(payload)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return runes
}
