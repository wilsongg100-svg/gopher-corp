package event

// Type identifies what kind of thing happened. Plain data, no bus or
// dispatcher needed at this scale — engine appends Events, tui reads them.
type Type string

const (
	TypePRSubmitted  Type = "pr_submitted"
	TypePRReviewed   Type = "pr_reviewed"
	TypeDeployment   Type = "deployment"
	TypePromotion    Type = "promotion"
	TypeBugFound     Type = "bug_found"
	TypeDeadlock     Type = "deadlock"
	TypeContractWon  Type = "contract_won"
	TypeContractDone Type = "contract_done"

	// Chaos & Office Humor
	TypeCoffeeSpilled      Type = "coffee_spilled"
	TypeStagingNuked       Type = "staging_nuked"
	TypeRubberDuckMoment   Type = "rubber_duck_moment"
	TypeProdOutage         Type = "prod_outage"
	TypeRefactorRabbitHole Type = "refactor_rabbit_hole"
	TypeMergeConflict      Type = "merge_conflict"
	TypeMeetingOverrun     Type = "meeting_overrun"
	TypeCoffeeEmpty        Type = "coffee_empty"
	TypeDNSWaiting         Type = "dns_waiting"
	TypeVibeCoding         Type = "vibe_coding"
)
