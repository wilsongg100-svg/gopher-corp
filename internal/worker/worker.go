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
	return rand.Intn(max-min+1) + min
}

func generateLevel() Level {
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

/* func (w *Worker) GainXP(...)
func (w *Worker) ChangeStatus(...)
func (w *Worker) AddTrait(...) */
