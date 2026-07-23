package company

import (
	"errors"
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
)

type Company struct {
	ID   uuid.UUID
	Name string

	Cash          int
	Reputation    map[contract.Category]int
	TechnicalDebt int
	OfficeLevel   OfficeLevel

	Workers []*worker.Worker

	OpenContracts   []contract.Contract
	ActiveContracts []contract.Contract
	OldContracts    []contract.Contract

	OpenTickets []ticket.Ticket

	FoundedAt time.Time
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

		OpenContracts:   []contract.Contract{},
		ActiveContracts: []contract.Contract{},
		OldContracts:    []contract.Contract{},
		OpenTickets:     []ticket.Ticket{},

		FoundedAt: time.Now(),
	}, nil
}

func (o OfficeLevel) IsValid() bool {
	switch o {
	case OfficeGarage, OfficeCoworking:
		return true
	default:
		return false
	}
}
