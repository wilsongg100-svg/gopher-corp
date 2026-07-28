package simulation_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/simulation"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestComputeProgress(t *testing.T) {
	w, err := worker.NewWorker("Tester", worker.RoleBackend, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	w.Productivity = 50
	w.Traits = nil
	w.HiddenTraits = nil

	if got := simulation.ComputeProgress(w, 2); got != 10 { // 50 * 2 / 10
		t.Errorf("expected progress 10, got %d", got)
	}
}

func TestComputeProgress_ZeroHoursYieldsZeroProgress(t *testing.T) {
	w, _ := worker.NewWorker("Tester", worker.RoleBackend, 1000)
	w.Productivity = 80
	w.Traits = nil
	w.HiddenTraits = nil

	if got := simulation.ComputeProgress(w, 0); got != 0 {
		t.Errorf("expected 0 progress for 0 hours, got %d", got)
	}
}

func TestRunWorkBurst_OneResultPerAssignment(t *testing.T) {
	w1, _ := worker.NewWorker("Alice", worker.RoleBackend, 1000)
	w2, _ := worker.NewWorker("Bob", worker.RoleBackend, 1000)
	w1.Productivity, w1.Traits, w1.HiddenTraits = 40, nil, nil
	w2.Productivity, w2.Traits, w2.HiddenTraits = 60, nil, nil

	workers := map[uuid.UUID]*worker.Worker{
		w1.ID: w1,
		w2.ID: w2,
	}

	ticket1 := uuid.New()
	ticket2 := uuid.New()
	assignments := map[uuid.UUID]uuid.UUID{
		w1.ID: ticket1,
		w2.ID: ticket2,
	}

	results := simulation.RunWorkBurst(assignments, workers, 1)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	byWorker := make(map[uuid.UUID]simulation.WorkResult)
	for _, r := range results {
		byWorker[r.WorkerID] = r
	}

	r1, ok := byWorker[w1.ID]
	if !ok {
		t.Fatal("expected a result for worker 1")
	}
	if r1.TicketID != ticket1 {
		t.Errorf("expected ticket %v for worker 1, got %v", ticket1, r1.TicketID)
	}
	if r1.Progress != 4 { // 40 * 1 / 10
		t.Errorf("expected progress 4 for worker 1, got %d", r1.Progress)
	}

	r2, ok := byWorker[w2.ID]
	if !ok {
		t.Fatal("expected a result for worker 2")
	}
	if r2.TicketID != ticket2 {
		t.Errorf("expected ticket %v for worker 2, got %v", ticket2, r2.TicketID)
	}
	if r2.Progress != 6 { // 60 * 1 / 10
		t.Errorf("expected progress 6 for worker 2, got %d", r2.Progress)
	}
}

func TestRunWorkBurst_SkipsUnknownWorkers(t *testing.T) {
	knownWorker, _ := worker.NewWorker("Known", worker.RoleBackend, 1000)
	workers := map[uuid.UUID]*worker.Worker{
		knownWorker.ID: knownWorker,
	}

	assignments := map[uuid.UUID]uuid.UUID{
		uuid.New(): uuid.New(), // worker ID not present in the workers map
	}

	results := simulation.RunWorkBurst(assignments, workers, 1)

	if len(results) != 0 {
		t.Errorf("expected 0 results for an unknown worker, got %d", len(results))
	}
}

func TestRunWorkBurst_EmptyAssignments(t *testing.T) {
	results := simulation.RunWorkBurst(map[uuid.UUID]uuid.UUID{}, map[uuid.UUID]*worker.Worker{}, 1)
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty assignments, got %d", len(results))
	}
}
