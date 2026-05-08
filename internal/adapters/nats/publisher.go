package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"scheduler/internal/port/publisher"
)

var _ publisher.JobExecutionPublisher = (*JobExecutionPublisher)(nil)

// JobExecutionPublisher publishes job execution events to NATS.
type JobExecutionPublisher struct {
	nc *nats.Conn
	js jetstream.JetStream
}

// NewJobExecutionPublisher creates a new NATS job execution publisher.
func NewJobExecutionPublisher(natsURL string) (*JobExecutionPublisher, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("failed to create jetstream: %w", err)
	}

	// Create or get the stream
	stream, err := js.CreateStream(context.Background(), jetstream.StreamConfig{
		Name:      streamName,
		Subjects:  []string{subjectName},
		Retention: jetstream.WorkQueuePolicy,
		Storage:   jetstream.FileStorage,
		Replicas:  maxReplicas,
	})
	if err != nil {
		// Stream might already exist, try to get it
		stream, err = js.Stream(context.Background(), streamName)
		if err != nil {
			nc.Close()
			return nil, fmt.Errorf("failed to create or get stream: %w", err)
		}
	}
	_ = stream // Stream is created/retrieved, we don't need to keep it

	return &JobExecutionPublisher{
		nc: nc,
		js: js,
	}, nil
}

// PublishJobExecution publishes a job execution event to NATS.
func (p *JobExecutionPublisher) PublishJobExecution(ctx context.Context, jobID string, payload map[string]interface{}) error {
	event := JobExecutionEvent{
		JobID:   jobID,
		Payload: payload,
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	_, err = p.js.Publish(ctx, subjectName, data)
	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	return nil
}

// Close closes the NATS connection.
func (p *JobExecutionPublisher) Close() {
	if p.nc != nil {
		p.nc.Close()
	}
}

