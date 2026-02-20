package main

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

type tickMsg time.Time

func tickEvery(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// windowUnit controls how the Window column is displayed.
type windowUnit int

const (
	unitSeconds windowUnit = iota
	unitMinutes
	unitHours
	unitDays
)

func (u windowUnit) next() windowUnit {
	return (u + 1) % 4
}

func (u windowUnit) label() string {
	switch u {
	case unitMinutes:
		return "Window (m)"
	case unitHours:
		return "Window (h)"
	case unitDays:
		return "Window (d)"
	default:
		return "Window (s)"
	}
}

func (u windowUnit) format(seconds int64) string {
	if seconds < 0 {
		return "—"
	}
	switch u {
	case unitMinutes:
		v := float64(seconds) / 60
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%.1f", v)
	case unitHours:
		v := float64(seconds) / 3600
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%.2f", v)
	case unitDays:
		v := float64(seconds) / 86400
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%.2f", v)
	default:
		return fmt.Sprintf("%d", seconds)
	}
}

// model is the bubbletea model for the dashboard.
type model struct {
	table      table.Model
	reader     CounterReader
	unit       windowUnit
	counters   []CounterRow
	err        error
}

func newModel(reader CounterReader) model {
	t := table.New(
		table.WithColumns(columnsForUnit(unitSeconds)),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	return model{table: t, reader: reader, unit: unitSeconds}
}

func columnsForUnit(u windowUnit) []table.Column {
	return []table.Column{
		{Title: "Resource Key", Width: 30},
		{Title: "Count", Width: 10},
		{Title: "Bucket", Width: 22},
		{Title: u.label(), Width: 12},
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.refresh(), tickEvery(2*time.Second))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "w":
			m.unit = m.unit.next()
			m.table.SetColumns(columnsForUnit(m.unit))
			m.table.SetRows(m.buildRows())
			return m, nil
		}
	case tickMsg:
		return m, tea.Batch(m.refresh(), tickEvery(2*time.Second))
	case countersMsg:
		m.counters = msg
		m.table.SetRows(m.buildRows())
		return m, nil
	case errMsg:
		m.err = msg.err
		return m, nil
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).
		Render("erl dashboard") + "  (refreshes every 2s, w = cycle window unit, q to quit)\n\n"

	if m.err != nil {
		return header + fmt.Sprintf("Error: %v\n", m.err)
	}

	return header + baseStyle.Render(m.table.View()) + "\n"
}

type errMsg struct{ err error }
type countersMsg []CounterRow

func (m model) buildRows() []table.Row {
	rows := make([]table.Row, len(m.counters))
	for i, c := range m.counters {
		rows[i] = table.Row{
			c.Key,
			fmt.Sprintf("%d", c.Count),
			c.BucketKey,
			m.unit.format(c.WindowSeconds),
		}
	}
	return rows
}

func (m model) refresh() tea.Cmd {
	return func() tea.Msg {
		counters, err := m.reader.ReadCounters()
		if err != nil {
			return errMsg{err}
		}
		return countersMsg(counters)
	}
}
