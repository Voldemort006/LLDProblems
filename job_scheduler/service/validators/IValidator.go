package validators

import "job_scheduler/domain"

type IValidator interface {
	Validate(tasks []*domain.Task) error
}
