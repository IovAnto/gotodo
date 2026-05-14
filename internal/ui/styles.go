package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Palette
	colorBrand      = lipgloss.Color("#61AFEF")
	colorOk         = lipgloss.Color("#63D297")
	colorWarn       = lipgloss.Color("#E3B341")
	colorDanger     = lipgloss.Color("#FF7B72")
	colorMuted      = lipgloss.Color("#6E7681")
	colorSoftText   = lipgloss.Color("#9EA7B3")
	colorPrimaryTxt = lipgloss.Color("#E6EDF3")
	colorPanel      = lipgloss.Color("#161B22")

	// Header
	titleStyle = lipgloss.NewStyle().
			Foreground(colorBrand).
			Bold(true)

	statsStyle = lipgloss.NewStyle().
			Foreground(colorSoftText).
			Padding(0, 2).
			AlignVertical(lipgloss.Center)

	secondaryStyle = lipgloss.NewStyle().Foreground(colorSoftText)
	statusStyle    = lipgloss.NewStyle().Foreground(colorBrand).Italic(true)

	// List items
	checkboxStyle     = lipgloss.NewStyle().Foreground(colorSoftText)
	checkboxDoneStyle = lipgloss.NewStyle().Foreground(colorOk)

	itemStyle             = lipgloss.NewStyle().Foreground(colorPrimaryTxt)
	itemSelectedStyle     = lipgloss.NewStyle().Foreground(colorPrimaryTxt).Bold(true)
	itemDoneStyle         = lipgloss.NewStyle().Foreground(colorSoftText).Bold(true).Strikethrough(true)
	itemDoneSelectedStyle = lipgloss.NewStyle().
				Foreground(colorPrimaryTxt).
				Bold(true).
				Strikethrough(true)
	rowStyle         = lipgloss.NewStyle().Padding(0, 1)
	rowSelectedStyle = lipgloss.NewStyle().Foreground(colorPrimaryTxt).Background(colorPanel).Padding(0, 1)

	prioHighStyle = lipgloss.NewStyle().Foreground(colorDanger).Bold(true)
	prioMedStyle  = lipgloss.NewStyle().Foreground(colorWarn).Bold(true)
	prioLowStyle  = lipgloss.NewStyle().Foreground(colorOk).Bold(true)

	emptyStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true).
			Padding(1, 1)

	// Help bar
	helpStyle = lipgloss.NewStyle().Foreground(colorMuted)
	keyStyle  = lipgloss.NewStyle().Foreground(colorBrand)

	overlayTitleStyle = lipgloss.NewStyle().
				Foreground(colorBrand).
				Bold(true).
				MarginBottom(1)

	deleteTitleStyle = lipgloss.NewStyle().
				Foreground(colorDanger).
				Bold(true).
				MarginBottom(1)

	bottomPopupStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBrand).
				Padding(0, 1)

	bottomPopupTitleStyle = lipgloss.NewStyle().Foreground(colorBrand).Bold(true)
)

func appContainerStyle(horizontalPadding int) lipgloss.Style {
	return lipgloss.NewStyle().Padding(1, horizontalPadding)
}

func overlayStyleForWidth(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBrand).
		Padding(1, 3).
		Width(width)
}

func deleteOverlayStyleForWidth(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorDanger).
		Padding(1, 3).
		Width(width)
}

func priorityStyle(p int) lipgloss.Style {
	switch p {
	case 2:
		return prioHighStyle
	case 1:
		return prioMedStyle
	default:
		return prioLowStyle
	}
}

func priorityDot(p int, done bool) string {
	if done {
		return priorityStyle(p).Render("◌")
	}
	return priorityStyle(p).Render("◉")
}

func helpKey(k, desc string) string {
	return keyStyle.Render(k) + helpStyle.Render(" "+desc)
}
