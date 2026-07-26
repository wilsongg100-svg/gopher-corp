package contract_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func validRequirements() []contract.Requirement {
	return []contract.Requirement{{Role: worker.RoleBackend, Count: 1}}
}

func TestNewContract_Validation(t *testing.T) {
	tests := []struct {
		name        string
		client      string
		budget      int
		duration    int
		reqs        []contract.Requirement
		expectedErr error
	}{
		{"valid contract", "ClientX", 5000, 60, validRequirements(), nil},
		{"empty client", "", 5000, 60, validRequirements(), contract.ErrEmptyClient},
		{"zero budget", "ClientX", 0, 60, validRequirements(), contract.ErrInvalidBudget},
		{"negative budget", "ClientX", -100, 60, validRequirements(), contract.ErrInvalidBudget},
		{"zero duration", "ClientX", 5000, 0, validRequirements(), contract.ErrInvalidDuration},
		{"empty requirements", "ClientX", 5000, 60, nil, contract.ErrEmptyRequirements},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := contract.NewContract(tt.client, contract.CategoryStartup, tt.budget, tt.duration, tt.reqs)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
			}
			if tt.expectedErr != nil {
				if c != nil {
					t.Errorf("expected nil contract on error, got %+v", c)
				}
				return
			}

			if c.ID == uuid.Nil {
				t.Error("expected valid UUID")
			}
			if c.Status != contract.StatusOpen {
				t.Errorf("expected initial status Open, got %v", c.Status)
			}
			if c.Tickets == nil || len(c.Tickets) != 0 {
				t.Errorf("expected Tickets to start as an empty, non-nil slice")
			}
		})
	}
}

func TestContract_TotalRequiredWorkers(t *testing.T) {
	reqs := []contract.Requirement{
		{Role: worker.RoleBackend, Count: 2},
		{Role: worker.RoleQA, Count: 1},
	}
	c, err := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, reqs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := c.TotalRequiredWorkers(); got != 3 {
		t.Errorf("expected 3 total required workers, got %d", got)
	}
}

func TestContract_AssignWorker(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())
	workerID := uuid.New()

	if err := c.AssignWorker(workerID); err != nil {
		t.Fatalf("unexpected error assigning worker: %v", err)
	}
	if len(c.AssignedWorkerIDs) != 1 {
		t.Errorf("expected 1 assigned worker, got %d", len(c.AssignedWorkerIDs))
	}

	err := c.AssignWorker(workerID)
	if !errors.Is(err, contract.ErrWorkerAlreadyAssigned) {
		t.Errorf("expected ErrWorkerAlreadyAssigned, got %v", err)
	}

	// validRequirements only allows 1 worker total.
	err = c.AssignWorker(uuid.New())
	if !errors.Is(err, contract.ErrMaxWorkersReached) {
		t.Errorf("expected ErrMaxWorkersReached, got %v", err)
	}
}

func TestContract_AssignWorker_RejectsWhenCompletedOrFailed(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())
	_ = c.AssignWorker(uuid.New())
	_ = c.Start()
	_ = c.Done()

	err := c.AssignWorker(uuid.New())
	if !errors.Is(err, contract.ErrContractCompleted) {
		t.Errorf("expected ErrContractCompleted, got %v", err)
	}
}

func TestContract_Start_RequiresFullStaffing(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())

	err := c.Start()
	if !errors.Is(err, contract.ErrMaxWorkersNotReached) {
		t.Errorf("expected ErrMaxWorkersNotReached, got %v", err)
	}

	_ = c.AssignWorker(uuid.New())
	if err := c.Start(); err != nil {
		t.Fatalf("unexpected error starting fully staffed contract: %v", err)
	}
	if c.Status != contract.StatusActive {
		t.Errorf("expected status Active, got %v", c.Status)
	}
	if c.StartedAt.IsZero() {
		t.Error("expected StartedAt to be set")
	}
}

