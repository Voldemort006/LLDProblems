package validators

import (
	"fmt"
	"job_scheduler/domain"
)

type JobSchedulerValidator struct {
}

func NewJobSchedulerValidator() *JobSchedulerValidator {
	return &JobSchedulerValidator{}
}

func (jobSchedulerValidator *JobSchedulerValidator) Validate(tasks []*domain.Task) error {
	val := checkIfCycleExists(tasks)

	if val {
		return fmt.Errorf("job scheduler cycle exists")
	}

	return nil
}

func checkIfCycleExists(tasks []*domain.Task) bool {
	inDeg := make(map[int64]int)
	tasksQueue := make([]*domain.Task, 0)

	for _, task := range tasks {
		if _, ok := inDeg[task.Id]; !ok {
			inDeg[task.Id] = 0
		}

		for _, dep := range task.DependentTasks {
			if _, ok := inDeg[dep.Id]; !ok {
				inDeg[dep.Id] = 0
			}
			inDeg[dep.Id]++
		}
	}

	for _, task := range tasks {
		if inDeg[task.Id] == 0 {
			tasksQueue = append(tasksQueue, task)
		}
	}

	totalPopped := 0

	for {
		if len(tasksQueue) == 0 {
			break
		}

		frontTask := tasksQueue[0]

		tasksQueue = tasksQueue[1:]

		totalPopped++

		for _, dep := range frontTask.DependentTasks {
			inDeg[dep.Id]--

			if inDeg[dep.Id] == 0 {
				tasksQueue = append(tasksQueue, dep)
			}
		}
	}

	return !(totalPopped == len(tasks))
}
