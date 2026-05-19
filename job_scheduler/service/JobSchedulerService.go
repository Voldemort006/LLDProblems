package service

import (
	"fmt"
	"job_scheduler/domain"
	"job_scheduler/service/validators"
	"sync"
)

type SchedulerService struct {
	Tasks      []*domain.Task
	tasksQueue chan *domain.Task

	InDegree map[*domain.Task]int64
	mutex    sync.Mutex
	Workers  int

	TaskService           *TaskService
	jobSchedulerValidator validators.IValidator
}

func NewSchedulerService(tasks []*domain.Task, numWorkers int) *SchedulerService {
	ss := &SchedulerService{
		Tasks:                 tasks,
		InDegree:              make(map[*domain.Task]int64),
		tasksQueue:            make(chan *domain.Task, len(tasks)),
		Workers:               numWorkers,
		TaskService:           NewTaskService(),
		jobSchedulerValidator: validators.NewJobSchedulerValidator(),
	}

	err := ss.jobSchedulerValidator.Validate(tasks)

	if err != nil {
		fmt.Printf("Error: %+v\n", err)

		return nil
	}

	ss.InitDAG(tasks)

	return ss
}

func (ss *SchedulerService) InitDAG(tasks []*domain.Task) {
	for _, task := range tasks {
		if _, ok := ss.InDegree[task]; !ok {
			ss.InDegree[task] = 0
		}

		for _, dependentTask := range task.DependentTasks {
			if _, ok := ss.InDegree[dependentTask]; !ok {
				ss.InDegree[dependentTask] = 0
			}
			ss.InDegree[dependentTask] += 1
		}
	}

	for _, task := range tasks {
		if ss.InDegree[task] == 0 {
			ss.tasksQueue <- task
		}
	}
}

func (ss *SchedulerService) Run() {
	var wg sync.WaitGroup
	var workersWg sync.WaitGroup

	workersWg.Add(ss.Workers)
	wg.Add(len(ss.Tasks))

	for worker := 1; worker <= ss.Workers; worker++ {
		go func(w int) {
			defer workersWg.Done()

			for task := range ss.tasksQueue {
				t := task
				err := ss.TaskService.ExecuteTasks(t, w)

				if err != nil {
					fmt.Printf("Error: %+v executing task: %+v", err, t.Id)
				} else {
					ss.UpdateInDeg(t)
				}

				wg.Done()
			}
		}(worker)
	}

	go func() {
		wg.Wait()
		close(ss.tasksQueue)
	}()

	workersWg.Wait()

	fmt.Println("All workers finished")
}

func (ss *SchedulerService) UpdateInDeg(task *domain.Task) {
	for _, dependentTask := range task.DependentTasks {
		ss.mutex.Lock()

		ss.InDegree[dependentTask] -= 1

		if ss.InDegree[dependentTask] == 0 {
			ss.tasksQueue <- dependentTask
		}

		ss.mutex.Unlock()
	}
}
