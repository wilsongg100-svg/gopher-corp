package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/company"
	"github.com/wilsongg100-svg/gopher-corp/internal/simulation"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// availableRoles are the real domain roles a founder can be assigned to
// during setup.
var availableRoles = []worker.Role{
	worker.RoleBackend,
	worker.RoleFrontend,
	worker.RoleDevOps,
	worker.RoleQA,
	worker.RoleLead,
}

// founderSalary is a deliberately small placeholder. Simulation.Tick
// currently charges a worker's full Salary every single tick, so this
// number needs to stay small relative to GameConfig.StartingCash until
// a real salary-per-time-period model exists. Tune this once the
// economy gets a real balancing pass.
const founderSalary = 5

// founderHappiness gives the founding team their story-accurate starting
// moods (see the prologue) instead of NewWorker's random 60-100 default.
var founderHappiness = map[string]int{
	"You":    70,
	"Peter":  100,
	"Luis":   35,
	"Asrino": 45,
}

// FounderSetup is pure TUI-only setup data, used only before the real
// company.Company/worker.Worker instances exist. Once the player
// confirms their choices, buildWorkersFromFounders turns this into real
// domain objects and this struct is never touched again.
type FounderSetup struct {
	Name      string
	Bio       string
	RoleIndex int
}

func defaultFounders() []FounderSetup {
	return []FounderSetup{
		{Name: "You", Bio: "Five years of hard-fought industry scars."},
		{Name: "Peter", Bio: "Fresh CS graduate. Perfectionist, slow but clean."},
		{Name: "Luis", Bio: ".NET refugee. Fast with data, prone to over-engineering."},
		{Name: "Asrino", Bio: "Angular survivor. Extremely fast, cuts corners."},
	}
}

// buildWorkersFromFounders turns the setup choices into real
// worker.Worker instances, overriding the randomized starting Happiness
// with the story-accurate values above.
func buildWorkersFromFounders(founders []FounderSetup) ([]*worker.Worker, error) {
	workers := make([]*worker.Worker, 0, len(founders))

	for _, f := range founders {
		role := availableRoles[f.RoleIndex]

		w, err := worker.NewWorker(f.Name, role, founderSalary)
		if err != nil {
			return nil, err
		}

		if happiness, ok := founderHappiness[f.Name]; ok {
			w.Happiness = happiness
		}

		workers = append(workers, w)
	}

	return workers, nil
}

func (m Model) updatePositions(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.PositionCursor > 0 {
			m.PositionCursor--
		}
	case "down", "j":
		if m.PositionCursor < len(m.Founders)-1 {
			m.PositionCursor++
		}
	case "left", "h":
		founder := &m.Founders[m.PositionCursor]
		founder.RoleIndex--
		if founder.RoleIndex < 0 {
			founder.RoleIndex = len(availableRoles) - 1
		}
	case "right", "l":
		founder := &m.Founders[m.PositionCursor]
		founder.RoleIndex++
		if founder.RoleIndex >= len(availableRoles) {
			founder.RoleIndex = 0
		}
	case "enter":
		workers, err := buildWorkersFromFounders(m.Founders)
		if err != nil {
			m.PositionsError = err.Error()
			return m, nil
		}

		co, err := company.NewCompany(m.CompanyName, m.GameConfig.StartingCash, company.OfficeGarage, workers)
		if err != nil {
			m.PositionsError = err.Error()
			return m, nil
		}

		sim, err := simulation.NewSimulation(co)
		if err != nil {
			m.PositionsError = err.Error()
			return m, nil
		}

		m.Company = co
		m.Sim = sim
		m.PositionsError = ""
		m.CurrentScreen = ScreenTutorial1
	case "esc":
		m.CurrentScreen = ScreenCompanyName
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewPositions() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render(fmt.Sprintf("👥 SET POSITIONS — %s", m.CompanyName)))
	b.WriteString("\n\n")

	for i, founder := range m.Founders {
		cursor := "  "
		nameStyle := MutedStyle
		if i == m.PositionCursor {
			cursor = "> "
			nameStyle = SelectedStyle
		}

		role := availableRoles[founder.RoleIndex]
		b.WriteString(fmt.Sprintf(
			"%s%-8s [%s]\n    %s\n\n",
			cursor,
			nameStyle.Render(founder.Name),
			role,
			MutedStyle.Render(founder.Bio),
		))
	}

	if m.PositionsError != "" {
		b.WriteString(MutedStyle.Render("Error: "+m.PositionsError) + "\n\n")
	}

	b.WriteString(HelpStyle.Render("↑/↓ select member • ←/→ change role • enter: confirm team • esc: back"))

	return BoxStyle.Render(b.String())
}
