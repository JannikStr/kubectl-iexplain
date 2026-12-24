package ui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
)

type uiState struct {
	tree   *uiTree
	cursor int
}

func InitialModel(tree *uiTree) uiState {
	return uiState{
		tree: tree,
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
			if state.cursor < state.tree.Size() - 1 {
				state.cursor++
			}
		}
	}
	return state, nil
}

func (state uiState) View() tea.View {
	s := fmt.Sprintf("Resource: %s\nGroup: %s\nVersion: %s\n", state.tree.Resource, state.tree.Group, state.tree.Version)
	keys := state.tree.PropKeys()
	slices.Sort(keys)
	for idx, key := range keys {
		if state.cursor == idx {
			s += "> "
		} else {
			s += "  "
		}
		s += fmt.Sprintf("%s\n", key)
	}
	s += "\nPress <q> or <Ctrl-c> to exit"
	view := tea.NewView(s)
	view.AltScreen = true
	return view
}
