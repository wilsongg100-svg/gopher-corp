package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// contractStub is a placeholder until the real contract domain package
// exists. Once internal/contract is built, this screen should read from
// the engine instead of this hardcoded slice.
type contractStub struct {
	Client   string
	Budget   int
	Duration int
}

var placeholderContracts = []contractStub{
	{Client: "PixelStart Inc.", Budget: 1500, Duration: 45},
	{Client: "BigCorp Legacy Systems", Budget: 4000, Duration: 90},
	{Client: "OpenSource Foundation", Budget: 200, Duration: 30},
}

func (m Model) updateContracts(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m Model) viewContracts() string {
	content := TitleStyle.Render("📋 CONTRACT BOARD") + "\n\n"

	for i, c := range placeholderContracts {
		content += fmt.Sprintf(
			"%d. %s — Budget: $%d — Duration: %ds\n",
			i+1, c.Client, c.Budget, c.Duration,
		)
	}

	content += HelpStyle.Render("\n[esc] Back to Dashboard   [q] Quit")

	return BoxStyle.Render(content)
}
