package workers

import (
	"context"
	"log"
	"project-crud/internal/models"
	"sync"
	"time"
)

type TaskResult struct {
	Result   string
	Error    string
	StatusId int
	TaskId   int
	Err      error
	Attempts int
}

type WorkerI interface {
	DoTask() (TaskResult, error)
	// надо сделать общее название для всех
}

type TaskFinisher interface {
	FinishTask(ctx context.Context, result TaskResult) error
}

// Этот воркер будет запускаться в горутине. Читают все с одного канала goals
// Передаем интерфейс созданный в main. Который имеет метод для записи результатов в БД
func Worker(ctx context.Context, wg *sync.WaitGroup, finisher TaskFinisher, goals <-chan WorkerI) error {
	defer wg.Done()

	buffer := make(chan struct{}, models.MaxWorkers)
	waitG := sync.WaitGroup{}

	for {
		select {
		case <-ctx.Done():
			log.Println("server end live")
			waitG.Wait()
			return nil
		case work, ok := <-goals:
			if !ok {
				log.Println("chan close")
				waitG.Wait()
				return nil
			}
			select {
			case <-ctx.Done():
				waitG.Wait()
				return nil
			case buffer <- struct{}{}:

				waitG.Add(1)
				go func(v WorkerI) {
					defer waitG.Done()
					defer func() { <-buffer }()

					ctxWorker, cancel := context.WithTimeout(ctx, time.Duration(12*time.Second))
					defer cancel()

					result, err := v.DoTask()
					if err != nil {
						log.Println(err.Error())
						return
					}
					err = finisher.FinishTask(ctxWorker, result)
					if err != nil {
						log.Println(err.Error())
						return
					}
					//
				}(work)

			}
		}
	}
}
