package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// Container is one row of `docker ps`.
type Container struct {
	ID       string `json:"ID"`
	Names    string `json:"Names"`
	Image    string `json:"Image"`
	State    string `json:"State"`
	Status   string `json:"Status"`
	Ports    string `json:"Ports"`
	Networks string `json:"Networks"`
	Labels   string `json:"Labels"`
}

var composeProject = regexp.MustCompile(`(?:^|,)com\.docker\.compose\.project=([^,]+)`)

// Project is the compose project the container belongs to, if any.
func (c Container) Project() string {
	if m := composeProject.FindStringSubmatch(c.Labels); m != nil {
		return m[1]
	}
	return ""
}

func (c Container) NetworkList() []string {
	if c.Networks == "" {
		return nil
	}
	return strings.Split(c.Networks, ",")
}

// We shell out to the docker CLI: works with any context (Docker Desktop,
// OrbStack, Colima, remote) and keeps the binary small.
func listContainers(all bool) ([]Container, error) {
	args := []string{"ps", "--format", "{{json .}}"}
	if all {
		args = append(args, "-a")
	}
	out, err := run(args...)
	if err != nil {
		return nil, err
	}
	var cs []Container
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var c Container
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, sc.Err()
}

func run(args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("docker", args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("docker %s: %s", args[0], msg)
	}
	return out, nil
}
