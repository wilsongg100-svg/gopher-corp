package simulation_test

import (
	"testing"

	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/event"
	"github.com/wilsongg100-svg/gopher-corp/internal/simulation"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// newTestCompanyWithActiveContract builds a company with one worker
// (fixed Productivity 50, no traits, for deterministic progress math)
// already staffed onto one active contract with a single ticket.
func newTestCompanyWithActiveContract(t *testing.T, effortHours int, durationSeconds int) (*company.Company, *contract.Contract, *worker.Worker) {
	t.Helper()

	w, err := worker.NewWorker("Peter", worker.RoleBackend, 1000)
	if err != nil {
		t.Fatalf("unexpected error creating worker: %v", err)
	}
	w.Productivity = 50
	w.Traits = nil
	w.HiddenTraits = nil

	c, err := company.NewCompany("GopherCorp", 10000, company.OfficeGarage, []*worker.Worker{w})
	if err != nil {
		t.Fatalf("unexpected error creating company: %v", err)
	}

	ctr, err := contract.NewContract(
		"ClientX",
		contract.CategoryStartup,
		5000,
		durationSeconds,
		[]contract.Requirement{{Role: worker.RoleBackend, Count: 1}},
	)
	if err != nil {
		t.Fatalf("unexpected error creating contract: %v", err)
	}

	tk, err := ticket.NewTicket("ClientX", "Build the thing", ticket.PriorityMedium, effortHours)
	if err != nil {
		t.Fatalf("unexpected error creating ticket: %v", err)
	}
	tk.Assign(w.ID)
	ctr.AddTicket(tk)

	c.OpenContracts = append(c.OpenContracts, ctr)
	if err := c.AssignWorkerToContract(ctr.ID, w.ID); err != nil {
		t.Fatalf("unexpected error assigning worker to contract: %v", err)
	}
	if err := c.AcceptContract(ctr.ID); err != nil {
		t.Fatalf("unexpected error accepting contract: %v", err)
	}

	return c, ctr, w
}

func TestNewSimulation_RejectsNilCompany(t *testing.T) {
	if _, err := simulation.NewSimulation(nil); err == nil {
		t.Fatal("expected an error for a nil company")
	}
}

func TestNewSimulation_Defaults(t *testing.T) {
	c, _ := company.NewCompany("GopherCorp", 1000, company.OfficeGarage, nil)

	sim, err := simulation.NewSimulation(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sim.TimeScale != 1 {
		t.Errorf("expected default TimeScale 1, got %d", sim.TimeScale)
	}
	if !sim.IsRunning {
		t.Error("expected a fresh simulation to be running")
	}
}

func TestSimulation_Tick_ProgressesTicketOverMultipleTicks(t *testing.T) {
	c, ctr, w := newTestCompanyWithActiveContract(t, 20, 1000) // plenty of deadline room
	sim, _ := simulation.NewSimulation(c)

	sim.Tick(1) // productivity 50, deltaHours 1 -> progress 5

	if ctr.Tickets[0].EffortRemaining != 15 {
		t.Errorf("expected 15 effort remaining after first tick, got %d", ctr.Tickets[0].EffortRemaining)
	}
	if w.Status != worker.Working {
		t.Errorf("expected worker to remain Working, got %v", w.Status)
	}
}

func TestSimulation_Tick_CompletesContractWhenAllTicketsDone(t *testing.T) {
	c, ctr, w := newTestCompanyWithActiveContract(t, 10, 1000) // 10 effort, 5/tick -> done in 2 ticks
	sim, _ := simulation.NewSimulation(c)

	var allEvents []event.Event
	for i := 0; i < 5; i++ { // more than enough ticks
		allEvents = append(allEvents, sim.Tick(1)...)
		if len(c.ActiveContracts) == 0 {
			break
		}
	}

	if len(c.ActiveContracts) != 0 {
		t.Fatalf("expected contract to leave ActiveContracts, %d still active", len(c.ActiveContracts))
	}
	if len(c.OldContracts) != 1 || c.OldContracts[0].ID != ctr.ID {
		t.Fatal("expected contract to land in OldContracts")
	}
	if ctr.Status != contract.StatusCompleted {
		t.Errorf("expected contract status Completed, got %v", ctr.Status)
	}
	if w.Status != worker.Idle {
		t.Errorf("expected worker back to Idle after contract completed, got %v", w.Status)
	}

	foundContractDone := false
	for _, e := range allEvents {
		if e.Type == event.TypeContractDone {
			foundContractDone = true
		}
	}
	if !foundContractDone {
		t.Error("expected a TypeContractDone event to have been emitted")
	}
}

func TestSimulation_Tick_FailsContractWhenDeadlinePassesIncomplete(t *testing.T) {
	// Huge amount of required effort, tiny deadline -- can't possibly finish.
	c, ctr, _ := newTestCompanyWithActiveContract(t, 100000, 2)
	sim, _ := simulation.NewSimulation(c)

	sim.Tick(1)
	sim.Tick(1) // elapsed reaches 2, matching DurationSeconds -> deadline hit

	if len(c.ActiveContracts) != 0 {
		t.Fatalf("expected contract to leave ActiveContracts after deadline, %d still active", len(c.ActiveContracts))
	}
	if ctr.Status != contract.StatusFailed {
		t.Errorf("expected contract status Failed, got %v", ctr.Status)
	}
}

func TestSimulation_Tick_BugChanceSpawnsNewTicket(t *testing.T) {
	c, ctr, w := newTestCompanyWithActiveContract(t, 5, 1000) // finishes in exactly 1 tick

	// Force a guaranteed bug roll via a trait effect, rather than relying
	// on randomness in a test.
	w.Traits = []worker.Trait{
		{
			Name: "Guaranteed Bug (test-only)",
			Effects: []worker.Effect{
				{Stat: worker.StatBugChance, Value: 100},
			},
		},
	}

	sim, _ := simulation.NewSimulation(c)
	events := sim.Tick(1)

	if len(ctr.Tickets) != 2 {
		t.Fatalf("expected a bug ticket to be added, got %d tickets", len(ctr.Tickets))
	}

	foundBugEvent := false
	for _, e := range events {
		if e.Type == event.TypeBugFound {
			foundBugEvent = true
		}
	}
	if !foundBugEvent {
		t.Error("expected a TypeBugFound event to have been emitted")
	}
}
