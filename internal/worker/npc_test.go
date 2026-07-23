package worker_test

import (
	"testing"

	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

func TestNewNpc(t *testing.T) {
	tests := []struct {
		name                 string
		expectedRole         worker.Role
		expectedLevel        worker.Level
		expectedSalary       int
		expectedHappiness    int
		expectedFatigue      int
		expectedBurnout      int
		expectedProductivity int
		expectedCodeQuality  int
		expectedYearsExp     int
		expectedStatus       worker.Status
		expectedTraitCount   int
		expectError          bool
	}{
		{
			name:                 "Player",
			expectedRole:         worker.Role("Backend"),
			expectedLevel:        worker.Senior,
			expectedSalary:       0,
			expectedHappiness:    70,
			expectedFatigue:      10,
			expectedBurnout:      15,
			expectedProductivity: 85,
			expectedCodeQuality:  90,
			expectedYearsExp:     5,
			expectedStatus:       worker.Working,
			expectedTraitCount:   1,
			expectError:          false,
		},
		{
			name:                 "Peter",
			expectedRole:         worker.Role("Fullstack"),
			expectedLevel:        worker.Junior,
			expectedSalary:       1800,
			expectedHappiness:    100,
			expectedFatigue:      0,
			expectedBurnout:      0,
			expectedProductivity: 50,
			expectedCodeQuality:  95,
			expectedYearsExp:     0,
			expectedStatus:       worker.Working,
			expectedTraitCount:   1,
			expectError:          false,
		},
		{
			name:                 "Luis",
			expectedRole:         worker.Role("Backend"),
			expectedLevel:        worker.Mid,
			expectedSalary:       2500,
			expectedHappiness:    35,
			expectedFatigue:      30,
			expectedBurnout:      40,
			expectedProductivity: 75,
			expectedCodeQuality:  60,
			expectedYearsExp:     4,
			expectedStatus:       worker.Working,
			expectedTraitCount:   2,
			expectError:          false,
		},
		{
			name:                 "Asrino",
			expectedRole:         worker.Role("Frontend"),
			expectedLevel:        worker.Mid,
			expectedSalary:       2500,
			expectedHappiness:    45,
			expectedFatigue:      25,
			expectedBurnout:      30,
			expectedProductivity: 90,
			expectedCodeQuality:  50,
			expectedYearsExp:     4,
			expectedStatus:       worker.Working,
			expectedTraitCount:   1,
			expectError:          false,
		},
		{
			name:        "Unknown NPC",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, err := worker.NewNpc(tt.name)

			if tt.expectError {
				if err == nil {
					t.Fatalf("expected error for unknown NPC %q, got nil", tt.name)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.name, err)
			}

			if w.Name != tt.name {
				t.Errorf("expected name %q, got %q", tt.name, w.Name)
			}

			if w.Role != tt.expectedRole {
				t.Errorf("expected role %v, got %v", tt.expectedRole, w.Role)
			}

			if w.Level != tt.expectedLevel {
				t.Errorf("expected level %v, got %v", tt.expectedLevel, w.Level)
			}

			if w.Salary != tt.expectedSalary {
				t.Errorf("expected salary %d, got %d", tt.expectedSalary, w.Salary)
			}

			if w.Happiness != tt.expectedHappiness {
				t.Errorf("expected happiness %d, got %d", tt.expectedHappiness, w.Happiness)
			}

			if w.Fatigue != tt.expectedFatigue {
				t.Errorf("expected fatigue %d, got %d", tt.expectedFatigue, w.Fatigue)
			}

			if w.Burnout != tt.expectedBurnout {
				t.Errorf("expected burnout %d, got %d", tt.expectedBurnout, w.Burnout)
			}

			if w.Productivity != tt.expectedProductivity {
				t.Errorf("expected productivity %d, got %d", tt.expectedProductivity, w.Productivity)
			}

			if w.CodeQuality != tt.expectedCodeQuality {
				t.Errorf("expected code quality %d, got %d", tt.expectedCodeQuality, w.CodeQuality)
			}

			if w.YearsExp != tt.expectedYearsExp {
				t.Errorf("expected years exp %d, got %d", tt.expectedYearsExp, w.YearsExp)
			}

			if w.Status != tt.expectedStatus {
				t.Errorf("expected status %v, got %v", tt.expectedStatus, w.Status)
			}

			if len(w.Traits) != tt.expectedTraitCount {
				t.Errorf("expected %d traits, got %d", tt.expectedTraitCount, len(w.Traits))
			}
		})
	}
}
