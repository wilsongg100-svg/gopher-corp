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
		requirements  []contract.Requirement
		expectedError error
	}{
		{
			name:     "valid contract",
			client:   "Pedro BBQ",
			budget:   1500,
			duration: 120,
			requirements: []contract.Requirement{
				{Role: worker.Role("Backend"), Count: 1},
			},
			expectedError: nil,
		},
		{
			name:     "empty client",
			client:   "",
			budget:   1500,
			duration: 120,
			requirements: []contract.Requirement{
				{Role: worker.Role("Backend"), Count: 1},
			},
			expectedError: contract.ErrEmptyClient,
		},
		{
			name:     "invalid budget",
			client:   "Pedro BBQ",
			budget:   0,
			duration: 120,
			requirements: []contract.Requirement{
				{Role: worker.Role("Backend"), Count: 1},
			},
			expectedError: contract.ErrInvalidBudget,
		},
		{
			name:     "invalid duration",
			client:   "Pedro BBQ",
			budget:   1500,
			duration: 0,
			requirements: []contract.Requirement{
				{Role: worker.Role("Backend"), Count: 1},
			},
			expectedError: contract.ErrInvalidDuration,
		},
		{
			name:          "empty requirements",
			client:        "Pedro BBQ",
			budget:        1500,
			duration:      120,
			requirements:  nil,
			expectedError: contract.ErrEmptyRequirements,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := contract.NewContract(
				tt.client,
				contract.CategoryStartup,
				tt.budget,
				tt.duration,
				tt.requirements,
			)

			if err != tt.expectedError {
				t.Fatalf("expected error %v, got %v", tt.expectedError, err)
			}

			if tt.expectedError != nil {
				return
			}

			if got.ID == uuid.Nil {
				t.Error("expected contract ID to be generated")
			}

			if got.Status != contract.StatusOpen {
				t.Errorf("expected status %v, got %v", contract.StatusOpen, got.Status)
			}

			if got.AdvancePercent != 25 {
				t.Errorf("expected advance percent 25, got %d", got.AdvancePercent)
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

func TestContract_AssignWorker(t *testing.T) {
	reqs := []contract.Requirement{
		{Role: worker.Role("Backend"), Count: 1},
		{Role: worker.Role("Frontend"), Count: 1},
	}

	t.Run("successfully assign workers up to requirement capacity", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		w1, w2 := uuid.New(), uuid.New()

		if err := c.AssignWorker(w1); err != nil {
			t.Fatalf("unexpected error assigning worker 1: %v", err)
		}
		if err := c.AssignWorker(w2); err != nil {
			t.Fatalf("unexpected error assigning worker 2: %v", err)
		}

		if len(c.AssignedWorkerIDs) != 2 {
			t.Fatalf("expected 2 assigned workers, got %d", len(c.AssignedWorkerIDs))
		}
	})

	t.Run("fail with ErrWorkerAlreadyAssigned on duplicate worker", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		w1 := uuid.New()

		_ = c.AssignWorker(w1)
		err := c.AssignWorker(w1)

		if err != contract.ErrWorkerAlreadyAssigned {
			t.Errorf("expected ErrWorkerAlreadyAssigned, got %v", err)
		}
	})

	t.Run("fail with ErrMaxWorkersReached when exceeding total required workers", func(t *testing.T) {
		singleWorkerReq := []contract.Requirement{{Role: worker.Role("Backend"), Count: 1}}
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, singleWorkerReq)

		_ = c.AssignWorker(uuid.New())
		err := c.AssignWorker(uuid.New())

		if err != contract.ErrMaxWorkersReached {
			t.Errorf("expected ErrMaxWorkersReached, got %v", err)
		}
	})

	t.Run("fail with ErrContractCompleted on completed or failed contracts", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		c.Status = contract.StatusCompleted

		if err := c.AssignWorker(uuid.New()); err != contract.ErrContractCompleted {
			t.Errorf("expected ErrContractCompleted for completed status, got %v", err)
		}

		c.Status = contract.StatusFailed
		if err := c.AssignWorker(uuid.New()); err != contract.ErrContractCompleted {
			t.Errorf("expected ErrContractCompleted for failed status, got %v", err)
		}
	})
}

func TestContract_Start(t *testing.T) {
	reqs := []contract.Requirement{{Role: worker.Role("Backend"), Count: 1}}

	t.Run("successfully start an open contract", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		w1 := uuid.New()
		err := c.AssignWorker(w1)
		if err != nil {
			t.Fatalf("error assigning worker, got %v", err)
		}
		err = c.Start()
		if err != nil {
			t.Fatalf("expected no error starting open contract, got %v", err)
		}

		if c.Status != contract.StatusActive {
			t.Errorf("expected status %v, got %v", contract.StatusActive, c.Status)
		}

		if c.StartedAt.IsZero() {
			t.Error("expected StartedAt to be set after starting")
		}
	})

	t.Run("fail with ErrContractNotOpen when starting non-open contract", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		c.Status = contract.StatusActive

		err := c.Start()
		if err != contract.ErrContractNotOpen {
			t.Errorf("expected ErrContractNotOpen, got %v", err)
		}
	})
}

