package main

import (
	"strings"
	"testing"
)

func TestContainerAddrs(t *testing.T) {
	cs, err := listContainers(false)
	if err != nil || len(cs) == 0 {
		t.Skip("no running container")
	}
	addrs, err := containerAddrs([]string{cs[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	a, ok := addrs[cs[0].Names]
	if !ok {
		t.Fatalf("no addresses for %q in %v", cs[0].Names, addrs)
	}
	found := false
	for _, na := range a {
		if na.IP() != "" {
			found = true
		}
	}
	if !found {
		t.Errorf("no IP for %q: %+v", cs[0].Names, a)
	}
}

func TestNetworkSubnets(t *testing.T) {
	if _, err := run("version"); err != nil {
		t.Skip("docker not available")
	}
	subs, err := networkSubnets()
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) == 0 {
		t.Skip("no networks")
	}
	for name, sub := range subs {
		if sub != "" && !strings.Contains(sub, "/") {
			t.Errorf("%s: subnet %q looks wrong", name, sub)
		}
	}
}
