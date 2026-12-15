package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestStateColors(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	cs := []Container{
		{ID: "a", Names: "web", State: "running"},
		{ID: "b", Names: "db", State: "exited"},
	}
	out := renderTable(cs, columns(100), 0, 0, 10)
	for _, code := range []string{"38;5;42", "38;5;245"} {
		if !strings.Contains(out, code) {
			t.Errorf("missing color %s", code)
		}
	}
}
