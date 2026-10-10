package components

import (
	"Lechenco/sudoku-solver-app/styles"
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)


type itemDelegate struct {
	styles *styles.AppStyles
}

func (d itemDelegate) Height() int { return 2 }
func (f itemDelegate) Spacing() int { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil}
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	i, ok := item.(stepItem)
	if !ok {
		return
	}
	
	fn := func (title, description string) string { return renderItem(title, description, d.styles.List.Item) }

	if index == m.Index() {
		fn = func (title, description string) string { return renderItem(title, description, d.styles.List.HighlightedItem) }
	}

	fmt.Fprint(w, fn(i.Title(), i.Description()))
}


func renderItem(title, description string, style styles.ItemListStyles) string {
	renderedTitle := style.Title.Render(title)
	renderedDescription := style.Description.Render(description)
	return style.Border.Render(
		fmt.Sprintf("%s\n%s", renderedTitle, renderedDescription),
	)
}

