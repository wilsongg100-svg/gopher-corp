package company_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestNewCompany(t *testing.T) {
	founder, _ := worker.NewNpc("Player")

	tests := []struct {
		name          string
		companyName   string
		cash          int
		office        company.OfficeLevel
		workers       []*worker.Worker
		expectedError error
	}{
		{
			name:          "valid company",
			companyName:   "GopherCorp",
			cash:          5000,
			office:        company.OfficeGarage,
			workers:       []*worker.Worker{founder},
			expectedError: nil,
		},
		{
			name:          "empty name",
			companyName:   "",
			cash:          5000,
			office:        company.OfficeGarage,
			workers:       []*worker.Worker{founder},
			expectedError: company.ErrEmptyName,
		},
		{
			name:          "negative cash",
			companyName:   "GopherCorp",
			cash:          -100,
			office:        company.OfficeGarage,
			workers:       []*worker.Worker{founder},
			expectedError: company.ErrNegativeCash,
		},
		{
			name:          "invalid office level",
			companyName:   "GopherCorp",
			cash:          5000,
			office:        company.OfficeLevel("Penthouse"),
			workers:       []*worker.Worker{founder},
			expectedError: company.ErrInvalidOfficeLevel,
		},
		{
			name:          "nil workers list defaults safely",
			companyName:   "SoloGopher",
			cash:          1000,
			office:        company.OfficeGarage,
			workers:       nil,
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := company.NewCompany(tt.companyName, tt.cash, tt.office, tt.workers)

			if err != tt.expectedError {
				t.Fatalf("expected error %v, got %v", tt.expectedError, err)
			}

			if tt.expectedError != nil {
				return
			}

			if c.ID == uuid.Nil {
				t.Error("expected valid company ID to be generated")
			}

			if c.FoundedAt.IsZero() {
				t.Error("expected FoundedAt timestamp to be set")
			}

			// Verify reputation initialized for all categories
			expectedCategories := []contract.Category{
				contract.CategoryStartup,
				contract.CategoryCorporate,
				contract.CategoryGovernment,
				contract.CategoryOpenSource,
			}

			for _, cat := range expectedCategories {
				if rep, ok := c.Reputation[cat]; !ok || rep != 0 {
					t.Errorf("expected reputation for %v to be 0, got %d", cat, rep)
				}
			}

			// Verify slices are non-nil
			if c.OpenContracts == nil || c.ActiveContracts == nil || c.OldContracts == nil {
				t.Error("expected contract slices to be non-nil initialized")
			}
		})
	}
}

func TestCompany_WorkerMutation(t *testing.T) {
	founder, _ := worker.NewNpc("Player")
	c, err := company.NewCompany("GopherCorp", 5000, company.OfficeGarage, []*worker.Worker{founder})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Direct mutation through pointer in company slice
	c.Workers[0].Fatigue += 20

	if founder.Fatigue != 30 { // Default Player fatigue is 10 + 20
		t.Errorf("expected mutated fatigue to reflect on original worker pointer, got %d", founder.Fatigue)
	}
}
