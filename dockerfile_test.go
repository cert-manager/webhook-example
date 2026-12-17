package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDockerfileGoVersionMatchesGoMod(t *testing.T) {
	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	goDirective := regexp.MustCompile(`(?m)^go\s+(\S+)$`).FindSubmatch(goMod)
	if len(goDirective) != 2 {
		t.Fatal("go.mod must contain a Go version directive")
	}

	dockerfile, err := os.ReadFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	dockerVersion := regexp.MustCompile(`(?m)^ARG GO_VERSION=(\S+)$`).FindSubmatch(dockerfile)
	if len(dockerVersion) != 2 {
		t.Fatal("Dockerfile must declare a default GO_VERSION")
	}
	if got, want := string(dockerVersion[1]), string(goDirective[1]); got != want {
		t.Errorf("Dockerfile GO_VERSION = %q; go.mod requires %q", got, want)
	}
	if !strings.Contains(string(dockerfile), "FROM golang:${GO_VERSION}-alpine") {
		t.Error("Dockerfile build image must use the GO_VERSION argument")
	}
}
