package worker

import (
	"errors"
	"math/rand"

	"github.com/google/uuid"
)

var (
	ErrEmptyWorkerName = errors.New("worker name cannot be empty")
	ErrNegativeSalary  = errors.New("salary cannot be negative")
)

type Worker struct {
	ID   uuid.UUID
	Name string

	// Career
	Role  Role
	Level Level

	Salary int

	// Core Stats (0-100)
	Happiness  int
	Fatigue    int
	Burnout    int
	TeamSpirit int

	// Performance
	Productivity int
	CodeQuality  int

	// Experience
	XP           int
	YearsExp     int
	ProjectsDone int

	Status Status

	Traits       []Trait
	HiddenTraits []Trait

	CurrentTaskID *uuid.UUID

	Relationships []Relationship
}

func NewWorker(name string, role Role, salary int) (*Worker, error) {
	if name == "" {
		return nil, ErrEmptyWorkerName
	}
	if salary < 0 {
		return nil, ErrNegativeSalary
	}

	return &Worker{
		ID: uuid.New(),

		Name: name,

		// Career
		Role:  role,
		Level: generateLevel(),

		Salary: salary,

		// Core Stats
		Happiness:  randomRange(60, 100),
		Fatigue:    randomRange(0, 20),
		Burnout:    randomRange(0, 10),
		TeamSpirit: randomRange(40, 80),

		// Performance
		Productivity: randomRange(40, 90),
		CodeQuality:  randomRange(40, 90),

		// Experience
		XP:           randomRange(0, 100),
		YearsExp:     randomRange(0, 8),
		ProjectsDone: randomRange(0, 20),

		Status: Idle,

		Traits:       generateTraits(),
		HiddenTraits: generateHiddenTraits(),

		CurrentTaskID: nil,

		Relationships: []Relationship{},
	}, nil
}

func randomRange(min, max int) int {
	// #nosec G404
	return rand.Intn(max-min+1) + min
}

func generateLevel() Level {
	// #nosec G404
	chance := rand.Intn(100)

	switch {
	case chance < 50:
		return Junior // 50%

	case chance < 85:
		return Mid // 35%

	case chance < 98:
		return Senior // 13%

	default:
		return Lead // 2%
	}
}

func (w *Worker) GetEffectiveStat(stat StatType) int {
	baseVal := 0

	// Map base fields to StatTypes
	switch stat {
	case StatProductivity:
		baseVal = w.Productivity
	case StatCodeQuality:
		baseVal = w.CodeQuality
	case StatTeamSpirit:
		baseVal = w.TeamSpirit
	case StatHappiness:
		baseVal = w.Happiness
	default:
		baseVal = 0
	}

	// Sum up all trait modifiers
	modifier := 0
	allTraits := append([]Trait{}, w.Traits...)
	allTraits = append(allTraits, w.HiddenTraits...)

	for _, trait := range allTraits {
		for _, effect := range trait.Effects {
			if effect.Stat == stat {
				modifier += effect.Value
			}
		}
	}

	finalVal := baseVal + modifier

	// Clamp stats that have hard bounds [0 - 100]
	if stat == StatHappiness || stat == StatTeamSpirit {
		if finalVal < 0 {
			return 0
		}
		if finalVal > 100 {
			return 100
		}
	}

	// Productivity and Quality shouldn't drop below 0
	if finalVal < 0 {
		return 0
	}

	return finalVal
}

func (w *Worker) GainXP(amount int) {
	if amount <= 0 {
		return
	}

	w.XP += amount
	w.checkLevelUp()
}

func (w *Worker) checkLevelUp() {
	for {
		promoted := false

		switch w.Level {
		case Junior:
			if w.XP >= XPThresholdMid {
				w.promote(Mid)
				promoted = true
			}
		case Mid:
			if w.XP >= XPThresholdSenior {
				w.promote(Senior)
				promoted = true
			}
		case Senior:
			if w.XP >= XPThresholdLead {
				w.promote(Lead)
				promoted = true
			}
		case Lead:
			// Max level reached
			return
		}

		// If promoted, loop again in case they gained enough XP to jump multiple levels at once
		if !promoted {
			break
		}
	}
}

func (w *Worker) promote(newLevel Level) {
	w.Level = newLevel

	// Base stat boosts on promotion
	w.Productivity += 10
	w.CodeQuality += 10

	// Boost Happiness on promotion (getting a raise/title feels good!)
	w.Happiness = min(100, w.Happiness+15)

	// Automatic salary increase on leveling up
	switch newLevel {
	case Mid:
		w.Salary = int(float64(w.Salary) * 1.35) // +35% salary
	case Senior:
		w.Salary = int(float64(w.Salary) * 1.50) // +50% salary
	case Lead:
		w.Role = RoleLead                        // Automatic role switch to Tech Lead
		w.Salary = int(float64(w.Salary) * 1.75) // +75% salary
	}

	// Trigger a news/log event if you have an event system:
	// fmt.Printf("🎉 %s leveled up to %s!\n", w.Name, w.Level)
}

func (w *Worker) ChangeStatus(newStatus Status) {
	w.Status = newStatus
}

func (w *Worker) AddTrait(newTrait Trait) {
	for _, t := range w.Traits {
		if t.Name == newTrait.Name {
			return // Already has this trait
		}
	}
	w.Traits = append(w.Traits, newTrait)
}
