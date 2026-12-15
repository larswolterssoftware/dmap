package main

import (
	"strings"
	"testing"
)

func TestContainerURLs(t *testing.T) {
	mailpit := Container{Ports: "0.0.0.0:1025->1025/tcp, [::]:1025->1025/tcp, 0.0.0.0:8025->8025/tcp, [::]:8025->8025/tcp"}
	got := containerURLs(mailpit)
	want := []string{"http://localhost:8025"} // 1025 is smtp
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("mailpit: got %v, want %v", got, want)
	}

	mixed := Container{Ports: "0.0.0.0:5353->53/udp, 0.0.0.0:8443->443/tcp, 6379/tcp"}
	got = containerURLs(mixed)
	if len(got) != 1 || got[0] != "https://localhost:8443" {
		t.Errorf("mixed: got %v", got)
	}
}
