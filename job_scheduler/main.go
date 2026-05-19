package main

import (
	"job_scheduler/domain"
	"job_scheduler/service"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	taskA := domain.Task{
		Name:    "Task A",
		Id:      1,
		JobTime: 3,
	}

	taskB := domain.Task{
		Name:    "Task B",
		Id:      2,
		JobTime: 5,
	}

	taskC := domain.Task{
		Name:    "Task C",
		Id:      3,
		JobTime: 2,
	}

	taskD := domain.Task{
		Name:           "Task D",
		Id:             4,
		JobTime:        4,
		DependentTasks: []*domain.Task{},
	}

	taskE := domain.Task{
		Name:           "Task E",
		Id:             5,
		JobTime:        4,
		DependentTasks: []*domain.Task{},
	}

	taskA.DependentTasks = []*domain.Task{&taskB, &taskC}
	taskC.DependentTasks = []*domain.Task{&taskD}
	tasks := []*domain.Task{&taskA, &taskB, &taskC, &taskD, &taskE}

	s := service.NewSchedulerService(tasks, 2)

	if s != nil {
		s.Run()
	}

}
