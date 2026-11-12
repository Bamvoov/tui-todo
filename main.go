package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type todo struct {
	text string
	done bool
}

type model struct {
	todos   []todo
	cursor  int
	adding  bool
	newText string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if m.adding {
		switch key.String() {
		case "enter":
			m.todos = append(m.todos, todo{text: m.newText})
			m.newText = ""
			m.adding = false

		case "backspace":
			if len(m.newText) > 0 {
				m.newText = m.newText[:len(m.newText)-1]
			}
		case "esc":
			m.newText = ""
			m.adding = false
		default:
			if len(key.String()) == 1 {
				m.newText += key.String()
			}

		}
		return m, nil
	}

	switch key.String() {
	case "a":
		m.adding = true

	case "q":
		return m, tea.Quit
	case "down":
		if m.cursor < len(m.todos)-1 {
			m.cursor++
		}
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "enter", "":
		m.todos[m.cursor].done = !m.todos[m.cursor].done
	}

	return m, nil
}

func (m model) View() string {
	s := "Your todos\n\n"

	for i, t := range m.todos {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		box := "[ ]"
		if t.done {
			box = "[x]"
		}

		s += fmt.Sprintf("%s %s %s\n", cursor, box, t.text)
	}

	if m.adding {
		s += "\nNew todo: " + m.newText + "_\n"
	}

	s += "\nup/down to move, enter to toggle, a to add, q to quit\n"

	return s
}

func main() {
	p := tea.NewProgram(model{
		todos: []todo{
			{text: "buy milk"},
			{text: "finish Go project"},
			{text: "read about goroutines"},
		},
	})
	if _, err := p.Run(); err != nil {
		fmt.Println("error:", err)
	}
}
