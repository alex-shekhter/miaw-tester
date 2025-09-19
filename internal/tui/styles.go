package tui

import "github.com/charmbracelet/lipgloss"

var (
	// senderStyle is for messages sent by the user.
	// It uses adaptive colors to look good on light and dark backgrounds.
	senderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")). // A nice purple
			Padding(0, 1)

	// botStyle is for messages received from the bot/agent.
	botStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("205")). // A nice pink
			Padding(0, 1)

	// errorStyle is for displaying errors.
	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#A40000", Dark: "#FF4D4D"})
)
