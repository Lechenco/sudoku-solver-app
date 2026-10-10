package components

import (
	"Lechenco/sudoku-solver-app/commands"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Lechenco/sudoku-solver/models/board"
	"github.com/Lechenco/sudoku-solver/models/cells"
)

var boardStyle = lipgloss.NewStyle().Border(lipgloss.InnerHalfBlockBorder()).BorderStyle(lipgloss.RoundedBorder()).Margin(1)

type BoardModel struct {
	board *board.Board
	highlights []cells.Position
}

func (b BoardModel) Update(msg tea.Msg) (BoardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case commands.UpdateBoardMsg:
		b.board = &msg.Board
		b.highlights = msg.HighlightCells
	}
	return b, nil
}

func (b BoardModel) View() tea.View {
	if b.board == nil {
		return renderBoard(board.Board{}, b.highlights)
	} else {
		return renderBoard(*b.board, b.highlights)
	}
}

func renderBoard(board board.Board, highlights []cells.Position) tea.View {
	var s strings.Builder
	midBorder := " ──────┼───────┼────── \n"

	for i, row := range board.Cells {
		s.WriteString(" ")

		for j, cell := range row {
			if cell != nil && isHighlighted(cell.Position, highlights) {
				s.WriteString(renderCell(cell, HIGHLIGHTING))
			} else {
				s.WriteString(renderCell(cell, NORMAL))
			}
			if (j+1)%3 == 0 && j != 8 {
				s.WriteString("│ ")
			}
		}
		if i != 8 {
			s.WriteString("\n")
		}
		if (i+1)%3 == 0 && i != 8 {
			s.WriteString(midBorder)
		}
	}
	return tea.NewView(boardStyle.Render(s.String()) + "\n")
}

func isHighlighted(position cells.Position, highlights []cells.Position) bool {
	return slices.Contains(highlights, position)
}
