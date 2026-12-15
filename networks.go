package main

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// netAddr is where one container sits on one network, as docker inspect
// reports it.
type netAddr struct {
	IPAddress   string
	IPPrefixLen int
	Gateway     string
}

// IP returns "172.19.0.2/16", or "" when the container has no IPv4 address
// on this network.
func (a netAddr) IP() string {
	if a.IPAddress == "" {
		return ""
	}
	if a.IPPrefixLen > 0 {
		return fmt.Sprintf("%s/%d", a.IPAddress, a.IPPrefixLen)
	}
	return a.IPAddress
}

// netInfoMsg carries every container's address per network plus each
// network's subnet.
type netInfoMsg struct {
	addrs   map[string]map[string]netAddr // container name -> network -> address
	subnets map[string]string             // network name -> IPv4 subnet
}

// containerAddrs reads all containers' per-network addresses in a single
// docker inspect call. Keys are container names, without the leading slash.
func containerAddrs(ids []string) (map[string]map[string]netAddr, error) {
	out, err := run(append([]string{"inspect", "--format",
		"{{.Name}} {{json .NetworkSettings.Networks}}"}, ids...)...)
	if err != nil {
		return nil, err
	}
	res := map[string]map[string]netAddr{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		name, raw, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		var m map[string]netAddr
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			continue // e.g. "null" for a container with no networks
		}
		res[strings.TrimPrefix(name, "/")] = m
	}
	return res, nil
}

// networkSubnets returns each network's IPv4 subnet from docker's IPAM config
// ("172.19.0.0/16"), falling back to a non-IPv4 subnet when there is no IPv4
// one.
func networkSubnets() (map[string]string, error) {
	ids, err := run("network", "ls", "-q")
	if err != nil {
		return nil, err
	}
	list := strings.Fields(string(ids))
	if len(list) == 0 {
		return map[string]string{}, nil
	}
	args := append([]string{"network", "inspect", "--format",
		"{{.Name}}|{{range .IPAM.Config}}{{.Subnet}} {{end}}"}, list...)
	out, err := run(args...)
	if err != nil {
		return nil, err
	}
	res := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		name, raw, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		subnets := strings.Fields(raw)
		for _, s := range subnets {
			if strings.Contains(s, ".") { // prefer IPv4
				res[name] = s
				break
			}
		}
		if _, found := res[name]; !found && len(subnets) > 0 {
			res[name] = subnets[0]
		}
	}
	return res, nil
}

// networkIP is the container's address on a network, or "" when unknown.
func networkIP(addrs map[string]map[string]netAddr, container, network string) string {
	if m, ok := addrs[container]; ok {
		return m[network].IP()
	}
	return ""
}

// fetchNetInfo refreshes addresses and subnets for the given containers.
func fetchNetInfo(ids []string) tea.Cmd {
	return func() tea.Msg {
		addrs, err := containerAddrs(ids)
		if err != nil {
			return errMsg(err)
		}
		subnets, err := networkSubnets()
		if err != nil {
			return errMsg(err)
		}
		return netInfoMsg{addrs: addrs, subnets: subnets}
	}
}
