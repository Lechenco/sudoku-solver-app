package components

import (
	"Lechenco/sudoku-solver-app/commands"
	"Lechenco/sudoku-solver-app/styles"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Lechenco/sudoku-solver/models/gamestate"
)

var foregroundStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
var selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("3")).Foreground(lipgloss.Color("8"))

type stepItem struct {
	gamestate.Step
}

func (i stepItem) Title() string { 
	title := i.GetStrategyName() 
	return strings.Replace(title, "_", " ", -1)
}
func (i stepItem) Description() string { return fmt.Sprintf("%v", i.Step) }
func (i stepItem) FilterValue() string { return i.GetStrategyName() }

type StepListModel struct {
	steps []stepItem
	index int
	list list.Model
}

func NewStepListModel() StepListModel {
	steplist := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	steplist.Title = "Steps"

	appStyles := styles.NewAppStyles()

	delegate := itemDelegate{
		&appStyles,
	}

	list := StepListModel{
		list: steplist,
	}

	list.list.SetSize(40, 10)
	list.list.SetFilteringEnabled(false)
	list.list.SetShowHelp(false)
	list.list.SetShowStatusBar(false)
	list.list.Styles.Title = appStyles.Foreground
	list.list.Styles.NoItems = appStyles.Foreground
	list.list.SetDelegate(delegate)

	return list
}

func (l StepListModel) Update(msg tea.Msg) (StepListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case commands.SetNextStepMsg:
		newItem := stepItem{ Step: msg.NextStep }
		l.list.InsertItem(0, newItem)
		return l, nil
	}
	return l, nil
}

func (l StepListModel) View() tea.View {
	return tea.NewView(lipgloss.NewStyle().Render(l.list.View()))
}
