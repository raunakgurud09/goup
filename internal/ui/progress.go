package ui

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
)

var SpinnerStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#7D56F4"))

func NewInlineSpinner() spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = SpinnerStyle
	return s
}
