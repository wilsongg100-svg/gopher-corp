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

func (t *Ticket) Assign(workerID uuid.UUID) {
	t.AssignedWorker = &workerID
	t.Status = StatusInProgress
}

func (t *Ticket) Resolve() {
	t.Status = StatusDone
}
