package cases

import (
	"context"

	"github.com/google/uuid"

	"scheduler/internal/entity"
	"scheduler/internal/port/publisher"
	"scheduler/internal/port/repo"
)

type SchedulerCase struct {
	jobsRepo   repo.Jobs
	publisher  publisher.JobExecutionPublisher
}

func NewSchedulerCase(jobsRepo repo.Jobs, pub publisher.JobExecutionPublisher) *SchedulerCase {
	return &SchedulerCase{
		jobsRepo:  jobsRepo,
		publisher: pub,
	}
}

func (s *SchedulerCase) Create(ctx context.Context, job *entity.Job) (string, error) {
	job.ID = uuid.NewString()

	if err := s.jobsRepo.Create(ctx, &repo.JobDTO{}); err != nil {
		return "", err
	}

	// Publish job execution event to NATS
	if err := s.publisher.PublishJobExecution(ctx, job.ID, job.Payload); err != nil {
		// Log error but don't fail the job creation
		// In production, you might want to handle this differently
		return job.ID, nil
	}

	return job.ID, nil
}
