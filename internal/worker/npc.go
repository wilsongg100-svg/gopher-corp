package worker

import (
	"fmt"
)

// NewFoundingMember creates deterministic founding workers with their narrative-driven stats and traits.
func NewNpc(name string) (*Worker, error) {
	switch name {
	case "Player":
		w, _ := NewWorker("Player", Role("Backend"), 0) // Founder taking $0 initial salary
		w.Level = Senior
		w.Happiness = 70
		w.Fatigue = 10
		w.Burnout = 15
		w.Productivity = 85
		w.CodeQuality = 90
		w.YearsExp = 5
		w.Status = Working
		w.Traits = []Trait{
			{
				Name:        "Founder Scars",
				Description: "5 years of backend battle experience. Resilient under pressure.",
				Type:        Positive,
				Effects:     []Effect{{Stat: StatEmergencySpeed, Value: 30}},
			},
		}
		return w, nil

	case "Peter":
		w, _ := NewWorker("Peter", Role("Fullstack"), 1800)
		w.Level = Junior
		w.Happiness = 100
		w.Fatigue = 0
		w.Burnout = 0
		w.Productivity = 50
		w.CodeQuality = 95
		w.YearsExp = 0
		w.Status = Working
		w.Traits = []Trait{
			{
				Name:        "Perfectionist",
				Description: "Produces extremely clean code but takes longer to finish tasks.",
				Type:        Positive,
				Effects: []Effect{
					{Stat: StatCodeQuality, Value: 20},
					{Stat: StatProductivity, Value: -10},
				},
			},
		}
		return w, nil

	case "Luis":
		w, _ := NewWorker("Luis", Role("Backend"), 2500)
		w.Level = Mid
		w.Happiness = 35 // Burnt out from .NET Framework WebForms
		w.Fatigue = 30
		w.Burnout = 40
		w.Productivity = 75
		w.CodeQuality = 60
		w.YearsExp = 4
		w.Status = Working
		w.Traits = []Trait{
			UniqueTraits["OOPBrainwashing"],
			UniqueTraits["Unlucky"],
		}
		return w, nil

	case "Asrino":
		w, _ := NewWorker("Asrino", Role("Frontend"), 2500)
		w.Level = Mid
		w.Happiness = 45 // Exhausted by RxJS observables
		w.Fatigue = 25
		w.Burnout = 30
		w.Productivity = 90
		w.CodeQuality = 50
		w.YearsExp = 4
		w.Status = Working
		w.Traits = []Trait{
			UniqueTraits["AngularCursed"],
		}
		return w, nil

	default:
		return nil, fmt.Errorf("unknown founding member: %s", name)
	}
}
