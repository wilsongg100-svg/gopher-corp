package worker

import "math/rand"

type StatType string

const (
	StatProductivity   StatType = "Productivity"
	StatCodeQuality    StatType = "CodeQuality"
	StatTechnicalDebt  StatType = "TechnicalDebt"
	StatBugChance      StatType = "BugChance"
	StatDeadlockChance StatType = "DeadlockChance"
	StatTeamSpirit     StatType = "TeamSpirit"
	StatHappiness      StatType = "Happiness"
	StatXP             StatType = "XP"
	StatEmergencySpeed StatType = "EmergencySpeed"
	StatLegacySpeed    StatType = "LegacySpeed"
	StatEventUnlucky   StatType = "EventUnluckyChance"
)

type TraitType string

const (
	Positive TraitType = "Positive"
	Negative TraitType = "Negative"
	Hidden   TraitType = "Hidden"
	Unique   TraitType = "Unique"
)

type Effect struct {
	Stat  StatType
	Value int
}

type Trait struct {
	Name        string
	Description string
	Effects     []Effect
	Type        TraitType
}

// Custom Unique Traits for Story Characters
var UniqueTraits = map[string]Trait{
	"OOPBrainwashing": {
		Name:        "OOP Brainwashing",
		Description: "Tries to write Go like C#, over-complicating data sharing.",
		Type:        Unique,
		Effects: []Effect{
			{Stat: StatDeadlockChance, Value: 25},
			{Stat: StatProductivity, Value: 10},
		},
	},
	"Unlucky": {
		Name:        "Unlucky",
		Description: "Why do bad deploys happen to good developers?",
		Type:        Unique,
		Effects: []Effect{
			{Stat: StatEventUnlucky, Value: 15},
		},
	},
	"AngularCursed": {
		Name:        "Angular Cursed",
		Description: "Tries to over-engineer simple Go code like an Enterprise Module.",
		Type:        Unique,
		Effects: []Effect{
			{Stat: StatTechnicalDebt, Value: 20},
			{Stat: StatProductivity, Value: 20},
		},
	},
}

var traits = []Trait{
	// Positive
	{
		Name:        "Perfectionist",
		Description: "Produces extremely clean code but takes longer to finish tasks.",
		Type:        Positive,
		Effects: []Effect{
			{Stat: StatCodeQuality, Value: 20},
			{Stat: StatProductivity, Value: -10},
		},
	},
	{
		Name:        "Team Player",
		Description: "Improves team spirit and works better with others.",
		Type:        Positive,
		Effects: []Effect{
			{Stat: StatTeamSpirit, Value: 20},
			{Stat: StatHappiness, Value: 10},
		},
	},
	{
		Name:        "Fast Learner",
		Description: "Learns new technologies quickly.",
		Type:        Positive,
		Effects: []Effect{
			{Stat: StatXP, Value: 30},
		},
	},
	{
		Name:        "Documentation Lover",
		Description: "Creates excellent documentation that reduces future maintenance.",
		Type:        Positive,
		Effects: []Effect{
			{Stat: StatTechnicalDebt, Value: -15},
			{Stat: StatProductivity, Value: -5},
		},
	},
	{
		Name:        "Bug Hunter",
		Description: "Finds bugs before clients do.",
		Type:        Positive,
		Effects: []Effect{
			{Stat: StatBugChance, Value: -25},
		},
	},

	// Negative
	{
		Name:        "Cowboy Coder",
		Description: "Works incredibly fast but creates technical debt.",
		Type:        Negative,
		Effects: []Effect{
			{Stat: StatProductivity, Value: 25},
			{Stat: StatTechnicalDebt, Value: 30},
		},
	},
	{
		Name:        "Lazy Programmer",
		Description: "Works slowly unless highly motivated.",
		Type:        Negative,
		Effects: []Effect{
			{Stat: StatProductivity, Value: -20},
		},
	},
	{
		Name:        "Over Engineer",
		Description: "Turns simple tasks into complicated systems.",
		Type:        Negative,
		Effects: []Effect{
			{Stat: StatTechnicalDebt, Value: 20},
			{Stat: StatProductivity, Value: -10},
		},
	},
}

var hiddenTraits = []Trait{
	{
		Name:        "10x Developer",
		Description: "A legendary programmer capable of impossible feats.",
		Type:        Hidden,
		Effects: []Effect{
			{Stat: StatProductivity, Value: 50},
			{Stat: StatCodeQuality, Value: 30},
		},
	},
	{
		Name:        "AI Dependency",
		Description: "Extremely fast but relies too much on AI generated code.",
		Type:        Hidden,
		Effects: []Effect{
			{Stat: StatProductivity, Value: 40},
			{Stat: StatTechnicalDebt, Value: 40},
		},
	},
	{
		Name:        "Legacy Whisperer",
		Description: "Ancient systems fear this developer.",
		Type:        Hidden,
		Effects: []Effect{
			{Stat: StatLegacySpeed, Value: 70},
		},
	},
}

func generateTraits() []Trait {
	count := rand.Intn(2) + 1
	// #nosec G404 -- trait generation does not require cryptographic randomness
	result := make([]Trait, 0, count)

	// Permutation list to prevent duplicates without infinite loops
	perm := rand.Perm(len(traits))
	for i := 0; i < count; i++ {
		result = append(result, traits[perm[i]])
	}

	return result
}

// GenerateHiddenTraits returns 1 hidden trait with a 30% probability
func generateHiddenTraits() []Trait {
	if rand.Intn(100) < 30 { // 30% chance
		return []Trait{
			hiddenTraits[rand.Intn(len(hiddenTraits))],
		}
	}
	return []Trait{}
}
