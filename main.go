package main

import "github.com/domeepc/context-switch/cmd"

// Injected by GoReleaser at link time (e.g. -X main.version=v1.2.3).
var version = "dev"

func main() {
	cmd.SetVersion(version)
	cmd.Execute()
}
