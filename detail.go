package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// detailView shows everything known about one container. The table truncates
// its columns; this stacks a bordered panel per group instead, with every port
// mapping, network and label on its own line, wrapped rather than cut off.
type detailView struct {
	vp    viewport.Model
	c     Container
	st    *stats             // nil until the first sample arrives
	err   string             // last stats error, empty while healthy
	addrs map[string]netAddr // this container's address on each network
}

func newDetailView(c Container, width, height int) *detailView {
	dv := &detailView{vp: viewport.New(width, height), c: c}
	dv.set(c)
	return dv
}

func (dv *detailView) set(c Container) {
	dv.c = c
	dv.vp.SetContent(renderDetail(c, dv.st, dv.err, dv.addrs, dv.vp.Width))
}

// setNetInfo picks this container's addresses out of the per-container map and
// redraws.
func (dv *detailView) setNetInfo(all map[string]map[string]netAddr) {
	dv.addrs = all[dv.c.Names]
	dv.vp.SetContent(renderDetail(dv.c, dv.st, dv.err, dv.addrs, dv.vp.Width))
}

// setStats records a fresh usage sample (or the error that replaced it).
func (dv *detailView) setStats(s stats, err error) {
	if err != nil {
		dv.err = err.Error()
	} else {
		dv.st, dv.err = &s, ""
	}
	dv.vp.SetContent(renderDetail(dv.c, dv.st, dv.err, dv.addrs, dv.vp.Width))
}

func (dv *detailView) resize(width, height int) {
	dv.vp.Width, dv.vp.Height = width, height
	dv.set(dv.c)
}

// update handles keys; it returns true when the user wants to go back.
func (dv *detailView) update(msg tea.KeyMsg) (back bool, cmd tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "i":
		return true, nil
	}
	dv.vp, cmd = dv.vp.Update(msg)
	return false, cmd
}

func (dv *detailView) View() string {
	dot := lipgloss.NewStyle()
	if color, ok := stateColors[dv.c.State]; ok {
		dot = dot.Foreground(color)
	}
	header := titleStyle.Render("inspect: "+dv.c.Names) +
		"  " + dot.Render("● "+dv.c.State) +
		helpStyle.Render("  "+dv.c.Status)
	help := helpStyle.Render("↑/↓ scroll • q back")
	return header + "\n\n" + dv.vp.View() + "\n" + help
}

// detailPanelWidth keeps panels readable on wide terminals and the full width
// on narrow ones.
const detailPanelWidth = 100

// renderDetail stacks one bordered panel per group: the container's own
// fields, its live usage, its ports, its networks (with the container's IP on
// each) and its labels.
func renderDetail(c Container, st *stats, statsErr string, addrs map[string]netAddr, width int) string {
	w := max(20, min(width, detailPanelWidth))

	row := func(label, value string) string {
		return headerStyle.Render(fmt.Sprintf("%-10s", label)) + " " + value
	}

	// PROJECT only when the container belongs to a compose project.
	fields := []string{
		row("ID", c.ID),
		row("NAME", c.Names),
		row("IMAGE", c.Image),
		row("STATE", c.State),
		row("STATUS", c.Status),
	}
	if p := c.Project(); p != "" {
		fields = append(fields, row("PROJECT", p))
	}

	usage := statsLines(st)
	switch {
	case c.State != "running":
		usage = []string{helpStyle.Render("not running")}
	case statsErr != "":
		usage = []string{helpStyle.Render(statsErr)}
	case len(usage) == 0:
		usage = []string{helpStyle.Render("collecting…")}
	}

	panels := []string{
		panel("CONTAINER", fields, w),
		panel("STATS", usage, w),
		panel("PORTS", orNone(detailPorts(c.Ports)), w),
		panel("NETWORKS", orNone(detailNetworks(c, addrs)), w),
		panel("LABELS", orNone(splitLabels(c.Labels)), w),
	}
	return strings.Join(panels, "\n")
}

// detailNetworks lists each network the container is on with its address and
// gateway, when the container is running.
func detailNetworks(c Container, addrs map[string]netAddr) []string {
	nets := c.NetworkList()
	out := make([]string, 0, len(nets))
	for _, n := range nets {
		line := n
		if a, ok := addrs[n]; ok && a.IP() != "" {
			line = fmt.Sprintf("%s  %s", n, a.IP())
			if a.Gateway != "" {
				line += "  gw " + a.Gateway
			}
		}
		out = append(out, line)
	}
	return out
}

// splitLabels breaks docker's comma-joined Labels field into entries.
func splitLabels(raw string) []string {
	if raw == "" {
		return nil
	}
	var out []string
	for _, l := range strings.Split(raw, ",") {
		out = append(out, strings.TrimSpace(l))
	}
	return out
}

// orNone turns an empty list into a single dim "none" line.
func orNone(lines []string) []string {
	if len(lines) == 0 {
		return []string{helpStyle.Render("none")}
	}
	return lines
}

// panel draws lines inside a titled border, hard-wrapping anything wider than
// the inner width so long values and labels stay inside the frame.
func panel(title string, lines []string, width int) string {
	inner := width - 4 // "│ " and " │"
	var b strings.Builder

	head := " " + title + " "
	fill := max(0, width-3-lipgloss.Width(head))
	b.WriteString(borderStyle.Render("╭─") + netStyle.Render(head) +
		borderStyle.Render(strings.Repeat("─", fill)+"╮") + "\n")

	write := func(s string) {
		pad := max(0, inner-lipgloss.Width(s))
		b.WriteString(borderStyle.Render("│ ") + s + strings.Repeat(" ", pad) +
			borderStyle.Render(" │") + "\n")
	}
	const indent = "  "
	for _, l := range lines {
		if lipgloss.Width(l) <= inner {
			write(l)
			continue
		}
		// Hanging indent so a wrapped value still reads as one entry.
		parts := strings.Split(ansi.Hardwrap(l, inner-len(indent), false), "\n")
		for i, part := range parts {
			if i > 0 {
				part = indent + part
			}
			write(part)
		}
	}

	b.WriteString(borderStyle.Render("╰" + strings.Repeat("─", width-2) + "╯"))
	return b.String()
}

// statsLines formats one usage sample, or nothing when there is none to show.
func statsLines(st *stats) []string {
	if st == nil {
		return nil
	}
	row := func(label, value string) string {
		return headerStyle.Render(fmt.Sprintf("%-10s", label)) + " " + value
	}
	return []string{
		row("CPU", st.CPUPerc),
		row("MEMORY", st.MemUsage+" ("+st.MemPerc+")"),
		row("NET I/O", st.NetIO),
		row("BLOCK I/O", st.BlockIO),
		row("PIDS", st.PIDs),
	}
}

// detailPorts expands docker's Ports field into one line per mapping: published
// ones as "host → container/proto" (IPv4/IPv6 duplicates merged), exposed-only
// ones as "container/proto (exposed)" — parsePorts drops those.
func detailPorts(raw string) []string {
	if raw == "" {
		return nil
	}
	var out, exposed []string
	seen := map[string]bool{}
	for _, p := range strings.Split(raw, ", ") {
		host, target, ok := strings.Cut(p, "->")
		if !ok {
			exposed = append(exposed, p+" (exposed)")
			continue
		}
		line := fmt.Sprintf("%s → %s", host[strings.LastIndex(host, ":")+1:], target)
		if !seen[line] {
			seen[line] = true
			out = append(out, line)
		}
	}
	return append(out, exposed...)
}
