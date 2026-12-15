package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// accentColor is the accent for titles and panel headings: indigo, the same
// hue as the selected row's background (57), lifted a shade so bold text stays
// readable on a dark terminal.
const accentColor = "99"

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(accentColor))
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
)

func (m model) logHeight() int { return max(1, m.winHeight-3) }

// headerHeight is the title line plus a blank line.
const headerHeight = 2

var helpKeys = []struct{ key, label string }{
	{"↑/↓", "move"}, {"s", "start/stop"}, {"r", "restart"}, {"i", "inspect"},
	{"l", "logs"}, {"e", "shell"}, {"o", "open"}, {"d", "remove"},
	{"m", "map"}, {"a", "all/running"}, {"q", "quit"},
}

// helpLine joins the key hints, stepping down from full bullets to tighter
// spacing to keys only as the terminal narrows, so the footer never wraps.
func helpLine(width int) string {
	var full, short, keys []string
	for _, k := range helpKeys {
		full = append(full, k.key+" "+k.label)
		short = append(short, k.key+" "+strings.SplitN(k.label, "/", 2)[0])
		keys = append(keys, k.key)
	}
	for _, line := range []string{
		strings.Join(full, " • "),
		strings.Join(short, " "),
		strings.Join(keys, " "),
	} {
		if lipgloss.Width(line) <= width {
			return helpStyle.Render(line)
		}
	}
	return helpStyle.Render(ansi.Truncate(strings.Join(keys, " "), max(1, width), "…"))
}

func (m model) View() string {
	if m.logs != nil {
		return m.logs.View()
	}
	if m.netmap != nil {
		return m.netmap.View()
	}
	if m.detail != nil {
		return m.detail.View()
	}
	var b strings.Builder
	scope := "running"
	if m.showAll {
		scope = "all"
	}
	info := helpStyle.Render(fmt.Sprintf("%d containers (%s)", len(m.containers), scope))
	b.WriteString(titleStyle.Render("dmap") + "  " + helpStyle.Render(version) + "  " + info + "\n\n")
	b.WriteString(renderTable(m.containers, columns(m.width), m.cursor, m.offset, m.height))

	// Keep status and help on the last two lines of the window.
	if pad := m.winHeight - 2 - strings.Count(b.String(), "\n"); pad > 0 {
		b.WriteString(strings.Repeat("\n", pad))
	} else {
		b.WriteString("\n")
	}

	switch {
	case m.pick != nil:
		var opts []string
		for i, u := range m.pick {
			opts = append(opts, fmt.Sprintf("[%d] %s", i+1, strings.TrimPrefix(u, "http://")))
		}
		b.WriteString(okStyle.Render("Open " + strings.Join(opts, "  ") + "  (enter = 1, esc = cancel)"))
	case m.confirm != nil:
		b.WriteString(errStyle.Render(m.confirm.prompt))
	case m.err != nil:
		b.WriteString(errStyle.Render(m.err.Error()))
	case m.status != "":
		b.WriteString(okStyle.Render(m.status))
	}
	b.WriteString("\n" + helpLine(m.width))
	return b.String()
}
