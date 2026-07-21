package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/config"
)

// Screen identifies which "page" of the TUI is currently active.
type Screen int

const (
	ScreenMenu Screen = iota
	ScreenStory
	ScreenCompanyName
	ScreenPositions
	ScreenTutorial1
	ScreenTutorial2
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
	MenuMessage string

	// Story screen state
	StoryPageIndex int

	// Company naming screen state
	CompanyNameInput textinput.Model
	CompanyName      string

	// Position assignment screen state
	TeamMembers    []TeamMember
	PositionCursor int

	// Tutorial screens state
	Tutorial1PageIndex int
	Tutorial2PageIndex int

	// Company progress, fed by tutorials/contracts
	Cash                  int
	Reputation            int
	ContractBoardUnlocked bool
}

// NewModel builds the initial model, starting on the menu screen.
func NewModel(cfg *config.Config) Model {
	ti := textinput.New()
	ti.Placeholder = "Gopher Consultants Corp."
	ti.CharLimit = 40
	ti.Width = 40
	ti.Focus()

	return Model{
		GameConfig:       cfg,
		CurrentScreen:    ScreenMenu,
		MenuOptions:      []string{"New Game", "Continue", "Quit"},
		CompanyNameInput: ti,
		TeamMembers:      defaultTeamMembers(),
		Cash:             cfg.StartingCash,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Global key that applies no matter which screen we're on.
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "ctrl+c" {
			m.Quitting = true
			return m, tea.Quit
		}
	}

	switch m.CurrentScreen {
	case ScreenMenu:
		return m.updateMenu(msg)
	case ScreenStory:
		return m.updateStory(msg)
	case ScreenCompanyName:
		return m.updateCompanyName(msg)
	case ScreenPositions:
		return m.updatePositions(msg)
	case ScreenTutorial1:
		return m.updateTutorial1(msg)
	case ScreenTutorial2:
		return m.updateTutorial2(msg)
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
	case ScreenStory:
		return m.viewStory()
	case ScreenCompanyName:
		return m.viewCompanyName()
	case ScreenPositions:
		return m.viewPositions()
	case ScreenTutorial1:
		return m.viewTutorial1()
	case ScreenTutorial2:
		return m.viewTutorial2()
	case ScreenDashboard:
		return m.viewDashboard()
	case ScreenContracts:
		return m.viewContracts()
	default:
		return ""
	}
}
