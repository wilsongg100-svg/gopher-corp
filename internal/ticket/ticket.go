package ticket

import (
	"errors"

	"github.com/google/uuid"
)

type Priority string

const (
	PriorityLow      Priority = "Low"
	PriorityMedium   Priority = "Medium"
	PriorityHigh     Priority = "High"
	PriorityCritical Priority = "Critical"
)

type Status string

const (
	StatusOpen       Status = "Open"
	StatusInProgress Status = "InProgress"
	StatusDone       Status = "Done"
)

var ErrEmptyTitle = errors.New("ticket title cannot be empty")

// Ticket is a maintenance request tied to an already-delivered project.
type Ticket struct {
	ID             uuid.UUID
	ProjectName    string
	Title          string
	Priority       Priority
	Status         Status
	AssignedWorker *uuid.UUID
}

func NewTicket(projectName, title string, priority Priority) (*Ticket, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}

	return &Ticket{
		ID:          uuid.New(),
		ProjectName: projectName,
		Title:       title,
		Priority:    priority,
		Status:      StatusOpen,
	}, nil
}

// Assign hands the ticket to a worker and moves it into progress.
func (t *Ticket) Assign(workerID uuid.UUID) {
	t.AssignedWorker = &workerID
	t.Status = StatusInProgress
}

// Resolve marks the ticket as done.
func (t *Ticket) Resolve() {
	t.Status = StatusDone
}
