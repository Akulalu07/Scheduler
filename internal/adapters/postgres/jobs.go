package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"scheduler/internal/port/repo"
)

var _ repo.Jobs = (*JobsRepo)(nil)

type JobsRepo struct {
	_ pgxpool.Pool
}

func NewJobsRepo( /*config*/ ) *JobsRepo {
	return &JobsRepo{}
}

func (r *JobsRepo) Create(ctx context.Context, job *repo.JobDTO) error {
	panic("not implemented")
}

func (r *JobsRepo) Read(ctx context.Context, jobID string) (*repo.JobDTO, error) {
	panic("not implemented")
}
