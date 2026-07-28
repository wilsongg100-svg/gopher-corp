package contract

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

var (
	ErrEmptyClient           = errors.New("client cannot be empty")
	ErrInvalidBudget         = errors.New("budget must be greater than zero")
	ErrInvalidDuration       = errors.New("duration must be greater than zero")
	ErrEmptyRequirements     = errors.New("requirements cannot be empty")
	ErrContractCompleted     = errors.New("contract already completed")
	ErrContractNotActive     = errors.New("contract is not active")
	ErrContractNotOpen       = errors.New("contract is not open")
	ErrWorkerAlreadyAssigned = errors.New("worker already assigned")
	ErrMaxWorkersReached     = errors.New("contract worker limit reached")
	ErrMaxWorkersNotReached  = errors.New("contract worker limit not reached")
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

	Tickets []*ticket.Ticket

	Modifiers []Modifier
	Status    Status

	ReputationReward         int
	MaintenanceHoursPerMonth int

	CreatedAt   time.Time
	StartedAt   time.Time
	CompletedAt time.Time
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
	if len(requirements) == 0 {
		return nil, ErrEmptyRequirements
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
		AssignedWorkerIDs: make([]uuid.UUID, 0),
		Tickets:           make([]*ticket.Ticket, 0),

		Modifiers: make([]Modifier, 0),
		Status:    StatusOpen,

		ReputationReward:         10,
		MaintenanceHoursPerMonth: 0,

		CreatedAt: time.Now(),
	}, nil
}

func (c *Contract) TotalRequiredWorkers() int {
	total := 0
	for _, req := range c.Requirements {
		total += req.Count
	}
	return total
}

func (c *Contract) AssignWorker(workerID uuid.UUID) error {
	if c.Status == StatusCompleted || c.Status == StatusFailed {
		return ErrContractCompleted
	}

	if slices.Contains(c.AssignedWorkerIDs, workerID) {
		return ErrWorkerAlreadyAssigned
	}

	if len(c.AssignedWorkerIDs) >= c.TotalRequiredWorkers() {
		return ErrMaxWorkersReached
	}

	c.AssignedWorkerIDs = append(c.AssignedWorkerIDs, workerID)
	return nil
}

func (c *Contract) Start() error {
	if c.Status != StatusOpen {
		return ErrContractNotOpen
	}
	if len(c.AssignedWorkerIDs) != c.TotalRequiredWorkers() {
		return ErrMaxWorkersNotReached
	}
	c.Status = StatusActive
	c.StartedAt = time.Now()
	return nil
}

func (c *Contract) AddTicket(t *ticket.Ticket) {
	c.Tickets = append(c.Tickets, t)
}

func (c *Contract) AllTicketsDone() bool {
	if len(c.Tickets) == 0 {
		return false
	}
	for _, t := range c.Tickets {
		if t.Status != ticket.StatusDone {
			return false
		}
	}
	return true
}

func (c *Contract) Tick(deltaSeconds int) bool {
	if c.Status != StatusActive {
		return false
	}

	c.ElapsedSeconds += deltaSeconds
	if c.ElapsedSeconds >= c.DurationSeconds {
		c.ElapsedSeconds = c.DurationSeconds
		return true
	}

	return false
}

func (c *Contract) Fail() error {
	if c.Status != StatusActive {
		return ErrContractNotActive
	}
	c.Status = StatusFailed
	return nil
}

func (c *Contract) Done() error {
	if c.Status != StatusActive {
		return ErrContractNotActive
	}
	c.Status = StatusCompleted
	c.CompletedAt = time.Now()
	return nil
}

func (c *Contract) IsOnMaintenance() bool {
	return c.Status == StatusCompleted && c.MaintenanceHoursPerMonth > 0
}
