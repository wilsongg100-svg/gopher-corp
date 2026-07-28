package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
)

// tutorial2Pages: the company's own website. Teaches internal projects
// (time spent, no immediate revenue) and is the gate that unlocks the
// real contract board afterwards.
var tutorial2Pages = []string{
	"After delivering João's website, the team realizes something:\n\n" +
		"\"How are clients supposed to find us?\"",

	"The company decides to build its own website.\n\n" +
		"Goal: \"Artisanal Software Development.\n" +
		"No AI-generated code.\n" +
		"Built by humans, one bug at a time.\"",

	"This is an internal project — no client, no budget.\n" +
		"Just time, and the hope it pays off later.",

	"Features: Company Homepage, Team Page, Services,\n" +
		"Contact Form, Portfolio (João's BBQ).",

	"✅ REWARDS\n\n" +
		"Unlock Client Leads\n" +
		"Unlock Reputation Growth\n" +
		"Unlock New Contracts\n\n" +
		"Reputation +2",
}

func (m Model) updateTutorial2(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "enter", " ":
		if m.Tutorial2PageIndex < len(tutorial2Pages)-1 {
			m.Tutorial2PageIndex++
		} else {
			if m.Company != nil {
				m.Company.Reputation[contract.CategoryStartup] += 2
			}
			m.ContractBoardUnlocked = true
			m.CurrentScreen = ScreenDashboard
		}
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewTutorial2() string {
	page := tutorial2Pages[m.Tutorial2PageIndex]

	content := TitleStyle.Render("🌐 TUTORIAL CONTRACT #2 — Company Website") + "\n\n"
	content += page
	content += "\n\n" + MutedStyle.Render(fmt.Sprintf("Page %d/%d", m.Tutorial2PageIndex+1, len(tutorial2Pages)))
	content += HelpStyle.Render("\n\nenter/space: continue")

	return BoxStyle.Render(content)
}
