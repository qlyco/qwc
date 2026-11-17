package main

import (
	"fmt"
	"os"

	"github.com/qlyco/qwc/internal/cli"
	"github.com/qlyco/qwc/internal/resources"
)

var Version = resources.VersionDefault

func main() {
	err := cli.Run(os.Args[1:], Version, &HelloPlugin{})

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
