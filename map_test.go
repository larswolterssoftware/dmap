package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestPublishedPorts(t *testing.T) {
	cases := map[string]string{
		"":         "",
		"5432/tcp": "",
		"0.0.0.0:8080->80/tcp, [::]:8080->80/tcp":    "8080 → 80",
		"0.0.0.0:5353->53/udp, 0.0.0.0:443->443/tcp": "5353 → 53/udp 443 → 443",
		"127.0.0.1:6379->6379/tcp, 9000/tcp":         "6379 → 6379",
	}
	for in, want := range cases {
		if got := publishedPorts(in); got != want {
			t.Errorf("publishedPorts(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderMap(t *testing.T) {
	cs := []Container{
		{Names: "shop-web-1", State: "running", Networks: "shop_default,proxy", Ports: "0.0.0.0:8080->80/tcp, [::]:8080->80/tcp",
			Labels: "com.docker.compose.depends_on=db:service_healthy:false,cache:x,com.docker.compose.project=shop"},
		{Names: "shop-db-1", State: "running", Networks: "shop_default", Ports: "5432/tcp",
			Labels: "com.docker.compose.project=shop"},
		{Names: "old", State: "exited"},
	}
	if got := cs[0].Project(); got != "shop" {
		t.Errorf("Project() = %q", got)
	}
	out := renderMap(cs, 100, nil, nil)
	for _, want := range []string{
		"HOST  :8080",
		"shop_default", "proxy", "(no network)",
		"web-1 ⇄", "8080 → 80", // prefix trimmed in its own project's network
		"db-1", "internal",
		"old", "exited",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("map missing %q:\n%s", want, out)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 100 {
			t.Errorf("line %d wide > 100: %q", w, line)
		}
	}
}

func TestRenderMapIPs(t *testing.T) {
	cs := []Container{
		{Names: "shop-web-1", State: "running", Networks: "shop_default", Ports: "0.0.0.0:8080->80/tcp"},
	}
	subnets := map[string]string{"shop_default": "172.19.0.0/16"}
	addrs := map[string]map[string]netAddr{
		"shop-web-1": {"shop_default": {IPAddress: "172.19.0.2", IPPrefixLen: 16, Gateway: "172.19.0.1"}},
	}
	out := renderMap(cs, 100, subnets, addrs)
	for _, want := range []string{"shop_default  172.19.0.0/16", "172.19.0.2/16"} {
		if !strings.Contains(out, want) {
			t.Errorf("map missing %q:\n%s", want, out)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 100 {
			t.Errorf("line %d wide > 100: %q", w, line)
		}
	}
}
