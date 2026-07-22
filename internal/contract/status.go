package contract

type Status string

const (
	StatusOpen      Status = "Open"
	StatusActive    Status = "Active"
	StatusCompleted Status = "Completed"
	StatusFailed    Status = "Failed"
)
