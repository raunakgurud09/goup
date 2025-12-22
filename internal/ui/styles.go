package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Main header container
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#EDEDED")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 4).
			Align(lipgloss.Center)

	// Subtitle under header
	SubtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9CA3AF")).
			Italic(true)

	// Success output (emails, results)
	SuccessStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#22C55E"))

	// Muted info text
	MutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280"))

	// Error messages
	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")).
			Bold(true)
)
