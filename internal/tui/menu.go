package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.MenuCursor > 0 {
			m.MenuCursor--
		}
		m.MenuMessage = ""
	case "down", "j":
		if m.MenuCursor < len(m.MenuOptions)-1 {
			m.MenuCursor++
		}
		m.MenuMessage = ""
	case "enter":
		switch m.MenuOptions[m.MenuCursor] {
		case "New Game":
			m.CurrentScreen = ScreenStory
			m.StoryPageIndex = 0
		case "Continue":
			// No save/load system yet — this is where persistence.Load()
			// will plug in later.
			m.MenuMessage = "No saved game found yet."
		case "Quit":
			m.Quitting = true
			return m, tea.Quit
		}
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewMenu() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("🐹 GOPHER CONSULTANTS CORP."))
	b.WriteString("\n\n")

	for i, option := range m.MenuOptions {
		cursor := "  "
		style := MutedStyle
		if i == m.MenuCursor {
			cursor = "> "
			style = SelectedStyle
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(option)))
	}

	if m.MenuMessage != "" {
		b.WriteString("\n" + MutedStyle.Render(m.MenuMessage) + "\n")
	}

	b.WriteString(HelpStyle.Render("\n↑/↓ to navigate • enter to select • q to quit"))

	return BoxStyle.Render(b.String())
}
