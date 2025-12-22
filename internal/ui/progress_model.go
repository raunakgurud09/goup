package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"goup/internal/validator"
)

type resultMsg validator.Result

type ProgressModel struct {
	rows        []emailRow
	spinner     spinner.Model
	results     <-chan validator.Result
	showExplain bool
	remaining   int
	done        bool
}

func NewProgressModel(
	emails []string,
	results <-chan validator.Result,
) ProgressModel {
	rows := make([]emailRow, len(emails))
	for i, e := range emails {
		rows[i] = emailRow{
			Email: e,
			State: stateChecking,
		}
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = SpinnerStyle

	return ProgressModel{
		rows:      rows,
		spinner:   s,
		results:   results,
		remaining: len(emails),
	}
}

func (m ProgressModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, waitForResult(m.results))
}

func waitForResult(ch <-chan validator.Result) tea.Cmd {
	return func() tea.Msg {
		res, ok := <-ch
		if !ok {
			return nil
		}
		return resultMsg(res)
	}
}

func (m ProgressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, tea.Quit
	}

	switch msg := msg.(type) {

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case resultMsg:
		for i := range m.rows {
			if m.rows[i].Email == msg.Email {
				switch msg.Status {
				case validator.Valid:
					m.rows[i].State = stateValid
				case validator.Invalid:
					m.rows[i].State = stateInvalid
				default:
					m.rows[i].State = stateUnknown
				}
				m.rows[i].Confidence = msg.Confidence
				m.rows[i].Reason = msg.Reason
				m.remaining--
				break
			}
		}
		if m.remaining == 0 {
			m.done = true
			return m, tea.Quit
		}
		return m, waitForResult(m.results)
	}

	return m, nil
}

func (m ProgressModel) View() string {
	var out string

	for _, row := range m.rows {
		switch row.State {
		case stateChecking:
			out += fmt.Sprintf("%s %s\n", m.spinner.View(), row.Email)
		case stateValid:
			out += fmt.Sprintf("✅ %s (%d%%)\n", row.Email, row.Confidence)
		case stateInvalid:
			out += fmt.Sprintf("❌ %s (%d%%)\n", row.Email, row.Confidence)
		case stateUnknown:
			out += fmt.Sprintf("⚠️  %s (%d%%)\n", row.Email, row.Confidence)
		}
	}

	return lipgloss.NewStyle().Padding(1).Render(out)
}

func (m ProgressModel) Results() []ResultRow {
	results := make([]ResultRow, len(m.rows))
	for i, row := range m.rows {
		results[i] = ResultRow{
			Email:      row.Email,
			Status:     row.State.String(),
			Confidence: row.Confidence,
			Reason:     row.Reason,
		}
	}
	return results
}
