package components

import (
	"charm.land/lipgloss/v2"
	"github.com/Lechenco/sudoku-solver/models/cells"
)

type cellStyling int8
const (
	NORMAL = cellStyling(1)
	ERROR = cellStyling(2)
	HIGHLIGHTING = cellStyling(3)
)

var highlightingStyle = lipgloss.NewStyle().Background(lipgloss.Color("3")).Foreground(lipgloss.Color("8"))

func renderCell(cell *cells.Cell, styling cellStyling) string {
	value := getCellValue(cell)

	switch styling {
	case HIGHLIGHTING:
		return highlightingStyle.Render(value) + " "
	default:
		return value + " "
	}
}

func getCellValue(cell *cells.Cell) string {
	if cell == nil || cell.IsEmpty() {
		return "_"
	} else {
		return cell.Value.String()
	}
}
