package main

import tea "github.com/charmbracelet/bubbletea"

// Service is the plugin contract. Implement it, call Register in init(),
// and the service shows up in the sidebar automatically.
type Service interface {
	// Name is shown in the sidebar.
	Name() string
	// Status is a short one-line summary shown under the name.
	Status() string
	// Init starts any background work (tickers, pollers...).
	Init() tea.Cmd
	// Update receives every non-key message (so background services keep
	// running even when not selected) and key messages only while focused.
	Update(msg tea.Msg) (Service, tea.Cmd)
	// View renders the service inside the main pane.
	View(width, height int) string
}

var registry []func() Service

// Register adds a service constructor. Call it from an init() function.
func Register(factory func() Service) {
	registry = append(registry, factory)
}
