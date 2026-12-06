package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type httpResultMsg struct {
	url     string
	code    int
	latency time.Duration
	err     error
}

type httpService struct {
	urls    []string
	results map[string]httpResultMsg
}

func init() {
	Register(func() Service {
		return &httpService{
			urls: []string{
				"https://example.com",
				"https://github.com",
				"https://www.anthropic.com",
			},
			results: map[string]httpResultMsg{},
		}
	})
}

func (s *httpService) check() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(s.urls))
	for _, u := range s.urls {
		u := u
		cmds = append(cmds, func() tea.Msg {
			start := time.Now()
			client := http.Client{Timeout: 5 * time.Second}
			resp, err := client.Get(u)
			if err != nil {
				return httpResultMsg{url: u, err: err}
			}
			resp.Body.Close()
			return httpResultMsg{url: u, code: resp.StatusCode, latency: time.Since(start)}
		})
	}
	return tea.Batch(cmds...)
}

func (s *httpService) Name() string  { return "HTTP checks" }
func (s *httpService) Init() tea.Cmd { return s.check() }

func (s *httpService) Status() string {
	up := 0
	for _, r := range s.results {
		if r.err == nil && r.code < 400 {
			up++
		}
	}
	return fmt.Sprintf("%d/%d up", up, len(s.urls))
}

func (s *httpService) Update(msg tea.Msg) (Service, tea.Cmd) {
	switch m := msg.(type) {
	case httpResultMsg:
		s.results[m.url] = m
	case tea.KeyMsg:
		if m.String() == "r" {
			s.results = map[string]httpResultMsg{}
			return s, s.check()
		}
	}
	return s, nil
}

func (s *httpService) View(w, h int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("HTTP checks") + dimStyle.Render("  (r to re-run)") + "\n\n")
	for _, u := range s.urls {
		r, done := s.results[u]
		switch {
		case !done:
			b.WriteString(fmt.Sprintf("… %s\n", u))
		case r.err != nil:
			b.WriteString(fmt.Sprintf("✗ %s  %v\n", u, r.err))
		default:
			b.WriteString(fmt.Sprintf("✓ %s  %d  %dms\n", u, r.code, r.latency.Milliseconds()))
		}
	}
	return b.String()
}
