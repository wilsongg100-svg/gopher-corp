package event

import "time"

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
)

type Event struct {
	Type      Type
	Message   string
	Timestamp time.Time
}

func New(t Type, message string) Event {
	return Event{
		Type:      t,
		Message:   message,
		Timestamp: time.Now(),
	}
}
