package domain

type Task struct {
	Name           string
	Id             int64
	JobTime        int64
	DependentTasks []*Task
}
