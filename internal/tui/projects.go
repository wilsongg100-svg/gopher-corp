package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// activeProjectStub is placeholder data for a contract that's already
// been accepted and is currently being worked on.
type activeProjectStub struct {
	Client   string
	Progress int // 0-100
	DueDays  int
}

var placeholderActiveProjects = []activeProjectStub{
	{Client: "PixelStart Inc.", Progress: 65, DueDays: 4},
	{Client: "Madeira Property Solutions", Progress: 100, DueDays: 0},
}

func (m Model) updateProjects(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "esc":
		m.CurrentScreen = ScreenDashboard
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewProjects() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("📈 ACTIVE PROJECTS"))
	b.WriteString("\n\n")

	if len(placeholderActiveProjects) == 0 {
		b.WriteString(MutedStyle.Render("No active projects right now."))
	}

	for _, p := range placeholderActiveProjects {
		bar := percentBar(p.Progress, 20)
		status := fmt.Sprintf("%3d%% done", p.Progress)
		if p.DueDays > 0 {
			status += fmt.Sprintf(", %dd left", p.DueDays)
		}
		b.WriteString(fmt.Sprintf("%-28s [%s] %s\n", p.Client, bar, status))
	}

	b.WriteString(HelpStyle.Render("\nesc: back to Dashboard"))

	return BoxStyle.Render(b.String())
}
