package ticket_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
)

func TestNewTicket_Validation(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		effort      int
		expectedErr error
	}{
		{"valid ticket", "Fix login bug", 4, nil},
		{"empty title", "", 4, ticket.ErrEmptyTitle},
		{"zero effort", "Fix login bug", 0, ticket.ErrInvalidEffort},
		{"negative effort", "Fix login bug", -2, ticket.ErrInvalidEffort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk, err := ticket.NewTicket("ClientX", tt.title, ticket.PriorityMedium, tt.effort)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
			}
			if tt.expectedErr != nil {
				if tk != nil {
					t.Errorf("expected nil ticket on error, got %+v", tk)
				}
				return
			}

			if tk.ID == uuid.Nil {
				t.Error("expected valid UUID")
			}
			if tk.Status != ticket.StatusOpen {
				t.Errorf("expected initial status Open, got %v", tk.Status)
			}
			if tk.EffortRequired != tt.effort {
				t.Errorf("expected EffortRequired %d, got %d", tt.effort, tk.EffortRequired)
			}
			if tk.EffortRemaining != tt.effort {
				t.Errorf("expected EffortRemaining %d, got %d", tt.effort, tk.EffortRemaining)
			}
			if tk.AssignedWorker != nil {
				t.Error("expected no assigned worker on creation")
			}
		})
	}
}

func TestTicket_Assign(t *testing.T) {
	tk, err := ticket.NewTicket("ClientX", "Some task", ticket.PriorityLow, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	workerID := uuid.New()
	tk.Assign(workerID)

	if tk.Status != ticket.StatusInProgress {
		t.Errorf("expected status InProgress after Assign, got %v", tk.Status)
	}
	if tk.AssignedWorker == nil || *tk.AssignedWorker != workerID {
		t.Errorf("expected AssignedWorker to be %v, got %v", workerID, tk.AssignedWorker)
	}
}

func TestTicket_ApplyProgress_PartialDoesNotResolve(t *testing.T) {
	tk, _ := ticket.NewTicket("ClientX", "Some task", ticket.PriorityMedium, 10)
	tk.Assign(uuid.New())

	finished := tk.ApplyProgress(4)

	if finished {
		t.Error("expected ticket to not be finished yet")
	}
	if tk.Status != ticket.StatusInProgress {
		t.Errorf("expected status still InProgress, got %v", tk.Status)
	}
	if tk.EffortRemaining != 6 {
		t.Errorf("expected 6 effort remaining, got %d", tk.EffortRemaining)
	}
}

func TestTicket_ApplyProgress_ExactAmountResolves(t *testing.T) {
	tk, _ := ticket.NewTicket("ClientX", "Some task", ticket.PriorityMedium, 10)
	tk.Assign(uuid.New())

	finished := tk.ApplyProgress(10)

	if !finished {
		t.Error("expected ticket to be finished")
	}
	if tk.Status != ticket.StatusDone {
		t.Errorf("expected status Done, got %v", tk.Status)
	}
	if tk.EffortRemaining != 0 {
		t.Errorf("expected EffortRemaining clamped to 0, got %d", tk.EffortRemaining)
	}
}

func TestTicket_ApplyProgress_OvershootClampsToZero(t *testing.T) {
	tk, _ := ticket.NewTicket("ClientX", "Some task", ticket.PriorityMedium, 5)
	tk.Assign(uuid.New())

	finished := tk.ApplyProgress(999)

	if !finished {
		t.Error("expected ticket to be finished")
	}
	if tk.EffortRemaining != 0 {
		t.Errorf("expected EffortRemaining clamped to 0, got %d", tk.EffortRemaining)
	}
}

func TestTicket_ApplyProgress_AlreadyDoneIsIdempotent(t *testing.T) {
	tk, _ := ticket.NewTicket("ClientX", "Some task", ticket.PriorityMedium, 3)
	tk.Assign(uuid.New())
	tk.ApplyProgress(3) // resolves it

	finished := tk.ApplyProgress(50) // should be a safe no-op, still reports true

	if !finished {
		t.Error("expected ApplyProgress on an already-done ticket to report true")
	}
	if tk.EffortRemaining != 0 {
		t.Errorf("expected EffortRemaining to remain 0, got %d", tk.EffortRemaining)
	}
}

func TestTicket_ApplyProgress_NonPositiveAmountIsNoOp(t *testing.T) {
	tk, _ := ticket.NewTicket("ClientX", "Some task", ticket.PriorityMedium, 5)
	tk.Assign(uuid.New())

	if finished := tk.ApplyProgress(0); finished {
		t.Error("expected no progress with amount 0")
	}
	if finished := tk.ApplyProgress(-5); finished {
		t.Error("expected no progress with negative amount")
	}
	if tk.EffortRemaining != 5 {
		t.Errorf("expected EffortRemaining unchanged at 5, got %d", tk.EffortRemaining)
	}
}

func TestTicket_Resolve(t *testing.T) {
	tk, _ := ticket.NewTicket("ClientX", "Some task", ticket.PriorityMedium, 5)
	tk.Resolve()

	if tk.Status != ticket.StatusDone {
		t.Errorf("expected status Done, got %v", tk.Status)
	}
}
