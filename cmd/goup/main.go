package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"goup/internal/app"
	"goup/internal/ui"
)

func main() {
	// Header
	fmt.Println(ui.HeaderStyle.Render("✉️  EMAILGEN"))
	fmt.Println(ui.SubtitleStyle.Render("Generate professional email permutations"))

	// Mode selector
	modeProgram := tea.NewProgram(ui.NewModeSelector())
	m, _ := modeProgram.Run()
	mode := m.(ui.ModeSelectorModel).Choice()

	fmt.Println()

	switch mode {
	case ui.BasicMode:
		app.RunBasicMode()
	default:
		fmt.Println(ui.MutedStyle.Render("Advanced mode coming soon."))
	}
}
