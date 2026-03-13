// tui/styles.go
package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Palette
	ColorPrimary = lipgloss.Color("63")  // Indigo
	ColorText    = lipgloss.Color("240") // Dark Grey

	// BaseBoardStyle defines the static visual properties of the game board.
	// Note: We do not set MarginLeft here, because Harmonica controls that dynamically!
	BaseBoardStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(0, 1)
)
