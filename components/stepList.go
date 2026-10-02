package components

import (
	"Lechenco/sudoku-solver-app/commands"
	"fmt"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Lechenco/sudoku-solver/models/gamestate"
)

type styles struct {
	list lipgloss.Style
}

type stepItem struct {
	gamestate.Step
}

func (i stepItem) Title() string { return i.GetStrategyName() }
func (i stepItem) Description() string { return fmt.Sprintf("%v", i.Step) }
func (i stepItem) FilterValue() string { return i.GetStrategyName() }

type StepListModel struct {
	steps []stepItem
	index int
	list list.Model
	styles styles
}

func NewStepListModel() StepListModel {
	steplist := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	steplist.Title = "Steps"

	list := StepListModel{
		list: steplist,
	}

	list.list.SetSize(30, 30)

	return list
}

func (l StepListModel) Init() tea.Cmd {
	return nil
}

func (l StepListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case commands.UpdateStepsMsg:
		newItem := stepItem{ Step: msg.NextStep }
		insCmd := l.list.InsertItem(0, newItem)
		return l, insCmd
	}
	return nil, nil
}

func (l StepListModel) View() tea.View {
	return tea.NewView(l.styles.list.Render(l.list.View()))
}
