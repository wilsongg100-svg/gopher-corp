package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Role is a placeholder until the real worker domain package exists.
type Role string

const (
	RoleProgrammer Role = "Programmer"
	RoleDesigner   Role = "Designer"
	RoleDevOps     Role = "DevOps"
	RoleQA         Role = "QA"
	RoleTechLead   Role = "Tech Lead"
)

var availableRoles = []Role{
	RoleProgrammer,
	RoleDesigner,
	RoleDevOps,
	RoleQA,
	RoleTechLead,
}

// TeamMember is a lightweight TUI-only stub representing a founding
// team member. Once internal/worker exists, this should be replaced
// by real worker.Worker instances built from the choices made here.
type TeamMember struct {
	Name      string
	Bio       string
	RoleIndex int

	// Visual/status state for the dashboard office view.
	// TODO: replace this whole struct with worker.Worker once the
	// engine wires TeamMembers into the real domain package.
	Happiness int    // 0-100
	Status    string // "Working", "Idle", "BurnedOut", etc.
}

func defaultTeamMembers() []TeamMember {
	return []TeamMember{
		{Name: "You", Bio: "Five years of hard-fought industry scars.", Happiness: 70, Status: "Working"},
		{Name: "Peter", Bio: "Fresh CS graduate. Perfectionist, slow but clean.", Happiness: 100, Status: "Working"},
		{Name: "Luis", Bio: ".NET refugee. Fast with data, prone to over-engineering.", Happiness: 35, Status: "Working"},
		{Name: "Asrino", Bio: "Angular survivor. Extremely fast, cuts corners.", Happiness: 45, Status: "Working"},
	}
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
		if m.PositionCursor < len(m.TeamMembers)-1 {
			m.PositionCursor++
		}
	case "left", "h":
		member := &m.TeamMembers[m.PositionCursor]
		member.RoleIndex--
		if member.RoleIndex < 0 {
			member.RoleIndex = len(availableRoles) - 1
		}
	case "right", "l":
		member := &m.TeamMembers[m.PositionCursor]
		member.RoleIndex++
		if member.RoleIndex >= len(availableRoles) {
			member.RoleIndex = 0
		}
	case "enter":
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

	for i, member := range m.TeamMembers {
		cursor := "  "
		nameStyle := MutedStyle
		if i == m.PositionCursor {
			cursor = "> "
			nameStyle = SelectedStyle
		}

		role := availableRoles[member.RoleIndex]
		b.WriteString(fmt.Sprintf(
			"%s%-8s [%s]\n    %s\n\n",
			cursor,
			nameStyle.Render(member.Name),
			role,
			MutedStyle.Render(member.Bio),
		))
	}

	b.WriteString(HelpStyle.Render("↑/↓ select member • ←/→ change role • enter: confirm team • esc: back"))

	return BoxStyle.Render(b.String())
}
