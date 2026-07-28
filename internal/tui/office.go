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
// role, a happiness bar, and their current status.
func renderDesk(w *worker.Worker) string {
	content := fmt.Sprintf(
		"%s %s\n%s\n%s\n%s",
		w.Name,
		moodFace(w.Happiness),
		MutedStyle.Render(string(w.Role)),
		percentBar(w.Happiness, 10),
		MutedStyle.Render(string(w.Status)),
	)
	return deskStyle.Render(content)
}

// renderOffice lays out every worker's desk side by side, like a tiny
// top-down view of the office floor.
func renderOffice(workers []*worker.Worker) string {
	if len(workers) == 0 {
		return MutedStyle.Render("No one's here yet.")
	}

	desks := make([]string, 0, len(workers))
	for _, w := range workers {
		if w == nil {
			continue
		}
		desks = append(desks, renderDesk(w))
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

	if m.Company == nil {
		content += MutedStyle.Render("No company yet.")
	} else {
		content += renderOffice(m.Company.Workers)
	}

	content += HelpStyle.Render("\n\n[esc] Back to Dashboard")

	return BoxStyle.Render(content)
}
