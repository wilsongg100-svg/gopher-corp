package worker

import (
	"time"

	"github.com/google/uuid"
)

type RelationshipType string

const (
	Friends RelationshipType = "Friends"
	Mentor  RelationshipType = "Mentor"
	Rivals  RelationshipType = "Rivals"
	Neutral RelationshipType = "Neutral"
)

type RelationshipEvent struct {
	Description string
	Impact      int
	Date        time.Time
}

type Relationship struct {
	WorkerID uuid.UUID

	// Relationship strength
	Score int // -100 to 100

	// Type of relationship
	Type RelationshipType

	// Shared history
	Events []RelationshipEvent
}
