package commands

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Lechenco/sudoku-solver/models/board"
	"github.com/Lechenco/sudoku-solver/models/cells"
	"github.com/Lechenco/sudoku-solver/models/gamestate"
)

type UpdateStateMsg struct {
	Board board.Board
	NextStep gamestate.Step
	ErrorMessage string
}

func UpdateState(msg UpdateStateMsg) tea.Cmd {
	return func() tea.Msg {
		return msg
	}
}

type UpdateBoardMsg struct {
	Board board.Board
	HighlightCells []cells.Position
}

func UpdateBoard(board board.Board, highlightCells []cells.Position) tea.Cmd {
	return func() tea.Msg {
		return UpdateBoardMsg{
			Board: board,
			HighlightCells: highlightCells,
		}
	}
}

type SetNextStepMsg struct {
	NextStep gamestate.Step
}

func SetNextStep(nextStep gamestate.Step) tea.Cmd {
	return func() tea.Msg {

		return SetNextStepMsg{
			nextStep,
		}
	}
}
