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
	peter, _ := worker.NewNpc("Peter")
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.Role("Fullstack"), Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)

	// 1. Sem workers atrelados (Start falha)
	err := c.AcceptContract(ctr.ID)
	if err == nil {
		t.Fatal("expected error when starting contract without required workers")
	}

	// 2. Contrato não encontrado
	err = c.AcceptContract(uuid.New())
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}

	// 3. Sucesso ao aceitar
	_ = c.AssignWorkerToContract(ctr.ID, peter.ID)
	err = c.AcceptContract(ctr.ID)
	if err != nil {
		t.Fatalf("unexpected error accepting contract: %v", err)
	}

	if c.Cash != 3500 { // 1000 + 25% de 10000 (2500)
		t.Errorf("expected cash to be 3500, got %d", c.Cash)
	}
}

func TestCompany_CompleteContract_ErrorsAndSuccess(t *testing.T) {
	peter, _ := worker.NewNpc("Peter")
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryStartup,
		10000,
		60,
		[]contract.Requirement{{Role: worker.Role("Fullstack"), Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)
	_ = c.AssignWorkerToContract(ctr.ID, peter.ID)
	_ = c.AcceptContract(ctr.ID)

	// 1. Contrato não encontrado nos ativos
	err := c.CompleteContract(uuid.New())
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}

	// 2. Sucesso ao concluir
	err = c.CompleteContract(ctr.ID)
	if err != nil {
		t.Fatalf("unexpected error completing contract: %v", err)
	}

	if c.Cash != 11000 { // 3500 + 75% de 10000 (7500)
		t.Errorf("expected cash to be 11000, got %d", c.Cash)
	}

	// 3. Tentar concluir contrato que já saiu dos ativos
	err = c.CompleteContract(ctr.ID)
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}
}

func TestCompany_FailContract_ErrorsAndSuccess(t *testing.T) {
	peter, _ := worker.NewNpc("Peter")
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, []*worker.Worker{peter})

	ctr, _ := contract.NewContract(
		"Client",
		contract.CategoryCorporate,
		5000,
		30,
		[]contract.Requirement{{Role: worker.Role("Fullstack"), Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)
	_ = c.AssignWorkerToContract(ctr.ID, peter.ID)
	_ = c.AcceptContract(ctr.ID)

	// 1. Contrato não existe nos ativos
	err := c.FailContract(uuid.New())
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}

	// 2. Falhar contrato ativo
	err = c.FailContract(ctr.ID)
	if err != nil {
		t.Fatalf("unexpected error failing contract: %v", err)
	}

	if rep := c.Reputation[contract.CategoryCorporate]; rep != -20 {
		t.Errorf("expected reputation to be -20, got %d", rep)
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
		[]contract.Requirement{{Role: worker.Role("Fullstack"), Count: 1}},
	)
	c.OpenContracts = append(c.OpenContracts, ctr)

	// 1. Worker não pertence à empresa
	err := c.AssignWorkerToContract(ctr.ID, stranger.ID)
	if !errors.Is(err, company.ErrWorkerNotFound) {
		t.Errorf("expected ErrWorkerNotFound, got %v", err)
	}

	// 2. Contrato não encontrado nos abertos
	err = c.AssignWorkerToContract(uuid.New(), peter.ID)
	if !errors.Is(err, company.ErrContractNotFound) {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}
}

func TestCompany_HireAndFireWorker(t *testing.T) {
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, nil)
	peter, _ := worker.NewNpc("Peter")
	luis, _ := worker.NewNpc("Luis")

	// 1. Contratar worker nulo
	err := c.HireWorker(nil)
	if !errors.Is(err, company.ErrNilWorker) {
		t.Errorf("expected ErrNilWorker, got %v", err)
	}

	// 2. Contratar Peter
	err = c.HireWorker(peter)
	if err != nil {
		t.Fatalf("unexpected error hiring worker: %v", err)
	}

	// 3. Contratar duplicado
	err = c.HireWorker(peter)
	if !errors.Is(err, company.ErrWorkerAlreadyHired) {
		t.Errorf("expected ErrWorkerAlreadyHired, got %v", err)
	}

	// 4. Contratar Luis
	_ = c.HireWorker(luis)

	// 5. Despedir Peter
	err = c.FireWorker("Peter")
	if err != nil {
		t.Fatalf("unexpected error firing worker: %v", err)
	}

	if len(c.Workers) != 1 || c.Workers[0].Name != "Luis" {
		t.Errorf("expected only Luis in workers list")
	}

	// 6. Despedir worker inexistente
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
