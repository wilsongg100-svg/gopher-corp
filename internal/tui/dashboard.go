package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "c":
		m.CurrentScreen = ScreenContracts
	case "esc":
		m.CurrentScreen = ScreenMenu
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewDashboard() string {
	content := TitleStyle.Render("📊 DASHBOARD") + "\n\n"
	content += fmt.Sprintf(
		"Difficulty: %s\nCash: $%d\nTick Rate: %ds\n",
		m.GameConfig.Difficulty,
		m.GameConfig.StartingCash,
		m.GameConfig.TickIntervalSeconds,
	)
	content += HelpStyle.Render("\n[c] View Contracts   [esc] Back to Menu   [q] Quit")

	return BoxStyle.Render(content)
}
