package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const activityVisibleRows = 8

func (m Model) updateActivity(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.ActivityScroll > 0 {
			m.ActivityScroll--
		}
	case "down", "j":
		maxScroll := len(m.Events) - activityVisibleRows
		if maxScroll < 0 {
			maxScroll = 0
		}
		if m.ActivityScroll < maxScroll {
			m.ActivityScroll++
		}
	case "esc":
		m.CurrentScreen = ScreenDashboard
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewActivity() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("📰 ACTIVITY FEED"))
	b.WriteString("\n\n")

	if len(m.Events) == 0 {
		b.WriteString(MutedStyle.Render("Nothing has happened yet."))
	}

	start := m.ActivityScroll
	end := start + activityVisibleRows
	if end > len(m.Events) {
		end = len(m.Events)
	}

	for i := start; i < end; i++ {
		b.WriteString(fmt.Sprintf("• %s\n", m.Events[i].Message))
	}

	b.WriteString(HelpStyle.Render("\n↑/↓ scroll • esc: back to Dashboard"))

	return BoxStyle.Render(b.String())
}
