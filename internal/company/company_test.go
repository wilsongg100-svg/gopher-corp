package company_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestNewCompany_ValidationAndDefaults(t *testing.T) {
	peter, _ := worker.NewNpc("Peter")

	tests := []struct {
		name          string
		companyName   string
		cash          int
		office        company.OfficeLevel
		workers       []*worker.Worker
		expectedError error
	}{
		{
			name:          "valid company creation",
			companyName:   "GopherCorp",
			cash:          5000,
			office:        company.OfficeGarage,
			workers:       []*worker.Worker{peter},
			expectedError: nil,
		},
		{
			name:          "empty name returns ErrEmptyName",
			companyName:   "",
			cash:          5000,
			office:        company.OfficeGarage,
			workers:       []*worker.Worker{peter},
			expectedError: company.ErrEmptyName,
		},
		{
			name:          "negative cash returns ErrNegativeCash",
			companyName:   "GopherCorp",
			cash:          -100,
			office:        company.OfficeGarage,
			workers:       []*worker.Worker{peter},
			expectedError: company.ErrNegativeCash,
		},
		{
			name:          "invalid office level returns ErrInvalidOfficeLevel",
			companyName:   "GopherCorp",
			cash:          5000,
			office:        company.OfficeLevel("SpaceStation"),
			expectedError: company.ErrInvalidOfficeLevel,
		},
		{
			name:          "nil workers list initializes empty slice safely",
			companyName:   "SoloGopher",
			cash:          0,
			office:        company.OfficeCoworking,
			workers:       nil,
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := company.NewCompany(tt.companyName, tt.cash, tt.office, tt.workers)

			if !errors.Is(err, tt.expectedError) {
				t.Fatalf("expected error %v, got %v", tt.expectedError, err)
			}

			if tt.expectedError != nil {
				return
			}

			if c.ID == uuid.Nil {
				t.Error("expected valid UUID for company")
			}

			if c.FoundedAt.IsZero() {
				t.Error("expected FoundedAt timestamp to be set")
			}

			if c.OpenContracts == nil || c.ActiveContracts == nil || c.OldContracts == nil || c.OpenTickets == nil {
				t.Error("expected all slices to be non-nil initialized")
			}
		})
	}
}

func TestOfficeLevel_IsValid(t *testing.T) {
	validLevels := []company.OfficeLevel{
		company.OfficeGarage,
		company.OfficeCoworking,
		company.OfficeCampus,
		company.OfficeOwn,
	}

	for _, lvl := range validLevels {
		if !lvl.IsValid() {
			t.Errorf("expected office level %s to be valid", lvl)
		}
	}

	invalidLevel := company.OfficeLevel("InvalidOffice")
	if invalidLevel.IsValid() {
		t.Error("expected invalid office level to return false")
	}
}

func TestCompany_AcceptContract_ErrorsAndSuccess(t *testing.T) {
	peter, _ := worker.NewWorker("Peter", worker.RoleBackend, 1000)
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)

	err := c.AcceptContract(ctr.ID)
	if err == nil {
		t.Fatal("expected error when starting contract without required workers")
	}

	err = c.AcceptContract(uuid.New())
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}

	if err := c.AssignWorkerToContract(ctr.ID, peter.ID); err != nil {
		t.Fatalf("unexpected error assigning worker: %v", err)
	}
	err = c.AcceptContract(ctr.ID)
	if err != nil {
		t.Fatalf("unexpected error accepting contract: %v", err)
	}

	if c.Cash != 3500 {
		t.Errorf("expected cash to be 3500, got %d", c.Cash)
	}

	if peter.Status != worker.Working {
		t.Errorf("expected worker status Working after contract accepted, got %v", peter.Status)
	}
}

func TestCompany_CompleteContract_ErrorsAndSuccess(t *testing.T) {
	peter, _ := worker.NewWorker("Peter", worker.RoleBackend, 1000)
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)
	_ = c.AssignWorkerToContract(ctr.ID, peter.ID)
	_ = c.AcceptContract(ctr.ID)

	err := c.CompleteContract(uuid.New())
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}

	err = c.CompleteContract(ctr.ID)
	if err != nil {
		t.Fatalf("unexpected error completing contract: %v", err)
	}

	if c.Cash != 11000 {
		t.Errorf("expected cash to be 11000, got %d", c.Cash)
	}

	if peter.Status != worker.Idle {
		t.Errorf("expected worker status back to Idle after contract completed, got %v", peter.Status)
	}

	err = c.CompleteContract(ctr.ID)
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}
}

func TestCompany_FailContract_ErrorsAndSuccess(t *testing.T) {
	peter, _ := worker.NewWorker("Peter", worker.RoleBackend, 1000)
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryCorporate,
		5000,
		30,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)
	_ = c.AssignWorkerToContract(ctr.ID, peter.ID)
	_ = c.AcceptContract(ctr.ID)

	err := c.FailContract(uuid.New())
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}

	err = c.FailContract(ctr.ID)
	if err != nil {
		t.Fatalf("unexpected error failing contract: %v", err)
	}

	if rep := c.Reputation[contract.CategoryCorporate]; rep != -20 {
		t.Errorf("expected reputation to be -20, got %d", rep)
	}

	if peter.Status != worker.Idle {
		t.Errorf("expected worker status back to Idle after contract failed, got %v", peter.Status)
	}
}

