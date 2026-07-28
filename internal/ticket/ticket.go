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
	StatusInReview   Status = "InReview"
	StatusInQA       Status = "InQA"
	StatusDone       Status = "Done"
)

var (
	ErrEmptyTitle    = errors.New("ticket title cannot be empty")
	ErrInvalidEffort = errors.New("effort hours must be greater than zero")
)

// Ticket is the basic unit of work a worker consumes. A Contract is made
// up of several Tickets; a worker chips away at EffortRemaining each tick
// until it hits zero.
type Ticket struct {
	ID             uuid.UUID
	ProjectName    string
	Title          string
	Priority       Priority
	Status         Status
	AssignedWorker *uuid.UUID

	EffortRequired  int
	EffortRemaining int
}

func NewTicket(projectName, title string, priority Priority, effortHours int) (*Ticket, error) {
	if title == "" {
		return nil, ErrEmptyTitle
	}
	if effortHours <= 0 {
		return nil, ErrInvalidEffort
	}

	return &Ticket{
		ID:          uuid.New(),
		ProjectName: projectName,
		Title:       title,
		Priority:    priority,
		Status:      StatusOpen,

		EffortRequired:  effortHours,
		EffortRemaining: effortHours,
	}, nil
}

func (t *Ticket) Assign(workerID uuid.UUID) {
	t.AssignedWorker = &workerID
	t.Status = StatusInProgress
}

// ApplyProgress reduces the remaining effort by amount and resolves the
// ticket once it reaches zero. Returns true if this call finished it.
func (t *Ticket) ApplyProgress(amount int) bool {
	if t.Status == StatusDone {
		return true
	}
	if amount <= 0 {
		return false
	}

	t.EffortRemaining -= amount
	if t.EffortRemaining <= 0 {
		t.EffortRemaining = 0
		t.Resolve()
		return true
	}
	return false
}

func (t *Ticket) Resolve() {
	t.Status = StatusDone
}
