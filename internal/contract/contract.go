package contract

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

var (
	ErrEmptyClient           = errors.New("client cannot be empty")
	ErrInvalidBudget         = errors.New("budget must be greater than zero")
	ErrInvalidDuration       = errors.New("duration must be greater than zero")
	ErrContractCompleted     = errors.New("contract already completed")
	ErrWorkerAlreadyAssigned = errors.New("worker already assigned")
)

type Requirement struct {
	Role  worker.Role
	Count int
}

type Contract struct {
	ID       uuid.UUID
	Client   string
	Category Category

	Budget         int
	AdvancePercent int

	DurationSeconds int
	ElapsedSeconds  int

	Requirements      []Requirement
	AssignedWorkerIDs []uuid.UUID

	Modifiers []Modifier
	Status    Status

	ReputationReward int

	MaintenanceHoursPerMonth int

	CreatedAt time.Time
	StartedAt time.Time
}

func NewContract(
	client string,
	category Category,
	budget int,
	durationSeconds int,
	requirements []Requirement,
) (*Contract, error) {
	if client == "" {
		return nil, ErrEmptyClient
	}

	if budget <= 0 {
		return nil, ErrInvalidBudget
	}

	if durationSeconds <= 0 {
		return nil, ErrInvalidDuration
	}

	return &Contract{
		ID:       uuid.New(),
		Client:   client,
		Category: category,

		Budget:          budget,
		AdvancePercent:  25,
		DurationSeconds: durationSeconds,
		ElapsedSeconds:  0,

		Requirements:      requirements,
		AssignedWorkerIDs: []uuid.UUID{},

		Modifiers: []Modifier{},
		Status:    StatusOpen,

		ReputationReward:         10,
		MaintenanceHoursPerMonth: 0,

		CreatedAt: time.Now(),
		StartedAt: time.Time{},
	}, nil
}

func (c *Contract) AssignWorker(workerID uuid.UUID) error {
	if c.Status == StatusCompleted {
		return ErrContractCompleted
	}

	// Avoid duplicate workers
	for _, id := range c.AssignedWorkerIDs {
		if id == workerID {
			return ErrWorkerAlreadyAssigned
		}
	}

	c.AssignedWorkerIDs = append(c.AssignedWorkerIDs, workerID)

	// First worker starts the contract
	if c.Status == StatusOpen {
		c.Status = StatusActive
		c.StartedAt = time.Now()
	}

	return nil
}
