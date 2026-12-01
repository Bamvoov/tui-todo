package main

import (
	"encoding/json"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type todo struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}
type model struct {
	todos   []todo
	cursor  int
	adding  bool
	newText string
	editing int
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
			if m.newText != "" {
				if m.editing >= 0 {
					m.todos[m.editing].Text = m.newText
				} else {
					m.todos = append(m.todos, todo{Text: m.newText})
				}
			}
			m.newText = ""
			m.adding = false
			m.editing = -1

		case "backspace":
			if len(m.newText) > 0 {
				m.newText = m.newText[:len(m.newText)-1]
			}

		case "esc":
			m.newText = ""
			m.adding = false
			m.editing = -1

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

	case "q", "ctrl+c":
		save(m.todos)
		return m, tea.Quit

	case "down":
		if m.cursor < len(m.todos)-1 {
			m.cursor++
		}

	case "up":
		if m.cursor > 0 {
			m.cursor--
		}

	case "enter":
		if len(m.todos) > 0 {
			m.todos[m.cursor].Done = !m.todos[m.cursor].Done
		}

	case "e":
		if len(m.todos) > 0 {
			m.adding = true
			m.editing = m.cursor
			m.newText = m.todos[m.cursor].Text
		}

	case "d":
		if len(m.todos) > 0 {
			m.todos = append(m.todos[:m.cursor], m.todos[m.cursor+1:]...)
			if m.cursor >= len(m.todos) && m.cursor > 0 {
				m.cursor--
			}
		}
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
		if t.Done {
			box = "[x]"
		}

		s += fmt.Sprintf("%s %s %s\n", cursor, box, t.Text)
	}

	if m.adding {
		s += "\nNew todo: " + m.newText + "_\n"
	}

	s += "\nup/down to move, enter to toggle, a to add, d to delete, q to quit\n"

	return s
}

func save(todos []todo) error {
	data, err := json.MarshalIndent(todos, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile("todos.json", data, 0644)
}

func load() ([]todo, error) {
	data, err := os.ReadFile("todos.json")
	if err != nil {
		return nil, err
	}
	var todos []todo
	err = json.Unmarshal(data, &todos)
	return todos, err
}

func main() {
	todos, err := load()
	if err != nil {
		todos = []todo{}
	}
	p := tea.NewProgram(model{todos: todos, editing: -1})
	if _, err := p.Run(); err != nil {
		fmt.Println("error:", err)
	}
}
