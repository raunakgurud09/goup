package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Mode int

const (
	BasicMode Mode = iota
	AdvancedMode
)

type modeItem struct {
	title string
	desc  string
	mode  Mode
}

func (i modeItem) Title() string       { return i.title }
func (i modeItem) Description() string { return i.desc }
func (i modeItem) FilterValue() string { return i.title }

type ModeSelectorModel struct {
	list   list.Model
	choice Mode
	done   bool
}

func NewModeSelector() ModeSelectorModel {
	items := []list.Item{
		modeItem{
			title: "Basic",
			desc:  "Quick email generation with common patterns",
			mode:  BasicMode,
		},
		modeItem{
			title: "Advance",
			desc:  "Bulk input, custom patters, extra controls",
			mode:  AdvancedMode,
		},
	}

	l := list.New(items, list.NewDefaultDelegate(), 40, 10)

	l.Title = "Select Mode"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4"))

	return ModeSelectorModel{
		list: l,
	}
}

func (m ModeSelectorModel) Init() tea.Cmd {
	return nil
}

func (m ModeSelectorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		// Set list size when terminal size is known
		m.list.SetSize(msg.Width, msg.Height-4)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {

		case "enter":
			item := m.list.SelectedItem().(modeItem)
			m.choice = item.mode
			m.done = true
			return m, tea.Quit

		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m ModeSelectorModel) View() string {
	if m.done {
		return ""
	}

	return fmt.Sprintf(
		"%s\n\n%s",
		m.list.View(),
		MutedStyle.Render("↑ ↓ to move • Enter to select"),
	)
}

func (m ModeSelectorModel) Choice() Mode {
	return m.choice
}
