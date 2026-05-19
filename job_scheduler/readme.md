Job Scheduler

Domain
Task
    - Id
    - Name
    - JobTime
    - DependsOn []*Task
Service
SchedulerService
    - []*Task
    - TaskQueue - []*Tasks
    - NewSchedulerService([]*Task) -> map[Task]count
        put all tasks with 0 dependency into the queue
    - RunTasks()
        execute tasks that have 0 dependency from the queue
        update their dependency into the map
        if any job has 0 dependency now, add it into the queue
        finish when queue size is 0
    
        
    