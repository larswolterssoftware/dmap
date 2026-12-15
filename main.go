// Command dmap is a dead-simple terminal UI for Docker: one screen listing
// containers, their networks and published ports, with start/stop, logs,
// shell, remove and open-in-browser on single keys.
//
// It shells out to the docker CLI instead of using the Docker SDK, so it works
// with any context (Docker Desktop, OrbStack, Colima, remote) and keeps the
// binary small.
package main

import (
	"fmt"
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if _, err := exec.LookPath("docker"); err != nil {
		fmt.Fprintln(os.Stderr, "dmap: docker CLI not found in PATH")
		os.Exit(1)
	}
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
