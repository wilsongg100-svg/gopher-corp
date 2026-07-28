package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/contract"
)

// tutorial1Pages: João's BBQ — the first, unlosable contract. Teaches
// worker assignment, happiness, XP gain and project delivery by just
// showing it happen, with no real player decision involved.
var tutorial1Pages = []string{
	"A few days after founding Gopher Consultants Corp., the team is\n" +
		"still waiting for their first real client.\n\n" +
		"Then your friend João calls.",

	"\"I heard you started a software company.\n" +
		"I can't really afford to pay you...\n\n" +
		"But I own a small BBQ restaurant and I need a simple website.\n" +
		"I can pay in food and beer.\"",

	"The team looks at the bank account: €37.42\n\n" +
		"Luis immediately accepts.\n\n" +
		"\"We're doing it.\"",

	"Client: João's BBQ\n" +
		"Budget: BBQ + Coral Beer\n" +
		"Difficulty: ★☆☆☆☆\n" +
		"Stack: Go + React",

	"You assign Peter, Luis and Asrino to their first real tasks.\n" +
		"Goroutines spin up. Tasks move through the pipeline.\n" +
		"Happiness dips slightly, then the project completes.",

	"✅ REWARDS\n\n" +
		"+ Team Happiness\n" +
		"+ Small Experience Gain\n" +
		"+ First Completed Project\n" +
		"+ Portfolio Piece\n\n" +
		"Reputation +1",
}

func (m Model) updateTutorial1(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "enter", " ":
		if m.Tutorial1PageIndex < len(tutorial1Pages)-1 {
			m.Tutorial1PageIndex++
		} else {
			if m.Company != nil {
				m.Company.Reputation[contract.CategoryStartup] += 1
			}
			m.CurrentScreen = ScreenTutorial2
		}
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewTutorial1() string {
	page := tutorial1Pages[m.Tutorial1PageIndex]

	content := TitleStyle.Render("📞 TUTORIAL CONTRACT #1 — João's BBQ") + "\n\n"
	content += page
	content += "\n\n" + MutedStyle.Render(fmt.Sprintf("Page %d/%d", m.Tutorial1PageIndex+1, len(tutorial1Pages)))
	content += HelpStyle.Render("\n\nenter/space: continue")

	return BoxStyle.Render(content)
}
