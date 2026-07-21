package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/event"
)

const activityVisibleRows = 8

// mockEvents is hardcoded placeholder data until the engine actually
// appends real events as things happen during gameplay.
func mockEvents() []event.Event {
	return []event.Event{
		event.New(event.TypePRSubmitted, "Peter opened a PR: \"Refactor property listing UI\""),
		event.New(event.TypePRReviewed, "Luis reviewed Peter's PR"),
		event.New(event.TypeDeployment, "Asrino deployed the latest changes to production"),
		event.New(event.TypePromotion, "The new intern got promoted to Junior"),
		event.New(event.TypeBugFound, "QA found a bug in the contact form"),
		event.New(event.TypeContractWon, "Signed a new contract with PixelStart Inc."),
	}
}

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
