package main

import (
	"os"

	"github.com/ajaysaraswat/cli/cmd"
)

func main() {
	if len(os.Args) < 2 {
		cmd.Help()
		return
	}

	cmd.Route(os.Args)
}