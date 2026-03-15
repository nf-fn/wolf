package ui

import "github.com/charmbracelet/lipgloss"

// Global styles for the TUI application.
var (
	TitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#81A1CB")).
			Padding(0, 1).
			Margin(0, 0).
			Bold(true)

	StatusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#81A1CB")).
			Padding(0, 1).
			Margin(0, 0)

	HelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#81A1CB")).
			Padding(0, 1).
			Margin(0, 0)

	InputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#333333")).
			Padding(0, 1).
			Margin(0, 0)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F5A9A9")).
			Bold(true)

	NormalTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#DDDDDD")).
			Padding(0, 1).
			Margin(0, 0)
)
