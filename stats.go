package main

import (
	"encoding/json"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// stats is one `docker stats --no-stream` sample. Docker formats every value
// as a string ("0.12%", "273.1MiB / 7.748GiB"), so they stay as-is.
type stats struct {
	CPUPerc  string `json:"CPUPerc"`
	MemUsage string `json:"MemUsage"`
	MemPerc  string `json:"MemPerc"`
	NetIO    string `json:"NetIO"`
	BlockIO  string `json:"BlockIO"`
	PIDs     string `json:"PIDs"`
}

type statsMsg struct {
	id    string
	stats stats
	err   error
}

// containerStats reads one usage sample for a container. `docker stats` takes
// about a second even with --no-stream, so callers run it off the UI goroutine.
func containerStats(id string) (stats, error) {
	out, err := run("stats", "--no-stream", "--format", "{{json .}}", id)
	if err != nil {
		return stats{}, err
	}
	var s stats
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &s); err != nil {
		return stats{}, err
	}
	return s, nil
}

func fetchStats(id string) tea.Cmd {
	return func() tea.Msg {
		s, err := containerStats(id)
		return statsMsg{id: id, stats: s, err: err}
	}
}
