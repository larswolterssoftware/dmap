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

// version is stamped at release time with
// -ldflags "-X main.version=v0.2.0"; local builds report "dev".
var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version":
			fmt.Println("dmap " + version)
			return
		}
	}
	if _, err := exec.LookPath("docker"); err != nil {
		fmt.Fprintln(os.Stderr, "dmap: docker CLI not found in PATH")
		os.Exit(1)
	}
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
