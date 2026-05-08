package nats

const (
	streamName     = "JOB_EXECUTIONS"
	subjectName    = "job.executions"
	consumerName   = "worker-consumer"
	maxReplicas    = 1
	maxDeliveries  = 3
	ackWaitSeconds = 30
)

// JobExecutionEvent represents a job execution event.
type JobExecutionEvent struct {
	JobID   string                 `json:"job_id"`
	Payload map[string]interface{} `json:"payload"`
}


