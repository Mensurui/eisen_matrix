package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)


type Task struct{
	ID int
	Title string
	Urgent bool
	Important bool
	Done bool
}

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205"))

	boxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1)

	cursorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("229")).
		Bold(true)

	doneStyle = lipgloss.NewStyle().
		Faint(true)
)


func quadrant(t Task) int {
    switch {
    case t.Urgent && t.Important:
        return 0
    case !t.Urgent && t.Important:
        return 1
    case t.Urgent && !t.Important:
        return 2
    default:
        return 3 
    }
}

type model struct{
	tasks []Task
	cursor int
}

func initialModel() model {
	tasks := []Task{
    {
        ID: 1,
        Title: "Do something great",
        Urgent: true,
        Important: true,
        Done: false,
    },
    {
        ID: 2,
        Title: "Clean downloads folder",
        Urgent: false,
        Important: false,
        Done: false,
    },
}
	return model{
		tasks: tasks,
		cursor: 0,
	}
}

func (m model) Init()tea.Cmd{
	return nil
}


func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {

    case tea.KeyMsg:

        switch msg.String() {

        case "ctrl+c", "q":
            return m, tea.Quit

        case "up", "k":
            if m.cursor > 0 {
                m.cursor--
            }
				case "down", "j":
	if m.cursor < len(m.tasks)-1 {
		m.cursor++
	}
	case "u":
	idx := m.visibleTaskIndex()
	if idx >= 0 {
		m.tasks[idx].Urgent = !m.tasks[idx].Urgent
	}

	case "i":
	idx := m.visibleTaskIndex()
	if idx >= 0 {
		m.tasks[idx].Important = !m.tasks[idx].Important
	}
	case "x":
	idx := m.visibleTaskIndex()
	if idx >= 0 {
		m.tasks[idx].Done = !m.tasks[idx].Done
	}


        }
    }

    return m, nil
}

var quadrantTitles = []string{
	"DO NOW (Urgent + Important)",
	"SCHEDULE (Important, Not Urgent)",
	"DELEGATE (Urgent, Not Important)",
	"ELIMINATE (Not Urgent, Not Important)",
}

func (m model) View() string {
	cursorIndex := 0

	topLeft := renderQuadrant(m, 0, &cursorIndex)
	topRight := renderQuadrant(m, 1, &cursorIndex)
	bottomLeft := renderQuadrant(m, 2, &cursorIndex)
	bottomRight := renderQuadrant(m, 3, &cursorIndex)

	topRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		topLeft,
		topRight,
	)

	bottomRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		bottomLeft,
		bottomRight,
	)

	matrix := lipgloss.JoinVertical(
		lipgloss.Left,
		topRow,
		bottomRow,
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		"Eisenhower Matrix\n",
		matrix,
		"\n↑/↓ move  u/i classify  x done  q quit",
	)
}


func renderQuadrant(m model, q int, startCursor *int) string {
	var content string

	for _, t := range m.tasks {
		if quadrant(t) != q {
			continue
		}

		cursor := " "
		if *startCursor == m.cursor {
			cursor = cursorStyle.Render(">")
		}

		title := t.Title
		if t.Done {
			title = doneStyle.Render(title)
		}

		content += fmt.Sprintf("%s %s\n", cursor, title)
		*startCursor++
	}

	if content == "" {
		content = " "
	}

	return boxStyle.Render(
		titleStyle.Render(quadrantTitles[q]) + "\n" + content,
	)
}




func (m model) visibleTaskIndex() int {
	visible := 0

	for i, t := range m.tasks {
		_ = t // just clarity
		if visible == m.cursor {
			return i
		}
		visible++
	}

	return -1
}



func main(){
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil{
		fmt.Printf("Alas, there's been an error: %v", err)
        os.Exit(1)
	}
}
