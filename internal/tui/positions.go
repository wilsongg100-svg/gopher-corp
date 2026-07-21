package tui

import (
	"fmt"
	"log"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// List of available roles matching worker.Role
var availableRoles = []worker.Role{
	worker.RoleBackend,
	worker.RoleFrontend,
	worker.RoleDevOps,
	worker.RoleQA,
	worker.RoleLead,
}

func DefaultTeamMembers() []*worker.Worker {
	names := []string{"Player", "Peter", "Luis", "Asrino"}
	team := make([]*worker.Worker, 0, len(names))

	for _, name := range names {
		w, err := worker.NewNpc(name)
		if err != nil {
			log.Printf("Error creating founding worker %s: %v", name, err)
			continue
		}
		team = append(team, w)
	}

	return team
}

// helper to find where a worker's role currently sits in availableRoles
func getRoleIndex(currentRole worker.Role) int {
	for i, r := range availableRoles {
		if r == currentRole {
			return i
		}
	}
	return 0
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
		member := m.TeamMembers[m.PositionCursor]
		currentIndex := getRoleIndex(member.Role)

		nextIndex := currentIndex - 1
		if nextIndex < 0 {
			nextIndex = len(availableRoles) - 1
		}
		member.Role = availableRoles[nextIndex]

	case "right", "l":
		member := m.TeamMembers[m.PositionCursor]
		currentIndex := getRoleIndex(member.Role)

		nextIndex := (currentIndex + 1) % len(availableRoles)
		member.Role = availableRoles[nextIndex]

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

		// Pull biography details from worker traits or show role/level stats
		bio := formatWorkerBio(member)

		b.WriteString(fmt.Sprintf(
			"%s%-8s [%s]\n    %s\n\n",
			cursor,
			nameStyle.Render(member.Name),
			member.Role,
			MutedStyle.Render(bio),
		))
	}

	b.WriteString(HelpStyle.Render("↑/↓ select member • ←/→ change role • enter: confirm team • esc: back"))

	return BoxStyle.Render(b.String())
}

// Helper to format worker traits or background for the TUI subtext
func formatWorkerBio(w *worker.Worker) string {
	if len(w.Traits) > 0 {
		return fmt.Sprintf("%s — %s", w.Traits[0].Name, w.Traits[0].Description)
	}
	return fmt.Sprintf("Level: %s | XP: %d | Salary: $%d", w.Level, w.XP, w.Salary)
}
