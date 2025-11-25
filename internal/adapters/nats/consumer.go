package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// JobExecutionConsumer consumes job execution events from NATS.
type JobExecutionConsumer struct {
	nc       *nats.Conn
	js       jetstream.JetStream
	consumer jetstream.Consumer
}

// NewJobExecutionConsumer creates a new NATS job execution consumer.
func NewJobExecutionConsumer(natsURL string) (*JobExecutionConsumer, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("failed to create jetstream: %w", err)
	}

	// Get or create the stream
	stream, err := js.Stream(context.Background(), streamName)
	if err != nil {
		// Stream might not exist yet, create it
		stream, err = js.CreateStream(context.Background(), jetstream.StreamConfig{
			Name:      streamName,
			Subjects:  []string{subjectName},
			Retention: jetstream.WorkQueuePolicy,
			Storage:   jetstream.FileStorage,
			Replicas:  maxReplicas,
		})
		if err != nil {
			nc.Close()
			return nil, fmt.Errorf("failed to create or get stream: %w", err)
		}
	}

	// Create or get the consumer
	consumer, err := stream.CreateOrUpdateConsumer(context.Background(), jetstream.ConsumerConfig{
		Name:          consumerName,
		Durable:      consumerName,
		FilterSubject: subjectName,
		AckPolicy:    jetstream.AckExplicitPolicy,
		AckWait:      ackWaitSeconds * 1_000_000_000, // nanoseconds
		MaxDeliver:   maxDeliveries,
	})
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("failed to create consumer: %w", err)
	}

	return &JobExecutionConsumer{
		nc:       nc,
		js:       js,
		consumer: consumer,
	}, nil
}

// Consume starts consuming job execution events and calls the handler for each event.
func (c *JobExecutionConsumer) Consume(ctx context.Context, handler func(ctx context.Context, event JobExecutionEvent) error) error {
	msgs, err := c.consumer.Messages()
	if err != nil {
		return fmt.Errorf("failed to get messages: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := msgs.Next()
			if err != nil {
				log.Printf("Error getting next message: %v", err)
				continue
			}

			var event JobExecutionEvent
			if err := json.Unmarshal(msg.Data(), &event); err != nil {
				log.Printf("Error unmarshaling event: %v", err)
				if ackErr := msg.Nak(); ackErr != nil {
					log.Printf("Error nacking message: %v", ackErr)
				}
				continue
			}

			// Process the event
			if err := handler(ctx, event); err != nil {
				log.Printf("Error processing event: %v", err)
				if ackErr := msg.Nak(); ackErr != nil {
					log.Printf("Error nacking message: %v", ackErr)
				}
				continue
			}

			// Acknowledge the message
			if err := msg.Ack(); err != nil {
				log.Printf("Error acknowledging message: %v", err)
			}
		}
	}
}

// Close closes the NATS connection.
func (c *JobExecutionConsumer) Close() {
	if c.nc != nil {
		c.nc.Close()
	}
}

