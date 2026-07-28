package simulation

import (
	"sync"

	"github.com/google/uuid"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// WorkResult is what a worker goroutine reports back after doing one
// tick's worth of work on a single ticket. Plain data only -- IDs and
// a number, never a pointer into shared state -- so it's safe to send
// across a channel from many goroutines at once.
type WorkResult struct {
	WorkerID uuid.UUID
	TicketID uuid.UUID
	Progress int
}

// computeProgress decides how much effort one worker contributes in
// deltaHours. Pure function, no shared state touched -- easy to unit
// test on its own without any goroutines involved.
func ComputeProgress(w *worker.Worker, deltaHours int) int {
	productivity := w.GetEffectiveStat(worker.StatProductivity)
	return (productivity * deltaHours) / 10
}

// runWorkBurst spins up one goroutine per (worker, ticket) assignment,
// lets them all compute concurrently, and waits for every one of them
// before returning. This is "ephemeral" concurrency: no goroutine here
// outlives a single tick, and none of them mutate Ticket/Contract/Company
// state directly -- they only ever write a WorkResult to the channel.
// Applying those results is the caller's job, one at a time, back on the
// single calling goroutine.
func RunWorkBurst(
	assignments map[uuid.UUID]uuid.UUID, // workerID -> ticketID
	workers map[uuid.UUID]*worker.Worker,
	deltaHours int,
) []WorkResult {
	results := make(chan WorkResult, len(assignments))
	var wg sync.WaitGroup

	for workerID, ticketID := range assignments {
		w, ok := workers[workerID]
		if !ok {
			continue
		}

		wg.Add(1)
		go func(w *worker.Worker, workerID, ticketID uuid.UUID) {
			defer wg.Done()
			progress := ComputeProgress(w, deltaHours)
			results <- WorkResult{WorkerID: workerID, TicketID: ticketID, Progress: progress}
		}(w, workerID, ticketID)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]WorkResult, 0, len(assignments))
	for r := range results {
		out = append(out, r)
	}
	return out
}
