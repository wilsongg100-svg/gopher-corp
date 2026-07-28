package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// totalReputation sums reputation across every client category into one
// number for the dashboard summary. A per-category breakdown screen is
// a reasonable next step once that distinction actually matters to
// gameplay decisions.
func (m Model) totalReputation() int {
	if m.Company == nil {
		return 0
	}
	total := 0
	for _, v := range m.Company.Reputation {
		total += v
	}
	return total
}

func (m Model) updateDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.DashboardCursor > 0 {
			m.DashboardCursor--
		}
	case "down", "j":
		if m.DashboardCursor < len(m.DashboardOptions)-1 {
			m.DashboardCursor++
		}
	case "enter":
		switch m.DashboardOptions[m.DashboardCursor] {
		case "Office":
			m.CurrentScreen = ScreenOffice
		case "Activity Feed":
			m.CurrentScreen = ScreenActivity
		case "Projects":
			m.CurrentScreen = ScreenProjects
		case "Maintenance":
			m.CurrentScreen = ScreenMaintenance
		case "Contracts":
			if m.ContractBoardUnlocked {
				m.CurrentScreen = ScreenContracts
			}
		case "Back to Menu":
			m.CurrentScreen = ScreenMenu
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
	var b strings.Builder

	b.WriteString(TitleStyle.Render(fmt.Sprintf("📊 DASHBOARD — %s", m.CompanyName)))
	b.WriteString("\n\n")

	cash := 0
	if m.Company != nil {
		cash = m.Company.Cash
	}
	b.WriteString(fmt.Sprintf("Cash: €%d    Reputation: %d\n\n", cash, m.totalReputation()))

	for i, option := range m.DashboardOptions {
		cursor := "  "
		style := MutedStyle
		label := option
		if option == "Contracts" && !m.ContractBoardUnlocked {
			label += " (locked)"
		}
		if i == m.DashboardCursor {
			cursor = "> "
			style = SelectedStyle
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(label)))
	}

	b.WriteString(HelpStyle.Render("\n↑/↓ navigate • enter: select • esc: back to Menu • q: quit"))

	return BoxStyle.Render(b.String())
}
