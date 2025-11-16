package log

import tea "github.com/charmbracelet/bubbletea"

type logs struct {
	height    int
	width     int
	selected  int
	logList   []string
	activeLog string
}

func (l logs) New() logs {
	return logs{
		selected:  0,
		logList:   []string{},
		activeLog: "",
	}
}

func (l logs) Init() {
	// Initialize the log model
}

func (l logs) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return l, tea.Quit
		case "up":
			l.selected = tea.Max(0, l.selected-1)
		case "down":
			l.selected = tea.Min(len(l.logList)-1, l.selected+1)
		}
	}

	return l, nil
}
