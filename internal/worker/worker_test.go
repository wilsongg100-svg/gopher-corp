package worker_test

import (
	"testing"

	"github.com/wilsongg100-svg/gopher-corp/internal/worker"

	"github.com/google/uuid"
)

func TestNewWorker_Validation(t *testing.T) {
	tests := []struct {
		name        string
		workerName  string
		salary      int
		shouldErr   bool
		expectedErr error
	}{
		{
			name:       "Valid worker creation",
			workerName: "Peter",
			salary:     3000,
			shouldErr:  false,
		},
		{
			name:       "Empty worker name",
			workerName: "",
			salary:     3000,
			shouldErr:  true,
		},
		{
			name:       "Negative salary",
			workerName: "Luis",
			salary:     -500,
			shouldErr:  true,
		},
		{
			name:       "Zero salary (intern/founder)",
			workerName: "Asrino",
			salary:     0,
			shouldErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, err := worker.NewWorker(tt.workerName, worker.Role("Backend"), tt.salary)

			if tt.shouldErr {
				if err == nil {
					t.Fatalf("expected error for case %q, got nil", tt.name)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for case %q: %v", tt.name, err)
			}

			if w.ID == uuid.Nil {
				t.Error("expected valid UUID, got nil UUID")
			}
			if w.Name != tt.workerName {
				t.Errorf("expected name %s, got %s", tt.workerName, w.Name)
			}
			if w.Salary != tt.salary {
				t.Errorf("expected salary %d, got %d", tt.salary, w.Salary)
			}
		})
	}
}

func TestNewWorker_StatRanges(t *testing.T) {
	// Run multiple iterations to thoroughly cover random generation
	iterations := 100

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("TestGopher", worker.Role("Fullstack"), 2500)
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}

		// Validate Happiness range [60, 100]
		if w.Happiness < 60 || w.Happiness > 100 {
			t.Errorf("Happiness out of bounds [60, 100]: got %d", w.Happiness)
		}

		// Validate Fatigue range [0, 20]
		if w.Fatigue < 0 || w.Fatigue > 20 {
			t.Errorf("Fatigue out of bounds [0, 20]: got %d", w.Fatigue)
		}

		// Validate Burnout range [0, 10]
		if w.Burnout < 0 || w.Burnout > 10 {
			t.Errorf("Burnout out of bounds [0, 10]: got %d", w.Burnout)
		}

		// Validate TeamSpirit range [40, 80]
		if w.TeamSpirit < 40 || w.TeamSpirit > 80 {
			t.Errorf("TeamSpirit out of bounds [40, 80]: got %d", w.TeamSpirit)
		}

		// Validate Productivity & CodeQuality range [40, 90]
		if w.Productivity < 40 || w.Productivity > 90 {
			t.Errorf("Productivity out of bounds [40, 90]: got %d", w.Productivity)
		}
		if w.CodeQuality < 40 || w.CodeQuality > 90 {
			t.Errorf("CodeQuality out of bounds [40, 90]: got %d", w.CodeQuality)
		}
	}
}

func TestWorker_TraitUniqueness(t *testing.T) {
	for i := 0; i < 200; i++ {
		w, err := worker.NewWorker("RandomDev", worker.Role("Frontend"), 2000)
		if err != nil {
			t.Fatalf("failed to create worker: %v", err)
		}

		seen := make(map[string]bool)
		for _, trait := range w.Traits {
			if seen[trait.Name] {
				t.Fatalf("duplicate trait detected: %s on worker %s", trait.Name, w.Name)
			}
			seen[trait.Name] = true
		}
	}
}

func TestWorker_GetEffectiveStat(t *testing.T) {
	w, err := worker.NewWorker("TestDev", worker.Role("Backend"), 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Override base stats and traits for deterministic testing
	w.Productivity = 50
	w.Traits = []worker.Trait{
		{
			Name: "Perfectionist",
			Effects: []worker.Effect{
				{Stat: worker.StatProductivity, Value: -10},
			},
		},
		{
			Name: "Cowboy Coder",
			Effects: []worker.Effect{
				{Stat: worker.StatProductivity, Value: 25},
			},
		},
	}

	// Base 50 - 10 + 25 = 65
	expected := 65
	actual := w.GetEffectiveStat(worker.StatProductivity)

	if actual != expected {
		t.Errorf("expected effective productivity %d, got %d", expected, actual)
	}
}
