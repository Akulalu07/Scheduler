package handlers

import (
	"context"
	"scheduler/internal/adapters/http/gen"
	"scheduler/internal/cases"
	"scheduler/internal/entity"
)

var _ gen.StrictServerInterface = (*Server)(nil)

func toEntityJob(job *gen.JobCreate) *entity.Job {
	if job == nil {
		return &entity.Job{
			Payload: make(map[string]interface{}),
		}
	}

	payload := make(map[string]interface{})
	if job.Payload != nil {
		payload = *job.Payload
	}

	return &entity.Job{
		Once:     job.Once,
		Interval: job.Interval,
		Payload:  payload,
	}
}

type Server struct {
	schedulerCase *cases.SchedulerCase
}

func NewServer(schCase *cases.SchedulerCase) *Server {
	return &Server{
		schedulerCase: schCase,
	}
}

// Create a new job
// (POST /jobs)
func (s *Server) PostJobs(ctx context.Context, request gen.PostJobsRequestObject) (gen.PostJobsResponseObject, error) {
	jobID, err := s.schedulerCase.Create(ctx, toEntityJob(request.Body))
	if err != nil {
		return nil, err // 500
	}

	return gen.PostJobs201JSONResponse(jobID), nil
}

// List jobs
// (GET /jobs)
func (s *Server) GetJobs(ctx context.Context, request gen.GetJobsRequestObject) (gen.GetJobsResponseObject, error) {
	panic("not implemented") // TODO: Implement
}

// Delete a job
// (DELETE /jobs/{job_id})
func (s *Server) DeleteJobsJobId(ctx context.Context, request gen.DeleteJobsJobIdRequestObject) (gen.DeleteJobsJobIdResponseObject, error) {
	panic("not implemented") // TODO: Implement
}

// Get job details
// (GET /jobs/{job_id})
func (s *Server) GetJobsJobId(ctx context.Context, request gen.GetJobsJobIdRequestObject) (gen.GetJobsJobIdResponseObject, error) {
	panic("not implemented") // TODO: Implement
}

// Get job executions
// (GET /jobs/{job_id}/executions)
func (s *Server) GetJobsJobIdExecutions(ctx context.Context, request gen.GetJobsJobIdExecutionsRequestObject) (gen.GetJobsJobIdExecutionsResponseObject, error) {
	panic("not implemented") // TODO: Implement
}
