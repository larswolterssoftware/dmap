package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("245"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Background(lipgloss.Color("57"))

	stateColors = map[string]lipgloss.Color{
		"running":    "42",  // green
		"restarting": "214", // orange
		"paused":     "220", // yellow
		"created":    "39",  // blue
		"exited":     "245", // gray
		"dead":       "196", // red
		"removing":   "245", // gray
	}
)

type column struct {
	title string
	width int
}

const portsWidth = 18

func columns(w int) []column {
	rest := w - 12 - 12 - portsWidth - 22 - 7*2 // fixed widths + cell padding
	if rest < 30 {
		rest = 30
	}
	return []column{
		{"ID", 12},
		{"NAME", rest / 3},
		{"IMAGE", rest / 3},
		{"STATE", 12},
		{"PORTS", portsWidth},
		{"NETWORK", rest - 2*(rest/3)},
		{"STATUS", 22},
	}
}

func cell(s lipgloss.Style, text string, width int) string {
	return s.Width(width).MaxWidth(width).Inline(true).Render(truncate(text, width)) + s.Render("  ")
}

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	if w <= 1 {
		return string(r[:w])
	}
	return string(r[:w-1]) + "…"
}

// renderTable draws the rows visible in [offset, offset+height).
func renderTable(cs []Container, cols []column, cursor, offset, height int) string {
	var b strings.Builder
	for _, c := range cols {
		b.WriteString(cell(headerStyle, c.title, c.width))
	}
	b.WriteString("\n")

	end := min(offset+height, len(cs))
	for i := offset; i < end; i++ {
		c := cs[i]
		base := lipgloss.NewStyle()
		if i == cursor {
			base = selectedStyle
		}
		state := base.Bold(true)
		if color, ok := stateColors[c.State]; ok {
			state = state.Foreground(color)
		}
		b.WriteString(cell(base, c.ID, cols[0].width))
		b.WriteString(cell(base, c.Names, cols[1].width))
		b.WriteString(cell(base, c.Image, cols[2].width))
		b.WriteString(cell(state, "● "+c.State, cols[3].width))
		b.WriteString(cell(base, publishedPorts(c.Ports), cols[4].width))
		b.WriteString(cell(base, strings.ReplaceAll(c.Networks, ",", " "), cols[5].width))
		b.WriteString(cell(base, c.Status, cols[6].width))
		b.WriteString("\n")
	}
	if len(cs) == 0 {
		b.WriteString(helpStyle.Render("no containers") + "\n")
	}
	return b.String()
}
