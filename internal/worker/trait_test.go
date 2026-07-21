package worker_test

import (
	"testing"

	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// TestGenerateTraits_CountAndUniqueness checks that generated traits are always 1-2 items and unique
func TestGenerateTraits_CountAndUniqueness(t *testing.T) {
	for i := 0; i < 500; i++ {
		w, err := worker.NewWorker("TraitTester", worker.Role("Backend"), 2000)
		if err != nil {
			t.Fatalf("unexpected error creating worker: %v", err)
		}

		// Count check (1 or 2)
		if len(w.Traits) < 1 || len(w.Traits) > 2 {
			t.Fatalf("expected 1 or 2 traits, got %d", len(w.Traits))
		}

		// Duplicate check
		seen := make(map[string]bool)
		for _, trait := range w.Traits {
			if seen[trait.Name] {
				t.Errorf("duplicate trait found: %s", trait.Name)
			}
			seen[trait.Name] = true
		}
	}
}

// TestGenerateHiddenTraits_Probability checks that hidden traits trigger near the 30% mark
func TestGenerateHiddenTraits_Probability(t *testing.T) {
	iterations := 2000
	hiddenCount := 0

	for range iterations {
		w, err := worker.NewWorker("HiddenTester", worker.Role("Backend"), 2000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(w.HiddenTraits) > 0 {
			hiddenCount++
		}
	}

	// 30% of 2000 is 600. Allow a reasonable statistical tolerance [24% - 36%] (480 - 720)
	percentage := (float64(hiddenCount) / float64(iterations)) * 100
	if percentage < 24.0 || percentage > 36.0 {
		t.Errorf("expected hidden trait rate around 30%%, got %.2f%% (%d/%d)", percentage, hiddenCount, iterations)
	}
}

// TestUniqueStoryTraits verifies story traits can be attached to custom character profiles
func TestUniqueStoryTraits(t *testing.T) {
	luis, err := worker.NewWorker("Luis", worker.Role("Backend"), 2800)
	if err != nil {
		t.Fatalf("failed to create Luis: %v", err)
	}

	// Manually inject Luis's unique narrative trait
	oopTrait, exists := worker.UniqueTraits["OOPBrainwashing"]
	if !exists {
		t.Fatal("expected OOPBrainwashing trait in UniqueTraits map")
	}

	luis.Traits = append(luis.Traits, oopTrait)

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
