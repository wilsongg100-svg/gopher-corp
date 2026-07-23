package event

import (
	"fmt"
	"time"
)

type Event struct {
	Type      Type      `json:"type"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

func New(t Type, message string) Event {
	return Event{
		Type:      t,
		Message:   message,
		Timestamp: time.Now(),
	}
}

func (e Event) String() string {
	ts := e.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	return fmt.Sprintf("[%s] (%s) %s", ts.Format("15:04:05"), e.Type, e.Message)
}

// --- Helper Constructors for Every Event Type ---

func NewPRSubmitted(author string) Event {
	return New(TypePRSubmitted, fmt.Sprintf("%s submitted a new PR.", author))
}

func NewPRReviewed(reviewer string, approved bool) Event {
	status := "approved"
	if !approved {
		status = "requested changes on"
	}
	return New(TypePRReviewed, fmt.Sprintf("%s %s the PR.", reviewer, status))
}

func NewDeployment(version string, success bool) Event {
	status := "succeeded"
	if !success {
		status = "failed"
	}
	return New(TypeDeployment, fmt.Sprintf("Deployment of %s %s.", version, status))
}

func NewPromotion(workerName string, newRole string) Event {
	return New(TypePromotion, fmt.Sprintf("%s was promoted to %s!", workerName, newRole))
}

func NewBugFound(developer string) Event {
	return New(TypeBugFound, fmt.Sprintf("Bug introduced by %s during review.", developer))
}

func NewDeadlock(context string) Event {
	return New(TypeDeadlock, fmt.Sprintf("Deadlock detected in %s!", context))
}

func NewContractWon(client string) Event {
	return New(TypeContractWon, fmt.Sprintf("Contract won with %s!", client))
}

func NewContractDone(client string) Event {
	return New(TypeContractDone, fmt.Sprintf("Contract completed for %s.", client))
}

// --- Fun & Chaos Event Constructors ---

func NewCoffeeSpilled(workerName string) Event {
	return New(TypeCoffeeSpilled, fmt.Sprintf("%s spilled espresso on their Mechanical Keyboard! +10 Fatigue.", workerName))
}

func NewStagingNuked(workerName string) Event {
	return New(TypeStagingNuked, fmt.Sprintf("%s accidentally dropped the production database tables on Staging!", workerName))
}

func NewRubberDuckMoment(workerName string) Event {
	return New(TypeRubberDuckMoment, fmt.Sprintf("%s explained the bug to a rubber duck and had an epiphany!", workerName))
}

func NewProdOutage(service string) Event {
	return New(TypeProdOutage, fmt.Sprintf("🔥 %s is DOWN in production! PagerDuty is screaming!", service))
}

func NewRefactorRabbitHole(workerName string, files int) Event {
	return New(TypeRefactorRabbitHole, fmt.Sprintf("%s started 'quick cleanup' and ended up touching %d files...", workerName, files))
}

func NewMergeConflict(workerName string) Event {
	return New(TypeMergeConflict, fmt.Sprintf("%s is wrestling with a 400-line git merge conflict.", workerName))
}

func NewMeetingOverrun(durationMins int) Event {
	return New(TypeMeetingOverrun, fmt.Sprintf("Quick 15-min standup ran over by %d minutes. Productivity plummeted.", durationMins))
}

func NewCoffeeEmpty() Event {
	return New(TypeCoffeeEmpty, "☕ The espresso machine is out of beans! Panic ensues across the office.")
}

func NewDNSWaiting() Event {
	return New(TypeDNSWaiting, "Staring at terminal waiting for DNS propagation...")
}

func NewVibeCoding(workerName string) Event {
	return New(TypeVibeCoding, fmt.Sprintf("%s put on lofi beats and pumped out 500 lines of bug-free Go code!", workerName))
}
