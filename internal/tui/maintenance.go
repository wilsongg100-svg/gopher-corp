package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilsongg100-svg/gopher-corp/internal/ticket"
)

// oldProjectStub is placeholder data for a delivered project that now
// needs ongoing maintenance.
type oldProjectStub struct {
	Client           string
	MaintenanceHours int
	NeedsAttention   bool
}

func defaultOldProjects() []oldProjectStub {
	return []oldProjectStub{
		{Client: "João's BBQ", MaintenanceHours: 2, NeedsAttention: false},
		{Client: "Madeira Property Solutions", MaintenanceHours: 4, NeedsAttention: true},
	}
}

func (m Model) updateMaintenance(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if m.InTicketCreation {
		return m.updateTicketCreation(keyMsg)
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.MaintenanceCursor > 0 {
			m.MaintenanceCursor--
		}
		m.TicketMessage = ""
	case "down", "j":
		if m.MaintenanceCursor < len(m.OldProjects)-1 {
			m.MaintenanceCursor++
		}
		m.TicketMessage = ""
	case "t":
		if len(m.OldProjects) > 0 && m.Company != nil && len(m.Company.Workers) > 0 {
			m.InTicketCreation = true
			m.TicketWorkerCursor = 0
		}
	case "esc":
		m.CurrentScreen = ScreenDashboard
	case "q":
		m.Quitting = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) updateTicketCreation(keyMsg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch keyMsg.String() {
	case "up", "k":
		if m.TicketWorkerCursor > 0 {
			m.TicketWorkerCursor--
		}
	case "down", "j":
		if m.Company != nil && m.TicketWorkerCursor < len(m.Company.Workers)-1 {
			m.TicketWorkerCursor++
		}
	case "enter":
		if m.Company == nil || m.TicketWorkerCursor >= len(m.Company.Workers) {
			m.InTicketCreation = false
			return m, nil
		}

		project := m.OldProjects[m.MaintenanceCursor]
		assignee := m.Company.Workers[m.TicketWorkerCursor]

		t, err := ticket.NewTicket(project.Client, "Maintenance request", ticket.PriorityMedium, 4)
		if err == nil {
			t.Assign(assignee.ID)
			m.Company.OpenTickets = append(m.Company.OpenTickets, t)
			m.TicketMessage = fmt.Sprintf("Ticket created for %s, assigned to %s.", project.Client, assignee.Name)
		}

		m.InTicketCreation = false
	case "esc":
		m.InTicketCreation = false
	}

	return m, nil
}

func (m Model) viewMaintenance() string {
	if m.InTicketCreation {
		return m.viewTicketCreation()
	}

	var b strings.Builder
	b.WriteString(TitleStyle.Render("🔧 MAINTENANCE"))
	b.WriteString("\n\n")

	for i, p := range m.OldProjects {
		cursor := "  "
		style := MutedStyle
		if i == m.MaintenanceCursor {
			cursor = "> "
			style = SelectedStyle
		}

		flag := ""
		if p.NeedsAttention {
			flag = "  ⚠️ needs attention"
		}

		b.WriteString(fmt.Sprintf(
			"%s%s — %dh/month%s\n",
			cursor, style.Render(p.Client), p.MaintenanceHours, flag,
		))
	}

	if m.TicketMessage != "" {
		b.WriteString("\n" + MutedStyle.Render(m.TicketMessage) + "\n")
	}

	b.WriteString(HelpStyle.Render("\n↑/↓ select project • t: create ticket • esc: back to Dashboard"))

	return BoxStyle.Render(b.String())
}

func (m Model) viewTicketCreation() string {
	project := m.OldProjects[m.MaintenanceCursor]

	var b strings.Builder
	b.WriteString(TitleStyle.Render(fmt.Sprintf("🎫 NEW TICKET — %s", project.Client)))
	b.WriteString("\n\nAssign to:\n\n")

	if m.Company != nil {
		for i, w := range m.Company.Workers {
			cursor := "  "
			style := MutedStyle
			if i == m.TicketWorkerCursor {
				cursor = "> "
				style = SelectedStyle
			}
			b.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(w.Name)))
		}
	}

	b.WriteString(HelpStyle.Render("\n↑/↓ select worker • enter: assign ticket • esc: cancel"))

	return BoxStyle.Render(b.String())
}
