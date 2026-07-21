package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// storyPages holds the opening prologue, condensed into short beats that
// fit comfortably in a terminal box. One page is shown at a time.
var storyPages = []string{
	"Funchal, Madeira Island.\n\n" +
		"Five years as your company's backend backbone — legacy databases,\n" +
		"midnight crashes, elegant code.\n\n" +
		"Then came the meeting. A cold corporate smile, talk of\n" +
		"\"operational efficiency,\" and the truth: you were replaced\n" +
		"by an AI model.",

	"Days blur into novelas and empty Coral beer bottles.\n\n" +
		"BZZZ. Your phone buzzes. It's your cousin Peter:\n\n" +
		"\"I just finished my Master's at the University of Madeira.\n" +
		"Could you get me a referral?\"",

	"You can't tell him you were replaced by a prompt.\n\n" +
		"But looking at the bottle in your hand, an idea sparks.\n\n" +
		"\"Forget the referral. How would you like to be Employee #1?\"",

	"You call Luis, drowning in a legacy .NET WebForms monolith.\n\n" +
		"\"I quit. I'm in.\"",

	"You call Asrino, cursed by nested Angular RxJS observables.\n\n" +
		"\"Say less. See you in ten minutes.\"",

	"The garage is empty. The bank account is dangerously low.\n\n" +
		"But you have a fresh graduate, two traumatized enterprise\n" +
		"survivors, and a dream.\n\n" +
		"It's time to spin up your first goroutines.",
}

func (m Model) updateStory(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "enter", " ":
		if m.StoryPageIndex < len(storyPages)-1 {
			m.StoryPageIndex++
		} else {
			m.CurrentScreen = ScreenCompanyName
		}
	case "esc":
		// Skip the rest of the story straight to setup.
		m.CurrentScreen = ScreenCompanyName
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) viewStory() string {
	page := storyPages[m.StoryPageIndex]

	content := TitleStyle.Render("📖 GOROUTINE SPAWNED") + "\n\n"
	content += page
	content += "\n\n" + MutedStyle.Render(fmt.Sprintf("Page %d/%d", m.StoryPageIndex+1, len(storyPages)))
	content += HelpStyle.Render("\n\nenter/space: continue • esc: skip story")

	return BoxStyle.Render(content)
}
