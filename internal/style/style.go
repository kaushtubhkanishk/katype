package style

import "charm.land/lipgloss/v2"

//TODO: Implement all these styles as an enum

var (
	CorrectStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#57CC99"))
	IncorrectStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#EF233C"))
	DimStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280"))
	CursorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FBBF24"))
)
