package cmd

import (
	"fmt"

	"github.com/ajaysaraswat/cli/internal/metrics"
)

func handleSystem(args []string) {

	if len(args) < 3 {
		fmt.Println("Missing system subcommand")
		return
	}

	switch args[2] {

	case "load":
		load, err := metrics.GetLoadAverage()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println("Load:", load)

	case "uptime":
		up, err := metrics.GetUptime()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println("Uptime:", up)

	case "hostname":
		name, err := metrics.GetHostname()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println("Hostname:", name)

	default:
		fmt.Println("Invalid system command")
	}
}