func TestCompany_AssignWorkerToContract_Errors(t *testing.T) {
	peter, _ := worker.NewWorker("Peter", worker.RoleBackend, 1000)
	stranger, _ := worker.NewWorker("Stranger", worker.RoleDevOps, 2000)

	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)

	err := c.AssignWorkerToContract(ctr.ID, stranger.ID)
	if !errors.Is(err, company.ErrWorkerNotFound) {
		t.Errorf("expected ErrWorkerNotFound, got %v", err)
	}

	err = c.AssignWorkerToContract(uuid.New(), peter.ID)
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}
}

func TestCompany_AssignWorkerToContract_RejectsWrongRole(t *testing.T) {
	devopsWorker, _ := worker.NewWorker("Stranger", worker.RoleDevOps, 2000)
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{devopsWorker})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)

	err := c.AssignWorkerToContract(ctr.ID, devopsWorker.ID)
	if !errors.Is(err, company.ErrRoleRequirementFull) {
		t.Errorf("expected ErrRoleRequirementFull, got %v", err)
	}
	if len(ctr.AssignedWorkerIDs) != 0 {
		t.Errorf("expected no worker to be assigned, got %d", len(ctr.AssignedWorkerIDs))
	}
}

func TestCompany_AssignWorkerToContract_RejectsRoleSlotAlreadyFull(t *testing.T) {
	backendA, _ := worker.NewWorker("BackendA", worker.RoleBackend, 1000)
	backendB, _ := worker.NewWorker("BackendB", worker.RoleBackend, 1000)
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{backendA, backendB})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)

	if err := c.AssignWorkerToContract(ctr.ID, backendA.ID); err != nil {
		t.Fatalf("unexpected error assigning first Backend worker: %v", err)
	}

	err := c.AssignWorkerToContract(ctr.ID, backendB.ID)
	if !errors.Is(err, company.ErrRoleRequirementFull) {
		t.Errorf("expected ErrRoleRequirementFull for the second Backend worker, got %v", err)
	}
}

func TestCompany_AssignWorkerToContract_RejectsDoubleBooking(t *testing.T) {
	peter, _ := worker.NewWorker("Peter", worker.RoleBackend, 1000)
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	requirements := []contract.Requirement{{Role: worker.RoleBackend, Count: 1}}
	ctr1, _ := contract.NewContract("ClientA", contract.CategoryStartup, 5000, 30, requirements)
	ctr2, _ := contract.NewContract("ClientB", contract.CategoryStartup, 5000, 30, requirements)
	c.OpenContracts = append(c.OpenContracts, ctr1, ctr2)

	if err := c.AssignWorkerToContract(ctr1.ID, peter.ID); err != nil {
		t.Fatalf("unexpected error assigning to first contract: %v", err)
	}

	err := c.AssignWorkerToContract(ctr2.ID, peter.ID)
	if !errors.Is(err, company.ErrWorkerBusy) {
		t.Errorf("expected ErrWorkerBusy, got %v", err)
	}
}

func TestCompany_HireAndFireWorker(t *testing.T) {
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, nil)
	peter, _ := worker.NewNpc("Peter")
	luis, _ := worker.NewNpc("Luis")

	err := c.HireWorker(nil)
	if !errors.Is(err, company.ErrNilWorker) {
		t.Errorf("expected ErrNilWorker, got %v", err)
	}

	err = c.HireWorker(peter)
	if err != nil {
		t.Fatalf("unexpected error hiring worker: %v", err)
	}

	err = c.HireWorker(peter)
	if !errors.Is(err, company.ErrWorkerAlreadyHired) {
		t.Errorf("expected ErrWorkerAlreadyHired, got %v", err)
	}

	_ = c.HireWorker(luis)

	err = c.FireWorker("Peter")
	if err != nil {
		t.Fatalf("unexpected error firing worker: %v", err)
	}

	if len(c.Workers) != 1 || c.Workers[0].Name != "Luis" {
		t.Errorf("expected only Luis in workers list")
	}

	err = c.FireWorker("Ghost")
	if !errors.Is(err, company.ErrWorkerNotFound) {
		t.Errorf("expected ErrWorkerNotFound, got %v", err)
	}
}

func TestCompany_PaySalaries(t *testing.T) {
	peter, _ := worker.NewNpc("Peter")
	luis, _ := worker.NewNpc("Luis")

	peter.Salary = 1500
	luis.Salary = 2500

	c, _ := company.NewCompany("GopherCorp", 5000, company.OfficeGarage, []*worker.Worker{peter, luis})

	totalPaid := c.PaySalaries()

	if totalPaid != 4000 {
		t.Errorf("expected 4000 total paid salaries, got %d", totalPaid)
	}

	if c.Cash != 1000 {
		t.Errorf("expected 1000 remaining cash, got %d", c.Cash)
	}
}
