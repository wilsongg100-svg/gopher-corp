package company_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestNewCompany(t *testing.T) {
	tests := []struct {
		name          string
		companyName   string
		cash          int
		office        company.OfficeLevel
		expectedError error
	}{
		{
			name:          "valid company",
			companyName:   "Gopher Consultants Corp.",
			cash:          5000,
			office:        company.OfficeGarage,
			expectedError: nil,
		},
		{
			name:          "empty company name",
			companyName:   "",
			cash:          5000,
			office:        company.OfficeGarage,
			expectedError: company.ErrEmptyName,
		},
		{
			name:          "negative cash",
			companyName:   "Gopher Consultants Corp.",
			cash:          -100,
			office:        company.OfficeGarage,
			expectedError: company.ErrNegativeCash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := company.NewCompany(
				tt.companyName,
				tt.cash,
				tt.office,
				nil,
			)

			if err != tt.expectedError {
				t.Fatalf(
					"expected error %v, got %v",
					tt.expectedError,
					err,
				)
			}

			if tt.expectedError != nil {
				return
			}

			if got.ID == uuid.Nil {
				t.Error("expected company ID to be generated")
			}

			if got.Name != tt.companyName {
				t.Errorf(
					"expected name %s, got %s",
					tt.companyName,
					got.Name,
				)
			}

			if got.Cash != tt.cash {
				t.Errorf(
					"expected cash %d, got %d",
					tt.cash,
					got.Cash,
				)
			}

			if got.TechnicalDebt != 0 {
				t.Error("expected technical debt to start at 0")
			}

			if got.FoundedAt.IsZero() {
				t.Error("expected FoundedAt to be initialized")
			}

			if got.FoundedAt.After(time.Now()) {
				t.Error("FoundedAt cannot be in the future")
			}
		})
	}
}

func TestNewCompanyInvalidOfficeDefaultsToGarage(t *testing.T) {

	companyObj, err := company.NewCompany(
		"Gopher Consultants Corp.",
		5000,
		company.OfficeLevel("Spaceship"),
		nil,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if companyObj.OfficeLevel != company.OfficeGarage {
		t.Errorf(
			"expected default office %v, got %v",
			company.OfficeGarage,
			companyObj.OfficeLevel,
		)
	}
}

func TestCompanyWithWorkers(t *testing.T) {

	workers := []worker.Worker{
		{
			ID:   uuid.New(),
			Name: "Peter",
		},
		{
			ID:   uuid.New(),
			Name: "Luis",
		},
	}

	companyObj, err := company.NewCompany(
		"Gopher Consultants Corp.",
		5000,
		company.OfficeGarage,
		workers,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(companyObj.Workers) != 2 {
		t.Fatalf(
			"expected 2 workers, got %d",
			len(companyObj.Workers),
		)
	}

	if companyObj.Workers[0].Name != "Peter" {
		t.Errorf(
			"expected Peter, got %s",
			companyObj.Workers[0].Name,
		)
	}
}

func TestCompanyInitialReputation(t *testing.T) {

	companyObj, err := company.NewCompany(
		"Gopher Consultants Corp.",
		5000,
		company.OfficeGarage,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	expectedCategories := []contract.Category{
		contract.CategoryStartup,
		contract.CategoryCorporate,
		contract.CategoryGovernment,
		contract.CategoryOpenSource,
	}

	for _, category := range expectedCategories {

		value, exists := companyObj.Reputation[category]

		if !exists {
			t.Errorf(
				"missing reputation category %v",
				category,
			)
		}

		if value != 0 {
			t.Errorf(
				"expected reputation 0 for %v, got %d",
				category,
				value,
			)
		}
	}
}

func TestCompanyInitialCollectionsAreEmpty(t *testing.T) {

	companyObj, err := company.NewCompany(
		"Gopher Consultants Corp.",
		5000,
		company.OfficeGarage,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(companyObj.OpenContracts) != 0 {
		t.Error("expected no open contracts")
	}

	if len(companyObj.ActiveContracts) != 0 {
		t.Error("expected no active contracts")
	}

	if len(companyObj.OldContracts) != 0 {
		t.Error("expected no old contracts")
	}

	if len(companyObj.OpenTickets) != 0 {
		t.Error("expected no open tickets")
	}
}