func TestContract_Tick(t *testing.T) {
	reqs := []contract.Requirement{{Role: worker.Role("Backend"), Count: 1}}

	t.Run("returns false and does nothing when contract is not active", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 10, reqs)

		// Still StatusOpen
		completed := c.Tick(5)
		if completed {
			t.Error("expected Tick() to return false for non-active contract")
		}
		if c.ElapsedSeconds != 0 {
			t.Errorf("expected 0 elapsed seconds, got %d", c.ElapsedSeconds)
		}
	})

	t.Run("advances elapsed seconds when active", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 10, reqs)
		w1 := uuid.New()
		err := c.AssignWorker(w1)
		if err != nil {
			t.Fatalf("expected no error starting open contract, got %v", err)
		}
		err = c.Start()
		if err != nil {
			t.Fatalf("expected no error starting open contract, got %v", err)
		}
		completed := c.Tick(4)
		if completed {
			t.Error("expected Tick() to return false when duration is not yet met")
		}
		if c.ElapsedSeconds != 4 {
			t.Errorf("expected 4 elapsed seconds, got %d", c.ElapsedSeconds)
		}
	})

	t.Run("completes contract when duration is reached or exceeded", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 10, reqs)
		w1 := uuid.New()
		err := c.AssignWorker(w1)
		if err != nil {
			t.Fatalf("expected no error starting open contract, got %v", err)
		}
		err = c.Start()
		if err != nil {
			t.Fatalf("expected no error starting open contract, got %v", err)
		}
		completed := c.Tick(12) // Excess delta
		if completed {
			if err := c.Done(); err != nil {
				t.Error("error on done")
			}
		}
		if !completed {
			t.Error("expected Tick() to return true when duration is reached")
		}
		if c.Status != contract.StatusCompleted {
			t.Errorf("expected StatusCompleted, got %v", c.Status)
		}
		if c.ElapsedSeconds != 10 {
			t.Errorf("expected ElapsedSeconds to cap at duration 10, got %d", c.ElapsedSeconds)
		}
	})
}

func TestContract_Fail(t *testing.T) {
	reqs := []contract.Requirement{{Role: worker.Role("Backend"), Count: 1}}

	t.Run("successfully fail an active contract", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)

		w1 := uuid.New()
		if err := c.AssignWorker(w1); err != nil {
			t.Fatalf("error assigning worker, got %v", err)
		}

		_ = c.Start()

		err := c.Fail()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if c.Status != contract.StatusFailed {
			t.Errorf("expected status %v, got %v", contract.StatusFailed, c.Status)
		}
	})

	t.Run("fail with ErrContractNotActive when failing non-active contract", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)

		err := c.Fail()
		if err != contract.ErrContractNotActive {
			t.Errorf("expected ErrContractNotActive, got %v", err)
		}
	})
}

func TestContract_Done(t *testing.T) {
	reqs := []contract.Requirement{{Role: worker.Role("Backend"), Count: 1}}

	t.Run("successfully complete an active contract", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)

		w1 := uuid.New()
		if err := c.AssignWorker(w1); err != nil {
			t.Fatalf("error assigning worker, got %v", err)
		}

		_ = c.Start()

		err := c.Done()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if c.Status != contract.StatusCompleted {
			t.Errorf("expected status %v, got %v", contract.StatusCompleted, c.Status)
		}

		if c.CompletedAt.IsZero() {
			t.Error("expected CompletedAt to be set")
		}
	})

	t.Run("fail when attempting to complete a non-active contract", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)

		err := c.Done()
		if err != contract.ErrContractNotActive {
			t.Errorf("expected ErrContractNotActive, got %v", err)
		}
	})
}

func TestContract_IsOnMaintenance(t *testing.T) {
	reqs := []contract.Requirement{{Role: worker.Role("Backend"), Count: 1}}

	t.Run("completed with maintenance hours returns true", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		c.Status = contract.StatusCompleted
		c.MaintenanceHoursPerMonth = 10

		if !c.IsOnMaintenance() {
			t.Error("expected IsOnMaintenance() to be true")
		}
	})

	t.Run("completed with zero maintenance hours returns false", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		c.Status = contract.StatusCompleted
		c.MaintenanceHoursPerMonth = 0

		if c.IsOnMaintenance() {
			t.Error("expected IsOnMaintenance() to be false for 0 maintenance hours")
		}
	})

	t.Run("active contract with maintenance hours returns false", func(t *testing.T) {
		c, _ := contract.NewContract("Pedro BBQ", contract.CategoryStartup, 1500, 120, reqs)
		_ = c.Start()
		c.MaintenanceHoursPerMonth = 10

		if c.IsOnMaintenance() {
			t.Error("expected IsOnMaintenance() to be false while contract is still active")
		}
	})
}
