package main

import (
	"Lechenco/sudoku-solver-app/commands"
	"Lechenco/sudoku-solver-app/components"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	solver "github.com/Lechenco/sudoku-solver"
	"github.com/Lechenco/sudoku-solver/models/cells"
	"github.com/Lechenco/sudoku-solver/services/strategy"
)

type appModel struct {
	sudokuSolver solver.SudokuSolver
	board        components.BoardModel
	steplist components.StepListModel
}

func initialModel() appModel {
	s, err := solver.NewSudokuSolver(
		"9  5 8  7 8 3 29 5 54    8  7 68  321    4  85  219 6    9 6  1726  1 4   147  56", 
		[]strategy.Strategy{strategy.HiddenSingleStrategyInstance(), strategy.NakedSingleStrategyInstance()},
	)

	if err != nil {
		panic("Erro ao iniciar modelo")
	}

	return appModel{
		sudokuSolver: s,
		steplist: components.NewStepListModel(),
	}
}

func (a appModel) Init() tea.Cmd {
	return commands.UpdateState(
		commands.UpdateStateMsg{
			Board: a.sudokuSolver.GetState().Board,
		},
	)
}

func (a appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		case "space":
			step, err := a.sudokuSolver.Step()
			if err != nil {
				return a, commands.UpdateState(commands.UpdateStateMsg{
					Board: a.sudokuSolver.GetState().Board,
					ErrorMessage: err.Error(),
				})
			}
			return a, commands.UpdateState(commands.UpdateStateMsg{
				Board: a.sudokuSolver.GetState().Board,
				NextStep: step,
			})
		}

	case commands.UpdateStateMsg:
		cmds := []tea.Cmd{}
		if msg.ErrorMessage != ""{
			return a, nil
		}
		highlightPosition := []cells.Position{}
		if msg.NextStep != nil {
			cmds = append(cmds, commands.SetNextStep(msg.NextStep))
			highlightPosition = []cells.Position{msg.NextStep.GetPosition()}
		}
		cmds = append(cmds, commands.UpdateBoard(msg.Board, highlightPosition))
		return a, tea.Batch(cmds...)

	case commands.UpdateBoardMsg:
		b, c := a.board.Update(msg)
		cmd = c
		a.board = b

	case commands.SetNextStepMsg:
		l, c := a.steplist.Update(msg)
		cmd = c
		a.steplist = l
	}

	return a, cmd
}

func (a appModel) View() tea.View {
	var s strings.Builder

	s.WriteString(
		lipgloss.JoinHorizontal(
			lipgloss.Top, a.board.View().Content, a.steplist.View().Content),
		)

	return tea.NewView(s.String())
}

func main() {
	p := tea.NewProgram(initialModel())

	if _, err := p.Run(); err != nil {
		fmt.Printf("Um erro ocorreu: %v", err)
		os.Exit(1)
	}
}
