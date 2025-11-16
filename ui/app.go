package ui

import tea "github.com/charmbracelet/bubbletea"

type app struct {
	// Define fields here
}

func NewApp() app {

}

func (a app) Init() tea.Cmd { return nil }

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return a, nil
}
