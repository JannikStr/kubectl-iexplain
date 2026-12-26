package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	lgTree "charm.land/lipgloss/v2/tree"
)

var panel = lipgloss.NewStyle().
	BorderForeground(lipgloss.White).
	Border(lipgloss.RoundedBorder())

type uiState struct {
	tree      *uiTree
	cursor    int
	termWidth, termHeight int
}

func InitialModel(tree *uiTree) uiState {
	return uiState{
		tree:   tree,
		cursor: 0,
	}
}

func (state uiState) Init() tea.Cmd {
	return nil
}

func (state uiState) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return state, tea.Quit
		case "up", "k":
			if state.cursor > 0 {
				state.cursor--
			}
		case "down", "j":
			// FIXME Use tree node size
			if state.cursor < state.tree.Size()-1 {
				state.cursor++
			}
		}
	case tea.WindowSizeMsg:
		state.termWidth = msg.Width
		state.termHeight = msg.Height
	}
	return state, nil
}

func (state uiState) View() tea.View {
	header := fmt.Sprintf("Resource: %s\nGroup: %s\nVersion: %s\n", state.tree.Resource, state.tree.Group, state.tree.Version)
	var treeBody, treeView string
	uiTree := state.tree.buildUITree()
	uiTree.Enumerator(state.treeEnumerator)
	treeBody += lipgloss.Sprintln(uiTree)
	treeView += "Not implemented yet"

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		panel.Width(state.termWidth/2).Height(state.termHeight-10).Render(treeBody),
		panel.Width(state.termWidth/2).Height(state.termHeight-10).Render(treeView),
	)

	footer := "Press <q> or <Ctrl-c> to exit"

	stacked := lipgloss.JoinVertical(
		lipgloss.Left,
		panel.Width(state.termWidth).Height(3).Render(header),
		body,
		panel.Width(state.termWidth).Render(footer),
	)

	view := tea.NewView(stacked)
	view.AltScreen = true
	return view
}

func (state *uiState) treeEnumerator(children lgTree.Children, idx int) string {
	basePrefix := lgTree.RoundedEnumerator(children, idx)
	if state.cursor == idx {
		return "> " + basePrefix
	}
	return "  " + basePrefix
}
