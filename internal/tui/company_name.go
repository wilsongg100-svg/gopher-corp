package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateCompanyName(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "enter":
			name := m.CompanyNameInput.Value()
			if name == "" {
				name = m.CompanyNameInput.Placeholder
			}
			m.CompanyName = name
			m.CurrentScreen = ScreenPositions
			return m, nil
		case "esc":
			m.CurrentScreen = ScreenStory
			return m, nil
		}
	}

	// Any other key (letters, backspace, etc.) is regular typing —
	// hand it to the text input widget itself.
	var cmd tea.Cmd
	m.CompanyNameInput, cmd = m.CompanyNameInput.Update(msg)
	return m, cmd
}

func (m Model) viewCompanyName() string {
	content := TitleStyle.Render("🏢 NAME YOUR COMPANY") + "\n\n"
	content += "Four developers. One empty garage. What do you call yourselves?\n\n"
	content += m.CompanyNameInput.View()
	content += HelpStyle.Render("\n\nenter: confirm • esc: back to story")

	return BoxStyle.Render(content)
}
