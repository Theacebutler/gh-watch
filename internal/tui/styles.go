package tui

import "charm.land/lipgloss/v2"

var (
	appStyle         = lipgloss.NewStyle().Padding(1, 2)
	headerStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1)
	titleStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("69"))
	labelStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Width(12)
	faintStyle       = lipgloss.NewStyle().Faint(true)
	errorStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	boxStyle         = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(0, 1)
	searchStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(0, 1)
	searchLabelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Bold(true)
)

func statusStyle(status, conclusion string) lipgloss.Style {
	switch conclusion {
	case "success":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	case "failure", "timed_out", "startup_failure", "action_required":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	case "cancelled":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	case "skipped", "neutral":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	}
	switch status {
	case "in_progress":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	case "queued", "waiting", "pending", "requested":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	case "completed":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	}
}

func statusIcon(status, conclusion string) string {
	switch conclusion {
	case "success":
		return "✓"
	case "failure", "timed_out", "startup_failure", "action_required":
		return "✗"
	case "cancelled":
		return "!"
	case "skipped", "neutral":
		return "-"
	}
	switch status {
	case "in_progress":
		return "●"
	case "queued", "waiting", "pending", "requested":
		return "○"
	case "completed":
		return "✓"
	default:
		return "·"
	}
}
