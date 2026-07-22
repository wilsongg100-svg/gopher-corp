package worker_test

import (
	"testing"

	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestGenerateTraits_CountAndUniqueness(t *testing.T) {
	const iterations = 500
	countTally := map[int]int{}

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("TraitTester", worker.RoleBackend, 2000)
		if err != nil {
			t.Fatalf("unexpected error creating worker: %v", err)
		}

		if len(w.Traits) < 1 || len(w.Traits) > 2 {
			t.Fatalf("expected 1 or 2 traits, got %d", len(w.Traits))
		}
		countTally[len(w.Traits)]++

		seen := make(map[string]bool)
		for _, trait := range w.Traits {
			if seen[trait.Name] {
				t.Errorf("duplicate trait found: %s", trait.Name)
			}
			seen[trait.Name] = true
		}
	}

	// rand.Intn(2)+1 is a coin flip between 1 and 2 traits, so both
	// counts should show up. Guards against someone changing the count
	// logic and accidentally skewing it entirely to one side.
	if countTally[1] == 0 || countTally[2] == 0 {
		t.Errorf("expected both 1-trait and 2-trait workers to occur, got tally %v", countTally)
	}
}

func TestGenerateTraits_AllTraitsReachable(t *testing.T) {
	const iterations = 3000
	seen := map[string]bool{}

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("VarietyTester", worker.RoleBackend, 2000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, trait := range w.Traits {
			seen[trait.Name] = true
		}
	}

	expectedTraits := []string{
		"Perfectionist", "Team Player", "Fast Learner", "Documentation Lover", "Bug Hunter",
		"Cowboy Coder", "Lazy Programmer", "Over Engineer",
	}
	for _, name := range expectedTraits {
		if !seen[name] {
			t.Errorf("trait %q was never generated in %d iterations", name, iterations)
		}
	}
}

func TestGenerateHiddenTraits_Probability(t *testing.T) {
	const iterations = 2000
	hiddenCount := 0

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("HiddenTester", worker.RoleBackend, 2000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(w.HiddenTraits) > 1 {
			t.Fatalf("expected at most 1 hidden trait, got %d", len(w.HiddenTraits))
		}
		if len(w.HiddenTraits) > 0 {
			hiddenCount++
		}
	}

	// 30% of 2000 is 600. Allow a reasonable statistical tolerance [24% - 36%] (480 - 720).
	percentage := (float64(hiddenCount) / float64(iterations)) * 100
	if percentage < 24.0 || percentage > 36.0 {
		t.Errorf("expected hidden trait rate around 30%%, got %.2f%% (%d/%d)", percentage, hiddenCount, iterations)
	}
}

func TestGenerateHiddenTraits_AllVariantsReachable(t *testing.T) {
	// With a 30% trigger chance and 3 possible hidden traits, enough
	// iterations should surface all three at least once.
	const iterations = 3000
	seen := map[string]bool{}

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("HiddenVarietyTester", worker.RoleBackend, 2000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, trait := range w.HiddenTraits {
			seen[trait.Name] = true
		}
	}

	for _, name := range []string{"10x Developer", "AI Dependency", "Legacy Whisperer"} {
		if !seen[name] {
			t.Errorf("hidden trait %q was never generated in %d iterations", name, iterations)
		}
	}
}

func TestUniqueTraits_Definitions(t *testing.T) {
	tests := []struct {
		key           string
		expectedName  string
		expectedType  worker.TraitType
		expectedStats map[worker.StatType]int
	}{
		{
			key:          "OOPBrainwashing",
			expectedName: "OOP Brainwashing",
			expectedType: worker.Unique,
			expectedStats: map[worker.StatType]int{
				worker.StatDeadlockChance: 25,
				worker.StatProductivity:   10,
			},
		},
		{
			key:          "Unlucky",
			expectedName: "Unlucky",
			expectedType: worker.Unique,
			expectedStats: map[worker.StatType]int{
				worker.StatEventUnlucky: 15,
			},
		},
		{
			key:          "AngularCursed",
			expectedName: "Angular Cursed",
			expectedType: worker.Unique,
			expectedStats: map[worker.StatType]int{
				worker.StatTechnicalDebt: 20,
				worker.StatProductivity:  20,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			trait, exists := worker.UniqueTraits[tt.key]
			if !exists {
				t.Fatalf("expected %q in UniqueTraits map", tt.key)
			}
			if trait.Name != tt.expectedName {
				t.Errorf("expected name %q, got %q", tt.expectedName, trait.Name)
			}
			if trait.Type != tt.expectedType {
				t.Errorf("expected type %v, got %v", tt.expectedType, trait.Type)
			}

			gotStats := map[worker.StatType]int{}
			for _, effect := range trait.Effects {
				gotStats[effect.Stat] = effect.Value
			}
			for stat, wantValue := range tt.expectedStats {
				gotValue, ok := gotStats[stat]
				if !ok {
					t.Errorf("expected an effect on stat %v, found none", stat)
					continue
				}
				if gotValue != wantValue {
					t.Errorf("expected %v effect value %d, got %d", stat, wantValue, gotValue)
				}
			}
			if len(gotStats) != len(tt.expectedStats) {
				t.Errorf("expected exactly %d effects, got %d", len(tt.expectedStats), len(gotStats))
			}
		})
	}
}

func TestWorker_CanBeAssignedAUniqueStoryTrait(t *testing.T) {
	luis, err := worker.NewWorker("Luis", worker.RoleBackend, 2800)
	if err != nil {
		t.Fatalf("failed to create Luis: %v", err)
	}

	oopTrait, exists := worker.UniqueTraits["OOPBrainwashing"]
	if !exists {
		t.Fatal("expected OOPBrainwashing trait in UniqueTraits map")
	}

	luis.AddTrait(oopTrait)

	found := false
	for _, trait := range luis.Traits {
		if trait.Name == "OOP Brainwashing" {
			found = true
			if trait.Type != worker.Unique {
				t.Errorf("expected trait type Unique, got %s", trait.Type)
			}
		}
	}
	if !found {
		t.Error("failed to assign OOP Brainwashing trait to Luis")
	}
}