func TestContract_Start_RejectsWhenNotOpen(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())
	_ = c.AssignWorker(uuid.New())
	_ = c.Start()

	err := c.Start()
	if !errors.Is(err, contract.ErrContractNotOpen) {
		t.Errorf("expected ErrContractNotOpen, got %v", err)
	}
}

func TestContract_Tick_DoesNotMutateStatus(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 10, validRequirements())
	_ = c.AssignWorker(uuid.New())
	_ = c.Start()

	if reached := c.Tick(5); reached {
		t.Error("expected deadline not reached yet")
	}
	if c.Status != contract.StatusActive {
		t.Errorf("expected status to remain Active, got %v", c.Status)
	}

	reached := c.Tick(5)
	if !reached {
		t.Error("expected deadline reached")
	}
	// Crucially: Tick alone must NOT decide success/failure. That's the
	// caller's (simulation's) job, based on AllTicketsDone().
	if c.Status != contract.StatusActive {
		t.Errorf("expected Tick to leave status untouched (still Active), got %v", c.Status)
	}
	if c.ElapsedSeconds != c.DurationSeconds {
		t.Errorf("expected ElapsedSeconds clamped to DurationSeconds, got %d", c.ElapsedSeconds)
	}
}

func TestContract_Tick_NoOpWhenNotActive(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 10, validRequirements())

	if reached := c.Tick(20); reached {
		t.Error("expected Tick to do nothing for a non-Active (still Open) contract")
	}
	if c.ElapsedSeconds != 0 {
		t.Errorf("expected ElapsedSeconds unchanged, got %d", c.ElapsedSeconds)
	}
}

func TestContract_Fail_And_Done_RequireActive(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())

	if err := c.Fail(); !errors.Is(err, contract.ErrContractNotActive) {
		t.Errorf("expected ErrContractNotActive from Fail on an Open contract, got %v", err)
	}
	if err := c.Done(); !errors.Is(err, contract.ErrContractNotActive) {
		t.Errorf("expected ErrContractNotActive from Done on an Open contract, got %v", err)
	}

	_ = c.AssignWorker(uuid.New())
	_ = c.Start()

	if err := c.Done(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Status != contract.StatusCompleted {
		t.Errorf("expected status Completed, got %v", c.Status)
	}
	if c.CompletedAt.IsZero() {
		t.Error("expected CompletedAt to be set")
	}
}

func TestContract_AddTicket_And_AllTicketsDone(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())

	if c.AllTicketsDone() {
		t.Error("expected AllTicketsDone false with zero tickets")
	}

	t1, _ := ticket.NewTicket("ClientX", "Task 1", ticket.PriorityMedium, 5)
	t2, _ := ticket.NewTicket("ClientX", "Task 2", ticket.PriorityMedium, 5)
	c.AddTicket(t1)
	c.AddTicket(t2)

	if len(c.Tickets) != 2 {
		t.Fatalf("expected 2 tickets, got %d", len(c.Tickets))
	}
	if c.AllTicketsDone() {
		t.Error("expected AllTicketsDone false while tickets are still open")
	}

	t1.Assign(uuid.New())
	t1.ApplyProgress(5)
	if c.AllTicketsDone() {
		t.Error("expected AllTicketsDone false with one ticket still pending")
	}

	t2.Assign(uuid.New())
	t2.ApplyProgress(5)
	if !c.AllTicketsDone() {
		t.Error("expected AllTicketsDone true once every ticket is Done")
	}
}

func TestContract_IsOnMaintenance(t *testing.T) {
	c, _ := contract.NewContract("ClientX", contract.CategoryStartup, 5000, 60, validRequirements())
	_ = c.AssignWorker(uuid.New())
	_ = c.Start()
	_ = c.Done()

	if c.IsOnMaintenance() {
		t.Error("expected no maintenance needed with MaintenanceHoursPerMonth == 0")
	}

	c.MaintenanceHoursPerMonth = 4
	if !c.IsOnMaintenance() {
		t.Error("expected IsOnMaintenance true once completed with maintenance hours set")
	}
}
