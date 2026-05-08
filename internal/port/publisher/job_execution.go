package publisher

import (
	"context"
)

// JobExecutionPublisher publishes job execution events to NATS.
type JobExecutionPublisher interface {
	PublishJobExecution(ctx context.Context, jobID string, payload map[string]interface{}) error
}


