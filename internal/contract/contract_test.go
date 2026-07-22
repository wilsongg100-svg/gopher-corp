package contract_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestNewContract(t *testing.T) {
	tests := []struct {
		name          string
		client        string
		budget        int
		duration      int
		expectedError error
	}{
		{
			name:          "valid contract",
			client:        "Pedro BBQ",
			budget:        1500,
			duration:      120,
			expectedError: nil,
		},
		{
			name:          "empty client",
			client:        "",
			budget:        1500,
			duration:      120,
			expectedError: contract.ErrEmptyClient,
		},
		{
			name:          "invalid budget",
			client:        "Pedro BBQ",
			budget:        0,
			duration:      120,
			expectedError: contract.ErrInvalidBudget,
		},
		{
			name:          "invalid duration",
			client:        "Pedro BBQ",
			budget:        1500,
			duration:      0,
			expectedError: contract.ErrInvalidDuration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := contract.NewContract(
				tt.client,
				contract.CategoryStartup,
				tt.budget,
				tt.duration,
				[]contract.Requirement{
					{
						Role:  worker.Role("Backend"),
						Count: 1,
					},
				},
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
				t.Error("expected contract ID to be generated")
			}

			if got.Status != contract.StatusOpen {
				t.Errorf(
					"expected status %v, got %v",
					contract.StatusOpen,
					got.Status,
				)
			}

			if got.AdvancePercent != 25 {
				t.Errorf(
					"expected advance percent 25, got %d",
					got.AdvancePercent,
				)
			}

			if got.StartedAt != (time.Time{}) {
				t.Error("expected StartedAt to be empty before starting")
			}

			if len(got.AssignedWorkerIDs) != 0 {
				t.Error("expected no assigned workers")
			}
		})
	}
}

func TestContractAssignWorker(t *testing.T) {
	c, err := contract.NewContract(
		"Pedro BBQ",
		contract.CategoryStartup,
		1500,
		120,
		nil,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	workerID := uuid.New()

	err = c.AssignWorker(workerID)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(c.AssignedWorkerIDs) != 1 {
		t.Fatalf(
			"expected 1 worker assigned, got %d",
			len(c.AssignedWorkerIDs),
		)
	}

	if c.AssignedWorkerIDs[0] != workerID {
		t.Error("assigned worker ID does not match")
	}

	if c.Status != contract.StatusActive {
		t.Errorf(
			"expected status Active, got %v",
			c.Status,
		)
	}

	if c.StartedAt == (time.Time{}) {
		t.Error("expected StartedAt to be set")
	}
}

func TestContractCannotAssignSameWorkerTwice(t *testing.T) {
	c, err := contract.NewContract(
		"Pedro BBQ",
		contract.CategoryStartup,
		1500,
		120,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	workerID := uuid.New()

	_ = c.AssignWorker(workerID)

	err = c.AssignWorker(workerID)

	if err != contract.ErrWorkerAlreadyAssigned {
		t.Errorf(
			"expected ErrWorkerAlreadyAssigned, got %v",
			err,
		)
	}
}

func TestContractCannotAssignAfterCompleted(t *testing.T) {
	c, err := contract.NewContract(
		"Pedro BBQ",
		contract.CategoryStartup,
		1500,
		120,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	// simulate completed contract
	c.Status = contract.StatusCompleted

	err = c.AssignWorker(uuid.New())

	if err != contract.ErrContractCompleted {
		t.Errorf(
			"expected ErrContractCompleted, got %v",
			err,
		)
	}
}
