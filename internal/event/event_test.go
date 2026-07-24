package event_test

import (
	"strings"
	"testing"
	"time"

	"github.com/wilsongg100-svg/gopher-corp/internal/event"
)

func TestNew(t *testing.T) {
	before := time.Now().UTC()
	msg := "Deployed v1.0 to production"
	e := event.New(event.TypeDeployment, msg)
	after := time.Now().UTC()

	if e.Type != event.TypeDeployment {
		t.Errorf("expected event type %v, got %v", event.TypeDeployment, e.Type)
	}

	if e.Message != msg {
		t.Errorf("expected message %q, got %q", msg, e.Message)
	}

	if e.Timestamp.Before(before) || e.Timestamp.After(after) {
		t.Errorf("expected timestamp between %v and %v, got %v", before, after, e.Timestamp)
	}
}

func TestEvent_String(t *testing.T) {
	fixedTime := time.Date(2026, time.July, 23, 14, 30, 0, 0, time.UTC)
	e := event.Event{
		Type:      event.TypePromotion,
		Message:   "Peter promoted to Mid engineer!",
		Timestamp: fixedTime,
	}

	expected := "[14:30:00] (promotion) Peter promoted to Mid engineer!"
	if got := e.String(); got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestHelperConstructors(t *testing.T) {
	tests := []struct {
		name             string
		event            event.Event
		expectedType     event.Type
		expectedMsgPiece string
	}{
		// Standard Work Events
		{
			name:             "PRSubmitted",
			event:            event.NewPRSubmitted("Asrino"),
			expectedType:     event.TypePRSubmitted,
			expectedMsgPiece: "Asrino submitted a new PR.",
		},
		{
			name:             "PRReviewed Approved",
			event:            event.NewPRReviewed("Luis", true),
			expectedType:     event.TypePRReviewed,
			expectedMsgPiece: "Luis approved the PR.",
		},
		{
			name:             "PRReviewed Rejected",
			event:            event.NewPRReviewed("Luis", false),
			expectedType:     event.TypePRReviewed,
			expectedMsgPiece: "Luis requested changes on the PR.",
		},
		{
			name:             "Deployment Success",
			event:            event.NewDeployment("v1.2.0", true),
			expectedType:     event.TypeDeployment,
			expectedMsgPiece: "Deployment of v1.2.0 succeeded.",
		},
		{
			name:             "Deployment Failure",
			event:            event.NewDeployment("v1.2.0", false),
			expectedType:     event.TypeDeployment,
			expectedMsgPiece: "Deployment of v1.2.0 failed.",
		},
		{
			name:             "Promotion",
			event:            event.NewPromotion("Peter", "Senior Engineer"),
			expectedType:     event.TypePromotion,
			expectedMsgPiece: "Peter was promoted to Senior Engineer!",
		},
		{
			name:             "BugFound",
			event:            event.NewBugFound("Luis"),
			expectedType:     event.TypeBugFound,
			expectedMsgPiece: "Bug introduced by Luis during review.",
		},
		{
			name:             "Deadlock",
			event:            event.NewDeadlock("Goroutine pool"),
			expectedType:     event.TypeDeadlock,
			expectedMsgPiece: "Deadlock detected in Goroutine pool!",
		},
		{
			name:             "ContractWon",
			event:            event.NewContractWon("Pedro BBQ"),
			expectedType:     event.TypeContractWon,
			expectedMsgPiece: "Contract won with Pedro BBQ!",
		},
		{
			name:             "ContractDone",
			event:            event.NewContractDone("Pedro BBQ"),
			expectedType:     event.TypeContractDone,
			expectedMsgPiece: "Contract completed for Pedro BBQ.",
		},

		// Fun & Chaos Events
		{
			name:             "CoffeeSpilled",
			event:            event.NewCoffeeSpilled("Peter"),
			expectedType:     event.TypeCoffeeSpilled,
			expectedMsgPiece: "Peter spilled espresso",
		},
		{
			name:             "StagingNuked",
			event:            event.NewStagingNuked("Luis"),
			expectedType:     event.TypeStagingNuked,
			expectedMsgPiece: "dropped the production database",
		},
		{
			name:             "RubberDuckMoment",
			event:            event.NewRubberDuckMoment("Asrino"),
			expectedType:     event.TypeRubberDuckMoment,
			expectedMsgPiece: "explained the bug to a rubber duck",
		},
		{
			name:             "ProdOutage",
			event:            event.NewProdOutage("Auth Service"),
			expectedType:     event.TypeProdOutage,
			expectedMsgPiece: "Auth Service is DOWN in production",
		},
		{
			name:             "RefactorRabbitHole",
			event:            event.NewRefactorRabbitHole("Luis", 42),
			expectedType:     event.TypeRefactorRabbitHole,
			expectedMsgPiece: "ended up touching 42 files",
		},
		{
			name:             "MergeConflict",
			event:            event.NewMergeConflict("Peter"),
			expectedType:     event.TypeMergeConflict,
			expectedMsgPiece: "wrestling with a 400-line git merge conflict",
		},
		{
			name:             "MeetingOverrun",
			event:            event.NewMeetingOverrun(45),
			expectedType:     event.TypeMeetingOverrun,
			expectedMsgPiece: "ran over by 45 minutes",
		},
		{
			name:             "CoffeeEmpty",
			event:            event.NewCoffeeEmpty(),
			expectedType:     event.TypeCoffeeEmpty,
			expectedMsgPiece: "out of beans",
		},
		{
			name:             "DNSWaiting",
			event:            event.NewDNSWaiting(),
			expectedType:     event.TypeDNSWaiting,
			expectedMsgPiece: "waiting for DNS propagation",
		},
		{
			name:             "VibeCoding",
			event:            event.NewVibeCoding("Asrino"),
			expectedType:     event.TypeVibeCoding,
			expectedMsgPiece: "put on lofi beats and pumped out 500 lines",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.event.Type != tt.expectedType {
				t.Errorf("expected type %v, got %v", tt.expectedType, tt.event.Type)
			}
			if !strings.Contains(tt.event.Message, tt.expectedMsgPiece) {
				t.Errorf("expected message to contain %q, got %q", tt.expectedMsgPiece, tt.event.Message)
			}
			if tt.event.Timestamp.IsZero() {
				t.Error("expected non-zero timestamp")
			}
		})
	}
}
