package simulation

import (
	"errors"
	"math/rand"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
	"github.com/wilsongg100-svg/gopher-corp/internal/event"
	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

var ErrNilCompany = errors.New("simulation requires a non-nil company")

type Simulation struct {
	Company *company.Company

	TimeScale int // multiplies how many in-game hours pass per real tick

	CurrentDay  int
	CurrentHour int

	IsRunning bool
}

func NewSimulation(c *company.Company) (*Simulation, error) {
	if c == nil {
		return nil, ErrNilCompany
	}

	return &Simulation{
		Company:   c,
		TimeScale: 1,
		IsRunning: true,
	}, nil
}

// Tick advances the game by deltaHours of in-game time. It mutates the
// Simulation's Company in place and returns whatever happened as a list
// of Events for the caller (tui) to display. This is the ONLY function
// allowed to change Contract/Ticket/Company state -- the goroutines
// inside runWorkBurst only ever compute and report, never mutate.
func (s *Simulation) Tick(deltaHours int) []event.Event {
	var events []event.Event
	c := s.Company

	// 1. Pay salaries.
	// Simplification for now: full salary charged every tick regardless
	// of deltaHours. Fine until TimeScale needs to affect payroll too.
	c.PaySalaries()

	// 2. Advance the in-game clock.
	s.CurrentHour += deltaHours
	for s.CurrentHour >= 24 {
		s.CurrentHour -= 24
		s.CurrentDay++
	}

	// 3. Build lookups: which worker is on which ticket, right now.
	workersByID := make(map[uuid.UUID]*worker.Worker, len(c.Workers))
	for _, w := range c.Workers {
		if w != nil {
			workersByID[w.ID] = w
		}
	}

	assignments := make(map[uuid.UUID]uuid.UUID)      // workerID -> ticketID
	ticketsByID := make(map[uuid.UUID]*ticket.Ticket) // ticketID -> ticket
	contractByTicket := make(map[uuid.UUID]*contract.Contract)

	for _, ctr := range c.ActiveContracts {
		for _, t := range ctr.Tickets {
			if t.Status != ticket.StatusInProgress || t.AssignedWorker == nil {
				continue
			}
			assignments[*t.AssignedWorker] = t.ID
			ticketsByID[t.ID] = t
			contractByTicket[t.ID] = ctr
		}
	}

	// 4. Run the actual concurrent work burst for this tick.
	results := RunWorkBurst(assignments, workersByID, deltaHours)

	// 5. Apply every result. This is where state actually changes.
	for _, r := range results {
		t, ok := ticketsByID[r.TicketID]
		if !ok {
			continue
		}

		finished := t.ApplyProgress(r.Progress)
		if !finished {
			continue
		}

		w := workersByID[r.WorkerID]
		ctr := contractByTicket[r.TicketID]
		if w == nil || ctr == nil {
			continue
		}

		// Small chance a finished ticket spawns a bug: a brand new
		// ticket added to the same contract's backlog.
		if rand.Intn(100) < w.GetEffectiveStat(worker.StatBugChance) {
			bug, err := ticket.NewTicket(ctr.Client, "Fix bug found in \""+t.Title+"\"", ticket.PriorityHigh, 2)
			if err == nil {
				ctr.AddTicket(bug)
				events = append(events, event.NewBugFound(w.Name))
			}
		}

		if ctr.AllTicketsDone() {
			if err := c.CompleteContract(ctr.ID); err == nil {
				events = append(events, event.NewContractDone(ctr.Client))
			}
		}
	}

	// 6. Check deadlines on whatever's still active after step 5.
	for _, ctr := range c.ActiveContracts {
		deadlineReached := ctr.Tick(deltaHours)
		if deadlineReached && !ctr.AllTicketsDone() {
			_ = c.FailContract(ctr.ID)
		}
	}

	return events
}
