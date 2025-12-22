package main

import (
	"flag"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"goup/internal/app"
	"goup/internal/ui"
)

func main() {
	exportPath := flag.String(
		"export",
		"",
		"Optional path to auto-export results (csv or json). Falls back to GOUP_EXPORT_PATH env.",
	)
	exportOnlyVerified := flag.Bool(
		"export-only-verified",
		false,
		"Export only rows that were verified (not unknown).",
	)
	workers := flag.Int(
		"workers",
		5,
		"Number of concurrent validators (can also set GOUP_WORKERS).",
	)

	flag.Parse()

	// Header
	fmt.Println(ui.HeaderStyle.Render("✉️  GOUP"))
	fmt.Println(ui.SubtitleStyle.Render("Generate and validate professional email permutations"))

	// Mode selector
	modeProgram := tea.NewProgram(ui.NewModeSelector())
	m, _ := modeProgram.Run()
	mode := m.(ui.ModeSelectorModel).Choice()

	fmt.Println()

	switch mode {
	case ui.BasicMode:
		app.RunBasicMode(app.BasicOptions{
			Workers:            *workers,
			ExportPath:         *exportPath,
			ExportOnlyVerified: *exportOnlyVerified,
		})
	case ui.AdvancedMode:
		app.RunAdvancedMode(app.BasicOptions{
			Workers:            *workers,
			ExportPath:         *exportPath,
			ExportOnlyVerified: *exportOnlyVerified,
		})
	default:
		fmt.Println(ui.MutedStyle.Render("Unknown mode."))
	}
}
