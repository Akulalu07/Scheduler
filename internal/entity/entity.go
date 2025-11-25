package entity

type Job struct {
	ID       string
	Once     *string
	Interval *string
	Payload  map[string]interface{}
}
