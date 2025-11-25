package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"scheduler/internal/adapters/nats"
)

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	consumer, err := nats.NewJobExecutionConsumer(natsURL)
	if err != nil {
		log.Fatalf("Failed to create NATS consumer: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		consumer.Close()
	}()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down worker...")
		cancel()
	}()

	log.Println("Worker started, consuming job executions...")

	// Start consuming
	if err := consumer.Consume(ctx, handleJobExecution); err != nil {
		log.Fatalf("Error consuming messages: %v", err)
	}
}

func handleJobExecution(ctx context.Context, event nats.JobExecutionEvent) error {
	log.Printf("Processing job execution: job_id=%s, payload=%+v", event.JobID, event.Payload)

	// No-op worker: just log the execution
	// In a real implementation, this would execute the actual job logic
	log.Printf("Job %s executed successfully (no-op)", event.JobID)

	return nil
}

