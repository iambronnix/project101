package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const sidebarWidth = 26

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	selStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("230"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	accentColor = lipgloss.Color("212")
	idleColor   = lipgloss.Color("240")
)

type model struct {
	services      []Service
	cursor        int
	focused       bool // true = keys go to the active service
	width, height int
}

func newModel() model {
	m := model{}
	for _, f := range registry {
		m.services = append(m.services, f())
	}
	return m
}

func (m model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.services))
	for _, s := range m.services {
		cmds = append(cmds, s.Init())
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.focused {
			if msg.String() == "esc" {
				m.focused = false
				return m, nil
			}
			s, cmd := m.services[m.cursor].Update(msg)
			m.services[m.cursor] = s
			return m, cmd
		}
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.services)-1 {
				m.cursor++
			}
		case "enter", "right", "l":
			if len(m.services) > 0 {
				m.focused = true
			}
		}
		return m, nil
	}

	// Everything else (ticks, HTTP results, blink...) goes to every service.
	cmds := make([]tea.Cmd, 0, len(m.services))
	for i := range m.services {
		s, cmd := m.services[i].Update(msg)
		m.services[i] = s
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	if m.width == 0 || len(m.services) == 0 {
		return "loading..."
	}
	innerH := max(m.height-4, 3) // footer line + borders

	// Sidebar
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("Services") + "\n\n")
	for i, s := range m.services {
		name, marker := s.Name(), "  "
		if i == m.cursor {
			marker = "▸ "
			name = selStyle.Render(name)
		}
		sb.WriteString(marker + name + "\n")
		sb.WriteString("  " + dimStyle.Render(s.Status()) + "\n")
	}
	sidebarBorder, mainBorder := accentColor, idleColor
	if m.focused {
		sidebarBorder, mainBorder = idleColor, accentColor
	}
	sidebar := lipgloss.NewStyle().
		Width(sidebarWidth).Height(innerH).Padding(0, 1).
		Border(lipgloss.RoundedBorder()).BorderForeground(sidebarBorder).
		Render(sb.String())

	// Main pane
	mainW := max(m.width-sidebarWidth-6, 10)
	content := m.services[m.cursor].View(mainW-2, innerH)
	main := lipgloss.NewStyle().
		Width(mainW).Height(innerH).Padding(0, 1).
		Border(lipgloss.RoundedBorder()).BorderForeground(mainBorder).
		Render(content)

	help := "↑/↓ select • enter open • q quit"
	if m.focused {
		help = "esc back to list • ctrl+c quit"
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main) + "\n" + dimStyle.Render(help)
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
