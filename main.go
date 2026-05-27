package main

import (
	"os"

	"github.com/jovenxyz/go-agent-workspace/internal/cmd"
)

func main() {
	os.Exit(cmd.Run(os.Args[1:]))
}
