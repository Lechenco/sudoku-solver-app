package styles

import "charm.land/lipgloss/v2"

type boardStyles struct {
	Error lipgloss.Style
	Highlighted lipgloss.Style
}

type ItemListStyles struct {
	Title lipgloss.Style
	Description lipgloss.Style
	Border lipgloss.Style
}
type listStyles struct {
	Title lipgloss.Style
	Item ItemListStyles
	HighlightedItem ItemListStyles
}


type AppStyles struct {
	Board boardStyles
	List listStyles

	Foreground lipgloss.Style
}

func NewAppStyles() AppStyles {
	errorStyle := lipgloss.NewStyle().Background(lipgloss.Color("2")).Foreground(lipgloss.Color("8"))
	highlightedStyle := lipgloss.NewStyle().Background(lipgloss.Color("3")).Foreground(lipgloss.Color("8"))
	foregroundStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	return AppStyles{
		Board: boardStyles{
			Error: errorStyle,
			Highlighted: highlightedStyle,
		},
		List: listStyles{
			Title: foregroundStyle,
			Item: ItemListStyles{
				Title: foregroundStyle,
				Description: lipgloss.NewStyle().Foreground(lipgloss.Color("7")),
				Border: lipgloss.NewStyle().Border(lipgloss.HiddenBorder()),
			},
			HighlightedItem: ItemListStyles{
				Title: lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
				Description: lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
				Border: lipgloss.NewStyle().Border(lipgloss.InnerHalfBlockBorder()).BorderStyle(lipgloss.RoundedBorder()),
			},
		},
		Foreground: foregroundStyle,
	}
}
