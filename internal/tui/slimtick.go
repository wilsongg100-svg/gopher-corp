package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// simTickMsg is sent once per real-time interval to advance the game
// simulation by one in-game hour (for now -- TimeScale will multiply
// this once it's actually wired up).
type simTickMsg time.Time

const simTickInterval = time.Second

func simTickCmd() tea.Cmd {
	return tea.Tick(simTickInterval, func(t time.Time) tea.Msg {
		return simTickMsg(t)
	})
}

// isGameplayScreen reports whether the simulation clock should be
// running on the current screen. Menu/story/setup/tutorial screens are
// "paused" -- no salary drain, no contract progress -- while the player
// reads at their own pace.
func (m Model) isGameplayScreen() bool {
	switch m.CurrentScreen {
	case ScreenDashboard, ScreenOffice, ScreenActivity, ScreenProjects, ScreenMaintenance, ScreenContracts:
		return true
	default:
		return false
	}
}
