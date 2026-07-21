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
		if m.ContractBoardUnlocked {
			m.CurrentScreen = ScreenContracts
		}
	case "esc":
		m.CurrentScreen = ScreenMenu
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewDashboard() string {
	content := TitleStyle.Render(fmt.Sprintf("📊 DASHBOARD — %s", m.CompanyName)) + "\n\n"
	content += fmt.Sprintf(
		"Cash: €%d\nReputation: %d\nDifficulty: %s\n\n",
		m.Cash,
		m.Reputation,
		m.GameConfig.Difficulty,
	)

	content += MutedStyle.Render("Office:") + "\n"
	content += renderOffice(m.TeamMembers)
	content += "\n"

	if m.ContractBoardUnlocked {
		content += HelpStyle.Render("\n[c] View Contracts   [esc] Back to Menu   [q] Quit")
	} else {
		content += HelpStyle.Render("\nContract board locked — complete the tutorial first.\n[esc] Back to Menu   [q] Quit")
	}

	return BoxStyle.Render(content)
}
