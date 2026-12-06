package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type echoService struct {
	input   textinput.Model
	history []string
}

func init() {
	Register(func() Service {
		ti := textinput.New()
		ti.Placeholder = "type something and press enter"
		ti.Focus()
		return &echoService{input: ti}
	})
}

func (e *echoService) Name() string { return "Echo" }
func (e *echoService) Status() string {
	if len(e.history) == 0 {
		return "no messages"
	}
	return "last: " + e.history[len(e.history)-1]
}
func (e *echoService) Init() tea.Cmd { return textinput.Blink }

func (e *echoService) Update(msg tea.Msg) (Service, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && k.String() == "enter" {
		if v := strings.TrimSpace(e.input.Value()); v != "" {
			e.history = append(e.history, v)
			e.input.Reset()
		}
		return e, nil
	}
	var cmd tea.Cmd
	e.input, cmd = e.input.Update(msg)
	return e, cmd
}

func (e *echoService) View(w, h int) string {
	e.input.Width = max(w-4, 10)
	var b strings.Builder
	b.WriteString(titleStyle.Render("Echo") + "\n\n")
	b.WriteString(e.input.View() + "\n\n")
	start := max(len(e.history)-(h-6), 0)
	for _, line := range e.history[start:] {
		b.WriteString("› " + line + "\n")
	}
	return b.String()
}
