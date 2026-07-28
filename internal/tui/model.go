package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/config"
	"github.com/wilsongg100-svg/gopher-corp/internal/event"
	"github.com/wilsongg100-svg/gopher-corp/internal/simulation"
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
	ScreenOffice
	ScreenActivity
	ScreenProjects
	ScreenMaintenance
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

	// Position assignment screen state -- this is setup data used BEFORE
	// the real company.Company/worker.Worker instances exist. Once
	// confirmed, it's used to build the real domain objects once and
	// then never touched again.
	Founders       []FounderSetup
	PositionCursor int
	PositionsError string

	// Tutorial screens state
	Tutorial1PageIndex int
	Tutorial2PageIndex int

	// Real domain state, created once team setup is confirmed.
	Company *company.Company
	Sim     *simulation.Simulation

	ContractBoardUnlocked bool

	// Dashboard hub state
	DashboardCursor  int
	DashboardOptions []string

	// Activity feed state -- Events is fed by real simulation ticks once
	// Sim exists; it starts empty rather than with mock data now.
	Events         []event.Event
	ActivityScroll int

	// Maintenance / ticket creation state
	OldProjects        []oldProjectStub
	MaintenanceCursor  int
	InTicketCreation   bool
	TicketWorkerCursor int
	TicketMessage      string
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
		Founders:         defaultFounders(),

		DashboardOptions: []string{"Office", "Activity Feed", "Projects", "Maintenance", "Contracts", "Back to Menu"},

		OldProjects: defaultOldProjects(),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, simTickCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Global key that applies no matter which screen we're on.
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "ctrl+c" {
			m.Quitting = true
			return m, tea.Quit
		}
	}

	// Global simulation heartbeat. Paused on menu/story/setup/tutorial
	// screens -- see isGameplayScreen.
	if _, ok := msg.(simTickMsg); ok {
		if m.Sim != nil && m.isGameplayScreen() {
			newEvents := m.Sim.Tick(1)
			if len(newEvents) > 0 {
				m.Events = append(newEvents, m.Events...) // newest first
			}
		}
		return m, simTickCmd()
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
	case ScreenOffice:
		return m.updateOffice(msg)
	case ScreenActivity:
		return m.updateActivity(msg)
	case ScreenProjects:
		return m.updateProjects(msg)
	case ScreenMaintenance:
		return m.updateMaintenance(msg)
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
	case ScreenOffice:
		return m.viewOffice()
	case ScreenActivity:
		return m.viewActivity()
	case ScreenProjects:
		return m.viewProjects()
	case ScreenMaintenance:
		return m.viewMaintenance()
	case ScreenContracts:
		return m.viewContracts()
	default:
		return ""
	}
}
