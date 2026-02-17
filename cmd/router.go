package cmd

import "fmt"

func Route(args []string) {

	switch args[1] {

	case "help":
		Help()

	case "cpu":
		handleCPU(args)

	case "memory":
		handleMemory(args)

	case "system":
		handleSystem(args)

	case "monitor":
		handleMonitor(args)

	default:
		fmt.Printf("Unknown command\n")
		Help()
	}
}