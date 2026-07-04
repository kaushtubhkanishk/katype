package model

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	currPosition int
	words        string
	colorConfig  []int
}

func (m model) View() tea.View {
}

func InitialModel() model {
	return model{
		words:        "This is a typing test",
		currPosition: 0,
		colorConfig:  []int{},
	}
}

func (m model) Init() tea.Cmd {
	m.colorConfig = make([]int, len(m.words))
	for _, color := range m.colorConfig {

	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:
		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c", "q":
			return m, tea.Quit
		case "space":
			m.userInput = " "
		default:
			m.userInput += msg.String()
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}
