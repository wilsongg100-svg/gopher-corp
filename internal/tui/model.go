package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/config"
)

// Screen identifies which "page" of the TUI is currently active.
type Screen int

const (
	ScreenMenu Screen = iota
	ScreenDashboard
	ScreenContracts
)

// Model is the single top-level bubbletea model for the whole app.
// Each screen gets its own update*/view* pair in a separate file,
// dispatched from here based on CurrentScreen.
type Model struct {
	GameConfig *config.Config

	CurrentScreen Screen
	Quitting      bool

	// Menu screen state
	MenuCursor  int
	MenuOptions []string
}

// NewModel builds the initial model, starting on the menu screen.
func NewModel(cfg *config.Config) Model {
	return Model{
		GameConfig:    cfg,
		CurrentScreen: ScreenMenu,
		MenuOptions:   []string{"New Game", "Quit"},
	}
}

func (m Model) Init() tea.Cmd {
	return nil // game tick command will be wired in here later
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Global keys that apply no matter which screen we're on.
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "ctrl+c" {
			m.Quitting = true
			return m, tea.Quit
		}
	}

	switch m.CurrentScreen {
	case ScreenMenu:
		return m.updateMenu(msg)
	case ScreenDashboard:
		return m.updateDashboard(msg)
	case ScreenContracts:
		return m.updateContracts(msg)
	}

	return m, nil
}

func (m Model) View() string {
	if m.Quitting {
		return "Exiting simulation. Goodbye!\n"
	}

	switch m.CurrentScreen {
	case ScreenMenu:
		return m.viewMenu()
	case ScreenDashboard:
		return m.viewDashboard()
	case ScreenContracts:
		return m.viewContracts()
	default:
		return ""
	}
}
