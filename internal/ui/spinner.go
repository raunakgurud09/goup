package ui

import (
	"fmt"
	"time"

	spinner "github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SpinnerModel struct {
	spinner spinner.Model
	done    bool
}

func NewSpinner() SpinnerModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4"))

	return SpinnerModel{
		spinner: s,
	}
}

func (m SpinnerModel) Init() tea.Cmd {
	// Stop spinner after 1.5 seconds (fake work)
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			time.Sleep(1500 * time.Millisecond)
			return doneMsg{}
		},
	)
}

type doneMsg struct{}

func (m SpinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case doneMsg:
		m.done = true
		return m, tea.Quit
	}

	return m, nil
}

func (m SpinnerModel) View() string {
	if m.done {
		return SuccessStyle.Render("✓ Done!\n")
	}

	return fmt.Sprintf(
		"%s Generating email permutations...\n",
		m.spinner.View(),
	)
}
