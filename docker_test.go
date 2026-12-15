package main

import "testing"

func TestListContainers(t *testing.T) {
	if _, err := run("version"); err != nil {
		t.Skip("docker not available")
	}
	if _, err := listContainers(true); err != nil {
		t.Fatal(err)
	}
}
