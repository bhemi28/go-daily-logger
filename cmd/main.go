package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Your code here

	// TODO: Add a store

	if err := tea.NewProgram().Run(); err != nil {
		panic(err)
	}
}
