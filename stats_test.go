package main

import "testing"

func TestContainerStats(t *testing.T) {
	cs, err := listContainers(false)
	if err != nil || len(cs) == 0 {
		t.Skip("no running container")
	}
	s, err := containerStats(cs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if s.CPUPerc == "" || s.MemUsage == "" {
		t.Errorf("empty sample: %+v", s)
	}
}
