package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestHelpLineFits(t *testing.T) {
	lipgloss.SetColorProfile(termenv.Ascii)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	for _, w := range []int{40, 80, 100, 120, 160} {
		if got := lipgloss.Width(helpLine(w)); got > w {
			t.Errorf("helpLine(%d) is %d cells wide", w, got)
		}
	}
	if got := helpLine(160); !strings.Contains(got, "i inspect") {
		t.Errorf("full help missing inspect hint: %q", got)
	}
}

func TestViewShowsContainers(t *testing.T) {
	var m tea.Model = newModel()
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 20})
	m, _ = m.Update(containersMsg{{ID: "abc123", Names: "web", Image: "nginx", State: "running", Status: "Up 2m", Networks: "app_default"}})
	v := m.View()
	for _, want := range []string{"web", "nginx", "running", "app_default", "1 containers"} {
		if !strings.Contains(v, want) {
			t.Errorf("view missing %q", want)
		}
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	if !strings.Contains(m.View(), "Remove web?") {
		t.Error("no delete confirm")
	}
}

func TestOpenKey(t *testing.T) {
	var m tea.Model = newModel()
	m, _ = m.Update(containersMsg{{ID: "a", Names: "app", State: "running",
		Ports: "0.0.0.0:8080->80/tcp, 0.0.0.0:3001->3000/tcp"}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	if v := m.View(); !strings.Contains(v, "[1] localhost:8080") || !strings.Contains(v, "[2] localhost:3001") {
		t.Errorf("no port picker:\n%s", v)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.(model).pick != nil {
		t.Error("esc did not cancel picker")
	}

	m, _ = m.Update(containersMsg{{ID: "b", Names: "worker", State: "running"}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	if !strings.Contains(m.View(), "no published port") {
		t.Error("expected no-port message")
	}

	m, _ = m.Update(containersMsg{{ID: "c", Names: "redis", State: "running", Ports: "0.0.0.0:6379->6379/tcp"}})
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	if cmd != nil || !strings.Contains(m.View(), "no web port (6379 is redis)") {
		t.Errorf("redis should not open:\n%s", m.View())
	}
}

func TestStartStopAsksFirst(t *testing.T) {
	var m tea.Model = newModel()
	m, _ = m.Update(containersMsg{{ID: "a", Names: "web", State: "running"}})

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	if cmd != nil {
		t.Error("s acted without confirmation")
	}
	if !strings.Contains(m.View(), "Stop web? (y/N)") {
		t.Errorf("no stop prompt:\n%s", m.View())
	}

	// Anything but y cancels.
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	if cmd != nil || m.(model).confirm != nil {
		t.Error("n did not cancel")
	}

	// y runs the stop.
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if cmd == nil {
		t.Error("y did not return the stop command")
	}
	if !strings.Contains(m.(model).status, "stopping web") {
		t.Errorf("status = %q", m.(model).status)
	}

	// A stopped container asks before starting.
	m, _ = m.Update(containersMsg{{ID: "b", Names: "old", State: "exited"}})
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	if cmd != nil {
		t.Error("start acted without confirmation")
	}
	if !strings.Contains(m.View(), "Start old? (y/N)") {
		t.Errorf("no start prompt:\n%s", m.View())
	}
}

func TestVersionInView(t *testing.T) {
	lipgloss.SetColorProfile(termenv.Ascii)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	old := version
	version = "v9.9.9"
	defer func() { version = old }()

	var m tea.Model = newModel()
	m, _ = m.Update(containersMsg{{ID: "a", Names: "web", State: "running"}})
	if !strings.Contains(m.View(), "v9.9.9") {
		t.Errorf("version missing from view:\n%s", m.View())
	}
}
