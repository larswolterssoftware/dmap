package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLogViewQGoesBack(t *testing.T) {
	cs, err := listContainers(false)
	if err != nil || len(cs) == 0 {
		t.Skip("no running container")
	}
	var m tea.Model = newModel()
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 20})
	m, _ = m.Update(containersMsg(cs[:1]))
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	if m.(model).logs == nil || cmd == nil {
		t.Fatal("log view not opened")
	}
	m, _ = m.Update(cmd()) // first batch of lines (or end)
	if !strings.Contains(m.View(), "logs: "+cs[0].Names) {
		t.Errorf("log header missing:\n%s", m.View())
	}

	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if m.(model).logs != nil {
		t.Fatal("q did not close logs")
	}
	if cmd != nil {
		if _, quit := cmd().(tea.QuitMsg); quit {
			t.Fatal("q quit the app instead of going back")
		}
	}
	if !strings.Contains(m.View(), "containers") {
		t.Error("not back on container list")
	}
}
