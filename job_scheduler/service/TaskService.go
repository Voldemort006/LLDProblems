package service

import (
	"fmt"
	"job_scheduler/domain"
	"time"
)

type TaskService struct {
}

func NewTaskService() *TaskService {
	return &TaskService{}
}

func (ts *TaskService) ExecuteTasks(task *domain.Task, w int) error {
	currTime := time.Now()

	fmt.Printf("Starting task: %+v on worker: %+v at time: %+v\n", task.Id, w, currTime)

	time.Sleep(time.Duration(task.JobTime) * time.Second)

	fmt.Printf("Finishing task: %+v on worker: %+v and total time taken: %+v\n", task.Id, w, time.Since(currTime))

	return nil
}
