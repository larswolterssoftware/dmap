package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestRenderDetail(t *testing.T) {
	c := Container{
		ID:       "3f2a1b9c8d7e6f5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d9e8f7a6b5c4d3e2f1a",
		Names:    "shop-web-1",
		Image:    "nginx:1.27",
		State:    "running",
		Status:   "Up 2 hours",
		Networks: "shop_default,proxy",
		Ports:    "0.0.0.0:8080->80/tcp, [::]:8080->80/tcp, 0.0.0.0:8123->8123/tcp, 0.0.0.0:9000->9000/tcp, 5432/tcp",
		Labels:   "com.docker.compose.project=shop,com.docker.compose.service=web",
	}
	out := renderDetail(c, nil, "", nil, 100)
	for _, want := range []string{
		c.ID,
		"shop-web-1", "nginx:1.27", "running", "Up 2 hours", "shop",
		"8080 → 80/tcp", "8123 → 8123/tcp", "9000 → 9000/tcp",
		"5432/tcp (exposed)",
		"shop_default", "proxy",
		"com.docker.compose.project=shop",
		"com.docker.compose.service=web",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("detail missing %q:\n%s", want, out)
		}
	}
	// IPv4/IPv6 duplicates of the same published port collapse to one line.
	if n := strings.Count(out, "8080 → 80/tcp"); n != 1 {
		t.Errorf("8080 → 80/tcp listed %d times, want 1", n)
	}
	// Nothing runs past the terminal width, even with long labels.
	for _, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 100 {
			t.Errorf("line %d wide (want <= 100): %q", w, line)
		}
	}
}

func TestRenderDetailStats(t *testing.T) {
	c := Container{ID: "abc", Names: "web", State: "running", Status: "Up 2m"}
	st := &stats{
		CPUPerc: "0.12%", MemUsage: "273.1MiB / 7.748GiB", MemPerc: "3.44%",
		NetIO: "7.93MB / 4.59MB", BlockIO: "88.3MB / 10.2MB", PIDs: "35",
	}
	out := renderDetail(c, st, "", nil, 100)
	for _, want := range []string{
		"STATS", "0.12%", "273.1MiB / 7.748GiB (3.44%)",
		"7.93MB / 4.59MB", "88.3MB / 10.2MB", "35",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stats missing %q:\n%s", want, out)
		}
	}

	// Before the first sample arrives.
	if out := renderDetail(c, nil, "", nil, 100); !strings.Contains(out, "collecting") {
		t.Errorf("want collecting… placeholder:\n%s", out)
	}
	// Stats command failed.
	if out := renderDetail(c, nil, "docker stats: container is not running", nil, 100); !strings.Contains(out, "docker stats:") {
		t.Errorf("want stats error shown:\n%s", out)
	}
	// Stopped containers have no live usage.
	stopped := Container{ID: "x", Names: "old", State: "exited"}
	if out := renderDetail(stopped, st, "", nil, 100); !strings.Contains(out, "not running") {
		t.Errorf("want not running placeholder:\n%s", out)
	}
}

func TestRenderDetailWrapNarrow(t *testing.T) {
	c := Container{Labels: strings.Repeat("com.example.key=value", 4)}
	out := renderDetail(c, nil, "", nil, 40)
	for _, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 40 {
			t.Errorf("line wide (want <= 40): %q", line)
		}
	}
	if !strings.Contains(out, "com.example.key=value") {
		t.Error("long label was dropped instead of wrapped")
	}
}

func TestDetailKeyOpensAndCloses(t *testing.T) {
	var m tea.Model = newModel()
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	m, _ = m.Update(containersMsg{{
		ID: "abc", Names: "web", Image: "nginx", State: "running", Status: "Up 2m",
		Ports: "0.0.0.0:8080->80/tcp, 0.0.0.0:3001->3000/tcp", Networks: "app_default",
	}})

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})
	if cmd == nil {
		t.Error("opening a running container should start a stats fetch")
	}
	if !strings.Contains(m.View(), "inspect: web") {
		t.Fatalf("inspect view did not open:\n%s", m.View())
	}
	// The port the table cuts off is shown in full here.
	if !strings.Contains(m.View(), "3001 → 3000/tcp") {
		t.Errorf("port missing from inspect view:\n%s", m.View())
	}
	if !strings.Contains(m.View(), "collecting") {
		t.Errorf("no stats placeholder before the first sample:\n%s", m.View())
	}

	m, _ = m.Update(statsMsg{id: "abc", stats: stats{
		CPUPerc: "0.12%", MemUsage: "1MiB / 2GiB", MemPerc: "0.1%", PIDs: "7",
	}})
	if !strings.Contains(m.View(), "0.12%") {
		t.Errorf("stats not shown:\n%s", m.View())
	}
	// A sample for another container is ignored.
	m, _ = m.Update(statsMsg{id: "other", stats: stats{CPUPerc: "99.0%"}})
	if strings.Contains(m.View(), "99.0%") {
		t.Error("stats for another container leaked into the view")
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if strings.Contains(m.View(), "inspect:") {
		t.Error("q did not close the inspect view")
	}
	if !strings.Contains(m.View(), "containers") {
		t.Error("not back on the container list")
	}
}

func TestRenderDetailNetworkIPs(t *testing.T) {
	c := Container{Names: "web", State: "running", Networks: "shop_default,proxy"}
	addrs := map[string]netAddr{
		"shop_default": {IPAddress: "172.19.0.2", IPPrefixLen: 16, Gateway: "172.19.0.1"},
		"proxy":        {IPAddress: "172.20.0.3", IPPrefixLen: 16},
	}
	out := renderDetail(c, nil, "", addrs, 100)
	for _, want := range []string{
		"shop_default  172.19.0.2/16  gw 172.19.0.1",
		"proxy  172.20.0.3/16",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("detail missing %q:\n%s", want, out)
		}
	}
}
