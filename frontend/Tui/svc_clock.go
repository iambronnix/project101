package main

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type clockTickMsg time.Time

type clockService struct{ now time.Time }

func init() { Register(func() Service { return &clockService{now: time.Now()} }) }

func clockTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return clockTickMsg(t) })
}

func (c *clockService) Name() string   { return "Clock" }
func (c *clockService) Status() string { return c.now.Format("15:04:05") }
func (c *clockService) Init() tea.Cmd  { return clockTick() }

func (c *clockService) Update(msg tea.Msg) (Service, tea.Cmd) {
	if t, ok := msg.(clockTickMsg); ok {
		c.now = time.Time(t)
		return c, clockTick()
	}
	return c, nil
}

func (c *clockService) View(w, h int) string {
	return titleStyle.Render("Clock") + "\n\n" +
		c.now.Format("Monday, 02 January 2006") + "\n" +
		c.now.Format("15:04:05 MST")
}
