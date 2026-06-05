package tui

import "github.com/charmbracelet/lipgloss"

var (
	AppStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#87AFFF")).
			Padding(0, 2)

	HeaderBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Padding(0, 1)

	WeekdayStyle = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#B0C4FF")).
			Bold(true)

	CellDefault = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#FFFFFF"))

	CellWork = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#00FF5F")).
			Bold(true)

	CellServices = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#FFD700")).
			Bold(true)

	CellWorkServices = lipgloss.NewStyle().
				Width(7).
				Align(lipgloss.Center).
				Foreground(lipgloss.Color("#FFD700")).
				Bold(true).
				Background(lipgloss.Color("#003300"))

	CellNonWork = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#808080"))

	CellSelected = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#000000")).
			Background(lipgloss.Color("#FFFFFF")).
			Bold(true)

	CellSelectedWork = lipgloss.NewStyle().
				Width(7).
				Align(lipgloss.Center).
				Foreground(lipgloss.Color("#000000")).
				Background(lipgloss.Color("#00FF5F")).
				Bold(true)

	CellSelectedServices = lipgloss.NewStyle().
				Width(7).
				Align(lipgloss.Center).
				Foreground(lipgloss.Color("#000000")).
				Background(lipgloss.Color("#FFD700")).
				Bold(true)

	CellToday = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Underline(true)

	CellTodayWork = lipgloss.NewStyle().
			Width(7).
			Align(lipgloss.Center).
			Foreground(lipgloss.Color("#00FF5F")).
			Bold(true).
			Underline(true)

	InfoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF87"))

	WarnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4444")).
			Bold(true)

	SubduedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#87AFFF"))

	FormLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true)

	HelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#87AFFF"))

	DebtStyle = lipgloss.NewStyle().
			Bold(true)

	DividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3A5CBF"))
)
