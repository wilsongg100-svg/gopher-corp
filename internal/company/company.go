package company

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

var (
	ErrEmptyName          = errors.New("company name cannot be empty")
	ErrNegativeCash       = errors.New("company cash cannot be negative")
	ErrInvalidOfficeLevel = errors.New("invalid office level")
	ErrContractNotFound   = errors.New("contract not found")
	ErrWorkerNotFound     = errors.New("worker not found in company")
	ErrWorkerAlreadyHired = errors.New("worker is already hired")
	ErrNilWorker          = errors.New("cannot hire nil worker")
)

type Company struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`

	Cash          int                       `json:"cash"`
	Reputation    map[contract.Category]int `json:"reputation"`
	TechnicalDebt int                       `json:"technical_debt"`
	OfficeLevel   OfficeLevel               `json:"office_level"`

	Workers []*worker.Worker `json:"workers"`

	OpenContracts   []*contract.Contract `json:"open_contracts"`
	ActiveContracts []*contract.Contract `json:"active_contracts"`
	OldContracts    []*contract.Contract `json:"old_contracts"`

	OpenTickets []*ticket.Ticket `json:"open_tickets"`

	FoundedAt time.Time `json:"founded_at"`
}

func NewCompany(
	name string,
	cash int,
	officeLevel OfficeLevel,
	workers []*worker.Worker,
) (*Company, error) {
	if name == "" {
		return nil, ErrEmptyName
	}

	if cash < 0 {
		return nil, ErrNegativeCash
	}

	if !officeLevel.IsValid() {
		return nil, ErrInvalidOfficeLevel
	}

	if workers == nil {
		workers = make([]*worker.Worker, 0)
	}

	for _, w := range workers {
		if w == nil {
			return nil, ErrNilWorker
		}
	}

	return &Company{
		ID:   uuid.New(),
		Name: name,

		Cash:          cash,
		TechnicalDebt: 0,
		OfficeLevel:   officeLevel,

		Reputation: map[contract.Category]int{
			contract.CategoryStartup:    0,
			contract.CategoryCorporate:  0,
			contract.CategoryGovernment: 0,
			contract.CategoryOpenSource: 0,
		},

		Workers: workers,

		OpenContracts:   make([]*contract.Contract, 0),
		ActiveContracts: make([]*contract.Contract, 0),
		OldContracts:    make([]*contract.Contract, 0),
		OpenTickets:     make([]*ticket.Ticket, 0),

		FoundedAt: time.Now().UTC(),
	}, nil
}

func (o OfficeLevel) IsValid() bool {
	switch o {
	case OfficeGarage, OfficeCoworking, OfficeCampus, OfficeOwn:
		return true
	default:
		return false
	}
}

// --- Operações de Contratos ---

func (c *Company) AcceptContract(contractID uuid.UUID) error {
	index := -1
	for i, ctr := range c.OpenContracts {
		if ctr != nil && ctr.ID == contractID {
			index = i
			break
		}
	}

	if index == -1 {
		return ErrContractNotFound
	}

	ctr := c.OpenContracts[index]

	if err := ctr.Start(); err != nil {
		return fmt.Errorf("cannot start contract: %w", err)
	}

	c.OpenContracts = append(c.OpenContracts[:index], c.OpenContracts[index+1:]...)

	advancePayment := (ctr.Budget * ctr.AdvancePercent) / 100
	c.Cash += advancePayment

	c.ActiveContracts = append(c.ActiveContracts, ctr)
	return nil
}

func (c *Company) CompleteContract(contractID uuid.UUID) error {
	index := -1
	for i, ctr := range c.ActiveContracts {
		if ctr != nil && ctr.ID == contractID {
			index = i
			break
		}
	}

	if index == -1 {
		return ErrContractNotFound
	}

	ctr := c.ActiveContracts[index]

	if err := ctr.Done(); err != nil {
		return fmt.Errorf("cannot complete contract: %w", err)
	}

	c.ActiveContracts = append(c.ActiveContracts[:index], c.ActiveContracts[index+1:]...)

	remainingPercent := 100 - ctr.AdvancePercent
	remainingPayment := (ctr.Budget * remainingPercent) / 100
	c.Cash += remainingPayment

	c.Reputation[ctr.Category] += ctr.ReputationReward

	c.OldContracts = append(c.OldContracts, ctr)
	return nil
}

func (c *Company) FailContract(contractID uuid.UUID) error {
	index := -1
	for i, ctr := range c.ActiveContracts {
		if ctr != nil && ctr.ID == contractID {
			index = i
			break
		}
	}

	if index == -1 {
		return ErrContractNotFound
	}

	ctr := c.ActiveContracts[index]

	if err := ctr.Fail(); err != nil {
		return fmt.Errorf("cannot fail contract: %w", err)
	}

	c.ActiveContracts = append(c.ActiveContracts[:index], c.ActiveContracts[index+1:]...)

	c.Reputation[ctr.Category] -= (ctr.ReputationReward * 2)

	c.OldContracts = append(c.OldContracts, ctr)
	return nil
}

func (c *Company) AssignWorkerToContract(contractID uuid.UUID, workerID uuid.UUID) error {
	workerExists := false
	for _, w := range c.Workers {
		if w != nil && w.ID == workerID {
			workerExists = true
			break
		}
	}
	if !workerExists {
		return ErrWorkerNotFound
	}

	for _, ctr := range c.OpenContracts {
		if ctr != nil && ctr.ID == contractID {
			return ctr.AssignWorker(workerID)
		}
	}

	return ErrContractNotFound
}

// --- Gestão Financeira e Equipa ---

func (c *Company) PaySalaries() int {
	totalSalary := 0
	for _, w := range c.Workers {
		if w != nil {
			totalSalary += w.Salary
		}
	}

	c.Cash -= totalSalary
	return totalSalary
}

func (c *Company) HireWorker(w *worker.Worker) error {
	if w == nil {
		return ErrNilWorker
	}

	for _, existing := range c.Workers {
		if existing != nil && (existing.ID == w.ID || existing.Name == w.Name) {
			return ErrWorkerAlreadyHired
		}
	}

	c.Workers = append(c.Workers, w)
	return nil
}

func (c *Company) FireWorker(workerName string) error {
	index := -1
	for i, w := range c.Workers {
		if w != nil && w.Name == workerName {
			index = i
			break
		}
	}

	if index == -1 {
		return ErrWorkerNotFound
	}

	c.Workers = append(c.Workers[:index], c.Workers[index+1:]...)
	return nil
}
