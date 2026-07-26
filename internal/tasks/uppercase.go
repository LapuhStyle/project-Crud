package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"project-crud/internal/models"
	"project-crud/internal/workers"
	"strings"
)

// // main функция
//
//	func (s *Service) UpperCase(ctx context.Context, userTask *TaskUP, goals chan<- workers.WorkerI) (int, int, error) {
//		err := s.MakeTask(ctx, userTask)
//		if err != nil {
//			return 0, 0, err
//		}
//		// тут нужно передать задачу в воркер
//		// также надо отправить ответ о том, что задача принята
//		// result
//		// Мы отпраляем сразу же ответ о pending таски
//		// Результаты работы должны быть отправлены в другом хэндлере. Отдельный get запрос
//		task := TaskInter{
//			Ctx:     context.Background(),
//			Repo:    s.repo,
//			Payload: userTask.Payload.Text,
//			TaskId:  userTask.TaskId,
//		}
//		goals <- &task
//		return userTask.TaskId, models.Pending, nil
//	}
func (s *Service) MakeTask(ctx context.Context, userTask *TaskUP) error {
	data, err := json.Marshal(userTask.Payload.Text)
	if err != nil {
		log.Println(err.Error())
		return errors.New("Bad payload")
	}
	err = s.repo.MakeTask(ctx, userTask, data)
	if err != nil {
		return err
	}
	return nil
}

func (u *TaskInter) DoTask() (workers.TaskResult, error) {
	var err error
	err = u.Repo.UpdateStatus(u.Ctx, u.TaskId, models.Processing)
	if err != nil {
		log.Println(err.Error())
		return workers.TaskResult{}, models.ErrInternal
	}

	var att int
	var res string
	for i := 0; i <= models.MaxAttempts; i++ {
		if res != "" {
			break
		}
		res = upcase(u.Payload)
		att++
		if res == "" && i == models.MaxAttempts {
			err = errors.New("task func not work")
			break
		}
	}
	if err != nil {
		return workers.TaskResult{
			Result:   res,
			Error:    err.Error(),
			Attempts: att,
			StatusId: models.Failed,
			TaskId:   u.TaskId,
		}, err
	}

	return workers.TaskResult{
		Result:   res,
		StatusId: models.Done,
		Attempts: att,
		TaskId:   u.TaskId,
	}, nil
}

func upcase(payload string) string {
	payload = strings.TrimSpace(payload)

	result := strings.ToUpper(payload)
	return result
}
