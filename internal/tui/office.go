package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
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

// happinessBarColor picks a color for the happiness bar based on the score.
func happinessBarColor(happiness int) lipgloss.Color {
	switch {
	case happiness >= 70:
		return lipgloss.Color("42") // green
	case happiness >= 40:
		return lipgloss.Color("220") // yellow
	default:
		return lipgloss.Color("196") // red
	}
}

// happinessBar renders a small block-based progress bar for a 0-100 value.
func happinessBar(happiness int, width int) string {
	filled := (happiness * width) / 100
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)

	return lipgloss.NewStyle().
		Foreground(happinessBarColor(happiness)).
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
func renderDesk(member TeamMember, role Role) string {
	content := fmt.Sprintf(
		"%s %s\n%s\n%s",
		member.Name,
		moodFace(member.Happiness),
		MutedStyle.Render(string(role)),
		happinessBar(member.Happiness, 10),
	)
	return deskStyle.Render(content)
}

// renderOffice lays out every team member's desk side by side, like a
// tiny top-down view of the office floor.
func renderOffice(members []TeamMember) string {
	desks := make([]string, 0, len(members))
	for _, member := range members {
		role := availableRoles[member.RoleIndex]
		desks = append(desks, renderDesk(member, role))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, desks...)
}
