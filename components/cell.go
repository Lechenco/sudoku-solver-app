package components

import (
	"github.com/Lechenco/sudoku-solver/models/cells"
)

type cellStyling int8
const (
	NORMAL = cellStyling(1)
	ERROR = cellStyling(2)
	HIGHLIGHTING = cellStyling(3)
)

func renderCell(cell *cells.Cell, styling cellStyling) string {
	value := getCellValue(cell)

	switch styling {
	default:
		return value
	}
}

func getCellValue(cell *cells.Cell) string {
	if cell == nil || cell.IsEmpty() {
		return "_ "
	} else {
		return cell.Value.String() + " "
	}
}
