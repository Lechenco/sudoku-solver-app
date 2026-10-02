package components

import (
	"Lechenco/sudoku-solver-app/commands"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Lechenco/sudoku-solver/models/board"
)

var boardStyle = lipgloss.NewStyle().Border(lipgloss.InnerHalfBlockBorder()).BorderStyle(lipgloss.RoundedBorder())

type BoardModel struct {
	board *board.Board
}

func (b BoardModel) Init() tea.Cmd {
	return nil
}

func (b BoardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case commands.UpdateBoardMsg:
		b.board = &msg.Board
	}
	return b, nil
}

func (b BoardModel) View() tea.View {
	if b.board == nil {
		return renderBoard(board.Board{})
	} else {
		return renderBoard(*b.board)
	}
}

func renderBoard(board board.Board) tea.View {
	var s strings.Builder
	midBorder := " ──────┼───────┼────── \n"

	for i, row := range board.Cells {
		s.WriteString(" ")

		for j, cell := range row {
			s.WriteString(renderCell(cell, NORMAL))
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

