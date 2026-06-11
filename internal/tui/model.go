package tui

import (
	"io"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	choices  []string
	cursor   int
	selected int
}

func NewModel() Model {
	return Model{
		choices: []string{"Audio", "Doctor", "Display", "Quit"},
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func Run(out io.Writer) error {
	program := tea.NewProgram(NewModel(), tea.WithOutput(out))
	_, err := program.Run()
	return err
}
