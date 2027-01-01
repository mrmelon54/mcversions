package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"os"
)

func Launch() {
	bg := NewBackground()
	m := InitialModel(bg)
	p := tea.NewProgram(m)
	bg.program = p
	if _, err := p.Run(); err != nil {
		fmt.Printf("Oh no the program crashed!\n\n")
		fmt.Println(err)
		os.Exit(1)
	}
}
