package tui

import "strings"

func (m Model) View() string {
	var b strings.Builder
	b.WriteString("DeskForge\n\n")
	if m.selected > 0 {
		b.WriteString(m.choices[m.selected-1])
		b.WriteString("\n\nV0.1 TUI placeholder. Use the CLI commands for detailed output.\n\n")
		b.WriteString("esc: back  q: quit\n")
		return b.String()
	}
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		b.WriteString(cursor)
		b.WriteString(" ")
		b.WriteString(choice)
		b.WriteString("\n")
	}
	b.WriteString("\nup/down: navigate  enter: select  q: quit\n")
	return b.String()
}
