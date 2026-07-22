package ticket_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
)

func TestNewTicket(t *testing.T) {
	tests := []struct {
		name        string
		projectName string
		title       string
		priority    ticket.Priority
		wantErr     error
	}{
		{
			name:        "valid ticket",
			projectName: "Website",
			title:       "Create login page",
			priority:    ticket.PriorityHigh,
			wantErr:     nil,
		},
		{
			name:        "empty title",
			projectName: "Website",
			title:       "",
			priority:    ticket.PriorityLow,
			wantErr:     ticket.ErrEmptyTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ticket.NewTicket(
				tt.projectName,
				tt.title,
				tt.priority,
			)

			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if got == nil {
				t.Fatal("expected ticket, got nil")
			}

			if got.ID == uuid.Nil {
				t.Error("expected generated ID")
			}

			if got.ProjectName != tt.projectName {
				t.Errorf(
					"expected project name %q, got %q",
					tt.projectName,
					got.ProjectName,
				)
			}

			if got.Title != tt.title {
				t.Errorf(
					"expected title %q, got %q",
					tt.title,
					got.Title,
				)
			}

			if got.Priority != tt.priority {
				t.Errorf(
					"expected priority %q, got %q",
					tt.priority,
					got.Priority,
				)
			}

			if got.Status != ticket.StatusOpen {
				t.Errorf(
					"expected status %q, got %q",
					ticket.StatusOpen,
					got.Status,
				)
			}

			if got.AssignedWorker != nil {
				t.Error("expected AssignedWorker to be nil")
			}
		})
	}
}

func TestTicketAssign(t *testing.T) {
	ticketObj, err := ticket.NewTicket(
		"Website",
		"Build dashboard",
		ticket.PriorityMedium,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	workerID := uuid.New()

	ticketObj.Assign(workerID)

	if ticketObj.AssignedWorker == nil {
		t.Fatal("expected assigned worker")
	}

	if *ticketObj.AssignedWorker != workerID {
		t.Errorf(
			"expected worker ID %v, got %v",
			workerID,
			*ticketObj.AssignedWorker,
		)
	}

	if ticketObj.Status != ticket.StatusInProgress {
		t.Errorf(
			"expected status %q, got %q",
			ticket.StatusInProgress,
			ticketObj.Status,
		)
	}
}

func TestTicketResolve(t *testing.T) {
	ticketObj, err := ticket.NewTicket(
		"Website",
		"Fix login bug",
		ticket.PriorityCritical,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ticketObj.Resolve()

	if ticketObj.Status != ticket.StatusDone {
		t.Errorf(
			"expected status %q, got %q",
			ticket.StatusDone,
			ticketObj.Status,
		)
	}
}
