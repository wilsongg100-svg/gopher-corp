package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/wilsongg100-svg/gopher-corp/internal/worker"
)

// moodFace returns a simple emoji face reflecting a happiness score (0-100).
func moodFace(happiness int) string {
	switch {
	case happiness >= 70:
		return "🙂"
	case happiness >= 40:
		return "😐"
	default:
		return "😞"
	}
}

// barColor picks a color for a 0-100 bar (happiness, progress, etc).
func barColor(value int) lipgloss.Color {
	switch {
	case value >= 70:
		return lipgloss.Color("42") // green
	case value >= 40:
		return lipgloss.Color("220") // yellow
	default:
		return lipgloss.Color("196") // red
	}
}

// percentBar renders a small block-based progress bar for a 0-100 value.
// Reused for happiness, project progress, or anything else 0-100.
func percentBar(value int, width int) string {
	filled := (value * width) / 100
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)

	return lipgloss.NewStyle().
		Foreground(barColor(value)).
		Render(bar)
}

// deskStyle is the "desk" box each worker is rendered inside of.
var deskStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240")).
	Padding(0, 1).
	Width(14).
	Align(lipgloss.Center)

// renderDesk renders one worker as a small desk box: name + mood face,
// role, and a happiness bar underneath.
func renderDesk(member *worker.Worker) string {
	// Use effective happiness so trait modifiers (e.g. Perfectionist, Burnout) are visually reflected
	effectiveHappiness := member.GetEffectiveStat(worker.StatHappiness)

	content := fmt.Sprintf(
		"%s %s\n%s\n%s",
		member.Name,
		moodFace(effectiveHappiness),
		MutedStyle.Render(string(member.Role)),
		percentBar(effectiveHappiness, 10),
	)
	return deskStyle.Render(content)
}

// renderOffice lays out every team member's desk side by side, like a
// tiny top-down view of the office floor.
func renderOffice(members []*worker.Worker) string {
	desks := make([]string, 0, len(members))
	for _, member := range members {
		if member == nil {
			continue
		}
		desks = append(desks, renderDesk(member))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, desks...)
}

// --- Office screen (dedicated full-screen view, reached from the Dashboard) ---

func (m Model) updateOffice(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m Model) viewOffice() string {
	content := TitleStyle.Render("🏢 OFFICE") + "\n\n"
	content += renderOffice(m.TeamMembers)
	content += HelpStyle.Render("\n\n[esc] Back to Dashboard")

	return BoxStyle.Render(content)
}
