package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const minBoxWidth = 44

var (
	borderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	netStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(accentColor))
	portStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

// mapView shows the machine's setup: one box per network, its containers
// inside, published host ports on the right.
type mapView struct {
	vp      viewport.Model
	cs      []Container
	subnets map[string]string
	addrs   map[string]map[string]netAddr
}

func newMapView(cs []Container, width, height int) *mapView {
	mv := &mapView{vp: viewport.New(width, height)}
	mv.set(cs)
	return mv
}

func (mv *mapView) set(cs []Container) {
	mv.cs = cs
	mv.vp.SetContent(renderMap(cs, mv.vp.Width, mv.subnets, mv.addrs))
}

// setNetInfo records network subnets and container addresses, then redraws.
func (mv *mapView) setNetInfo(subnets map[string]string, addrs map[string]map[string]netAddr) {
	mv.subnets, mv.addrs = subnets, addrs
	mv.set(mv.cs)
}

func (mv *mapView) resize(cs []Container, width, height int) {
	mv.vp.Width, mv.vp.Height = width, height
	mv.set(cs)
}

// update handles keys; it returns true when the user wants to go back.
func (mv *mapView) update(msg tea.KeyMsg) (back bool, cmd tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "m":
		return true, nil
	}
	mv.vp, cmd = mv.vp.Update(msg)
	return false, cmd
}

func (mv *mapView) View() string {
	header := titleStyle.Render("map") + helpStyle.Render("  networks and their containers")
	help := helpStyle.Render("↑/↓ scroll • q back")
	return header + "\n\n" + mv.vp.View() + "\n" + help
}

func renderMap(cs []Container, width int, subnets map[string]string, addrs map[string]map[string]netAddr) string {
	var b strings.Builder

	// Host line: every port reachable from this machine.
	var ports []string
	seen := map[string]bool{}
	for _, c := range cs {
		for _, p := range parsePorts(c.Ports) {
			if !seen[p.host] {
				seen[p.host] = true
				ports = append(ports, ":"+p.host)
			}
		}
	}
	b.WriteString(netStyle.Render("HOST") + "  ")
	if len(ports) == 0 {
		b.WriteString(helpStyle.Render("no published ports"))
	} else {
		b.WriteString(portStyle.Render(strings.Join(ports, " ")))
	}
	b.WriteString("\n\n")

	if len(cs) == 0 {
		b.WriteString(helpStyle.Render("no containers"))
		return b.String()
	}

	// Group containers by network.
	groups := map[string][]Container{}
	for _, c := range cs {
		nets := c.NetworkList()
		if len(nets) == 0 {
			nets = []string{"(no network)"}
		}
		for _, n := range nets {
			groups[n] = append(groups[n], c)
		}
	}
	names := make([]string, 0, len(groups))
	for n := range groups {
		names = append(names, n)
	}
	sort.Strings(names)

	// Lay boxes out in a grid that fits the terminal.
	cols := max(1, (width+1)/(minBoxWidth+1))
	boxW := max(minBoxWidth, (width-(cols-1))/cols)
	var boxes []string
	for _, n := range names {
		boxes = append(boxes, renderBox(n, groups[n], boxW, subnets[n], addrs))
	}
	for i := 0; i < len(boxes); i += cols {
		row := boxes[i:min(i+cols, len(boxes))]
		parts := make([]string, 0, 2*len(row))
		for j, box := range row {
			if j > 0 {
				parts = append(parts, " ")
			}
			parts = append(parts, box)
		}
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, parts...) + "\n")
	}

	b.WriteString("\n" + helpStyle.Render("● running  ○ stopped  ⇄ on more than one network  host → container port"))
	return b.String()
}

func renderBox(network string, cs []Container, width int, subnet string, addrs map[string]map[string]netAddr) string {
	sort.Slice(cs, func(i, j int) bool { return cs[i].Names < cs[j].Names })
	inner := width - 4 // "│ " and " │"

	title := network
	if subnet != "" {
		title += "  " + subnet
	}
	title = ansi.Truncate(title, width-6, "…")
	fill := width - 5 - lipgloss.Width(title)
	var b strings.Builder
	b.WriteString(borderStyle.Render("╭─ ") + netStyle.Render(title) + borderStyle.Render(" "+strings.Repeat("─", fill)+"╮") + "\n")

	for _, c := range cs {
		left := mapName(c, network)
		if ip := networkIP(addrs, c.Names, network); ip != "" {
			left += "  " + helpStyle.Render(ip)
		}
		right := ""
		switch p := publishedPorts(c.Ports); {
		case c.State != "running":
			right = helpStyle.Render(c.State)
		case p != "":
			right = portStyle.Render(p)
		default:
			right = helpStyle.Render("internal")
		}
		right = ansi.Truncate(right, inner/2, "…")
		left = ansi.Truncate(left, inner-lipgloss.Width(right)-1, "…")
		gap := inner - lipgloss.Width(left) - lipgloss.Width(right)
		b.WriteString(borderStyle.Render("│ ") + left + strings.Repeat(" ", max(1, gap)) + right + borderStyle.Render(" │") + "\n")
	}

	b.WriteString(borderStyle.Render("╰" + strings.Repeat("─", width-2) + "╯"))
	return b.String()
}

// mapName is the state dot plus the container name, without the compose
// project prefix when the box already says which project it is.
func mapName(c Container, network string) string {
	dot := "●"
	if c.State != "running" {
		dot = "○"
	}
	style := lipgloss.NewStyle()
	if color, ok := stateColors[c.State]; ok {
		style = style.Foreground(color)
	}

	name := c.Names
	if p := c.Project(); p != "" && strings.HasPrefix(network, p) {
		name = strings.TrimPrefix(name, p+"-")
	}
	if len(c.NetworkList()) > 1 {
		name += " ⇄"
	}
	return style.Render(dot) + " " + name
}

type portMap struct{ host, target string }

// parsePorts reads docker's "0.0.0.0:8080->80/tcp, [::]:8080->80/tcp, 5432/tcp":
// only ports reachable from the host, IPv4/IPv6 duplicates merged.
func parsePorts(raw string) []portMap {
	var out []portMap
	seen := map[portMap]bool{}
	for _, p := range strings.Split(raw, ", ") {
		host, target, ok := strings.Cut(p, "->")
		if !ok {
			continue // exposed only, not published
		}
		pm := portMap{host[strings.LastIndex(host, ":")+1:], strings.TrimSuffix(target, "/tcp")}
		if !seen[pm] {
			seen[pm] = true
			out = append(out, pm)
		}
	}
	return out
}

func publishedPorts(raw string) string {
	var out []string
	for _, p := range parsePorts(raw) {
		out = append(out, fmt.Sprintf("%s → %s", p.host, p.target))
	}
	return strings.Join(out, " ")
}
