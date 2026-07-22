package worker_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// --- Construction & validation ---

func TestNewWorker_Validation(t *testing.T) {
	tests := []struct {
		name        string
		workerName  string
		salary      int
		shouldErr   bool
		expectedErr error
	}{
		{
			name:       "valid worker creation",
			workerName: "Peter",
			salary:     3000,
			shouldErr:  false,
		},
		{
			name:        "empty worker name",
			workerName:  "",
			salary:      3000,
			shouldErr:   true,
			expectedErr: worker.ErrEmptyWorkerName,
		},
		{
			name:        "negative salary",
			workerName:  "Luis",
			salary:      -500,
			shouldErr:   true,
			expectedErr: worker.ErrNegativeSalary,
		},
		{
			name:       "zero salary (intern/founder)",
			workerName: "Asrino",
			salary:     0,
			shouldErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, err := worker.NewWorker(tt.workerName, worker.RoleBackend, tt.salary)

			if tt.shouldErr {
				if err == nil {
					t.Fatalf("expected error for case %q, got nil", tt.name)
				}
				if !errors.Is(err, tt.expectedErr) {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
				if w != nil {
					t.Errorf("expected nil worker on error, got %+v", w)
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

// --- Stat/field generation on creation ---

func TestNewWorker_StatRanges(t *testing.T) {
	// Run multiple iterations to thoroughly cover random generation.
	const iterations = 200

	validLevels := map[worker.Level]bool{
		worker.Junior: true,
		worker.Mid:    true,
		worker.Senior: true,
		worker.Lead:   true,
	}

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("TestGopher", worker.RoleFullstack, 2500)
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}

		if w.Happiness < 60 || w.Happiness > 100 {
			t.Errorf("Happiness out of bounds [60, 100]: got %d", w.Happiness)
		}
		if w.Fatigue < 0 || w.Fatigue > 20 {
			t.Errorf("Fatigue out of bounds [0, 20]: got %d", w.Fatigue)
		}
		if w.Burnout < 0 || w.Burnout > 10 {
			t.Errorf("Burnout out of bounds [0, 10]: got %d", w.Burnout)
		}
		if w.TeamSpirit < 40 || w.TeamSpirit > 80 {
			t.Errorf("TeamSpirit out of bounds [40, 80]: got %d", w.TeamSpirit)
		}
		if w.Productivity < 40 || w.Productivity > 90 {
			t.Errorf("Productivity out of bounds [40, 90]: got %d", w.Productivity)
		}
		if w.CodeQuality < 40 || w.CodeQuality > 90 {
			t.Errorf("CodeQuality out of bounds [40, 90]: got %d", w.CodeQuality)
		}
		if w.XP < 0 || w.XP > 100 {
			t.Errorf("XP out of bounds [0, 100]: got %d", w.XP)
		}
		if w.YearsExp < 0 || w.YearsExp > 8 {
			t.Errorf("YearsExp out of bounds [0, 8]: got %d", w.YearsExp)
		}
		if w.ProjectsDone < 0 || w.ProjectsDone > 20 {
			t.Errorf("ProjectsDone out of bounds [0, 20]: got %d", w.ProjectsDone)
		}
		if !validLevels[w.Level] {
			t.Errorf("generated an unrecognized level: %v", w.Level)
		}
	}
}

func TestNewWorker_InitialState(t *testing.T) {
	w, err := worker.NewWorker("FreshHire", worker.RoleQA, 1500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if w.Status != worker.Idle {
		t.Errorf("expected initial status Idle, got %v", w.Status)
	}
	if w.CurrentTaskID != nil {
		t.Errorf("expected no current task on creation, got %v", w.CurrentTaskID)
	}
	if len(w.Relationships) != 0 {
		t.Errorf("expected no relationships on creation, got %d", len(w.Relationships))
	}
}

// generateLevel is unexported, so we exercise it indirectly through
// NewWorker. With these odds (50/35/13/2), the chance every one of 2000
// trials skips the rarest bucket (Lead, 2%) is astronomically small
// (~2e-18), so this is a safe, non-flaky sanity check that all four
// levels are actually reachable.
func TestNewWorker_LevelDistribution_CoversAllLevels(t *testing.T) {
	const iterations = 2000
	seen := map[worker.Level]bool{}

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("DistributionCheck", worker.RoleBackend, 1000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		seen[w.Level] = true
	}

	for _, level := range []worker.Level{worker.Junior, worker.Mid, worker.Senior, worker.Lead} {
		if !seen[level] {
			t.Errorf("level %v was never generated in %d iterations", level, iterations)
		}
	}
}

func TestWorker_TraitUniqueness(t *testing.T) {
	const iterations = 200

	for i := 0; i < iterations; i++ {
		w, err := worker.NewWorker("RandomDev", worker.RoleFrontend, 2000)
		if err != nil {
			t.Fatalf("failed to create worker: %v", err)
		}

		seenTraits := make(map[string]bool)
		for _, trait := range w.Traits {
			if seenTraits[trait.Name] {
				t.Fatalf("duplicate trait detected in Traits: %s on worker %s", trait.Name, w.Name)
			}
			seenTraits[trait.Name] = true
		}

		seenHidden := make(map[string]bool)
		for _, trait := range w.HiddenTraits {
			if seenHidden[trait.Name] {
				t.Fatalf("duplicate trait detected in HiddenTraits: %s on worker %s", trait.Name, w.Name)
			}
			seenHidden[trait.Name] = true
		}
	}
}

// --- GetEffectiveStat ---

func TestWorker_GetEffectiveStat_AppliesTraitModifiers(t *testing.T) {
	w, err := worker.NewWorker("TestDev", worker.RoleBackend, 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	w.Productivity = 50
	w.Traits = []worker.Trait{
		{Name: "Perfectionist", Effects: []worker.Effect{{Stat: worker.StatProductivity, Value: -10}}},
	}
	w.HiddenTraits = []worker.Trait{
		{Name: "Cowboy Coder", Effects: []worker.Effect{{Stat: worker.StatProductivity, Value: 25}}},
	}

	// Base 50 - 10 (Traits) + 25 (HiddenTraits) = 65
	const expected = 65
	if actual := w.GetEffectiveStat(worker.StatProductivity); actual != expected {
		t.Errorf("expected effective productivity %d, got %d", expected, actual)
	}
}

func TestWorker_GetEffectiveStat_ClampsBoundedStats(t *testing.T) {
	tests := []struct {
		name     string
		stat     worker.StatType
		base     int
		modifier int
		want     int
	}{
		{"happiness clamps above 100", worker.StatHappiness, 90, 50, 100},
		{"happiness clamps below 0", worker.StatHappiness, 10, -50, 0},
		{"team spirit clamps above 100", worker.StatTeamSpirit, 90, 50, 100},
		{"team spirit clamps below 0", worker.StatTeamSpirit, 10, -50, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, err := worker.NewWorker("ClampTester", worker.RoleBackend, 1000)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			switch tt.stat {
			case worker.StatHappiness:
				w.Happiness = tt.base
			case worker.StatTeamSpirit:
				w.TeamSpirit = tt.base
			}
			w.Traits = []worker.Trait{
				{Name: "Modifier", Effects: []worker.Effect{{Stat: tt.stat, Value: tt.modifier}}},
			}
			w.HiddenTraits = nil

			if got := w.GetEffectiveStat(tt.stat); got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestWorker_GetEffectiveStat_ProductivityFloorsAtZero(t *testing.T) {
	w, err := worker.NewWorker("FloorTester", worker.RoleBackend, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	w.Productivity = 10
	w.Traits = []worker.Trait{
		{Name: "Disaster", Effects: []worker.Effect{{Stat: worker.StatProductivity, Value: -50}}},
	}
	w.HiddenTraits = nil

	if got := w.GetEffectiveStat(worker.StatProductivity); got != 0 {
		t.Errorf("expected productivity floored at 0, got %d", got)
	}
}

// --- Status & Traits mutation ---

func TestWorker_ChangeStatus(t *testing.T) {
	w, err := worker.NewWorker("StatusTester", worker.RoleQA, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	w.ChangeStatus(worker.BurnedOut)

	if w.Status != worker.BurnedOut {
		t.Errorf("expected status BurnedOut, got %v", w.Status)
	}
}

func TestWorker_AddTrait_IgnoresDuplicates(t *testing.T) {
	w, err := worker.NewWorker("TraitTester", worker.RoleBackend, 1500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	w.Traits = nil // start from a known, empty state

	newTrait := worker.Trait{Name: "Mentor"}
	w.AddTrait(newTrait)

	if len(w.Traits) != 1 || w.Traits[0].Name != "Mentor" {
		t.Fatalf("expected trait to be added, got %+v", w.Traits)
	}

	w.AddTrait(newTrait) // duplicate, should be a no-op

	if len(w.Traits) != 1 {
		t.Errorf("expected duplicate trait to be ignored, got %d traits", len(w.Traits))
	}
}

// --- XP / leveling / promotion ---

func TestWorker_GainXP_IgnoresNonPositiveAmounts(t *testing.T) {
	w, err := worker.NewWorker("XPTester", worker.RoleQA, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	original := w.XP

	w.GainXP(0)
	w.GainXP(-50)

	if w.XP != original {
		t.Errorf("expected XP unchanged, got %d (was %d)", w.XP, original)
	}
}

func TestWorker_GainXP_PromotesAtThreshold(t *testing.T) {
	tests := []struct {
		name          string
		startLevel    worker.Level
		xpToGain      int
		expectedLevel worker.Level
	}{
		{"Junior to Mid", worker.Junior, worker.XPThresholdMid, worker.Mid},
		{"Mid to Senior", worker.Mid, worker.XPThresholdSenior, worker.Senior},
		{"Senior to Lead", worker.Senior, worker.XPThresholdLead, worker.Lead},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, err := worker.NewWorker("Leveler", worker.RoleBackend, 1000)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			w.Level = tt.startLevel
			w.XP = 0

			w.GainXP(tt.xpToGain)

			if w.Level != tt.expectedLevel {
				t.Errorf("expected level %v, got %v", tt.expectedLevel, w.Level)
			}
		})
	}
}

func TestWorker_GainXP_JumpsMultipleLevelsInOneGain(t *testing.T) {
	w, err := worker.NewWorker("FastLearner", worker.RoleBackend, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	w.Level = worker.Junior
	w.XP = 0

	// Enough XP to clear every threshold at once, assuming thresholds
	// are increasing (Mid < Senior < Lead), which matches checkLevelUp's
	// sequential switch logic.
	w.GainXP(worker.XPThresholdLead)

	if w.Level != worker.Lead {
		t.Errorf("expected worker to jump straight to Lead, got %v", w.Level)
	}
}

func TestWorker_Promotion_AppliesStatAndSalaryBoosts(t *testing.T) {
	w, err := worker.NewWorker("Promotee", worker.RoleBackend, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	w.Level = worker.Junior
	w.XP = 0
	w.Salary = 1000
	w.Happiness = 90
	w.Productivity = 50
	w.CodeQuality = 50

	w.GainXP(worker.XPThresholdMid)

	if w.Level != worker.Mid {
		t.Fatalf("expected Mid level, got %v", w.Level)
	}
	if w.Productivity != 60 {
		t.Errorf("expected productivity +10, got %d", w.Productivity)
	}
	if w.CodeQuality != 60 {
		t.Errorf("expected code quality +10, got %d", w.CodeQuality)
	}
	if w.Happiness != 100 { // 90 + 15, capped at 100
		t.Errorf("expected happiness capped at 100, got %d", w.Happiness)
	}
	if want := int(1000 * 1.35); w.Salary != want {
		t.Errorf("expected salary %d after Mid promotion (+35%%), got %d", want, w.Salary)
	}
}

func TestWorker_Promotion_ToLead_SwitchesRoleAndBoostsSalary(t *testing.T) {
	w, err := worker.NewWorker("FutureLead", worker.RoleBackend, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	w.Level = worker.Senior
	w.XP = 0
	w.Salary = 2000
	w.Role = worker.RoleBackend

	w.GainXP(worker.XPThresholdLead)

	if w.Level != worker.Lead {
		t.Fatalf("expected Lead level, got %v", w.Level)
	}
	if w.Role != worker.RoleLead {
		t.Errorf("expected role switched to RoleLead, got %v", w.Role)
	}
	if want := int(2000 * 1.75); w.Salary != want {
		t.Errorf("expected salary %d after Lead promotion (+75%%), got %d", want, w.Salary)
	}
}

func TestWorker_GainXP_AtMaxLevel_DoesNothingFurther(t *testing.T) {
	w, err := worker.NewWorker("AlreadyLead", worker.RoleLead, 5000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	w.Level = worker.Lead
	w.XP = 0
	salaryBefore := w.Salary

	w.GainXP(999999) // an amount that would blow past any real threshold

	if w.Level != worker.Lead {
		t.Errorf("expected level to remain Lead, got %v", w.Level)
	}
	if w.Salary != salaryBefore {
		t.Errorf("expected salary unchanged at max level, got %d (was %d)", w.Salary, salaryBefore)
	}
}
