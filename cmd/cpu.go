package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ajaysaraswat/cli/internal/metrics"
)

func handleCPU(args []string) {

	if len(args) < 3 {
		fmt.Println("Missing cpu subcommand")
		return
	}

	switch args[2] {

	case "usage":
		usage, err := metrics.GetCPUUsage(1 * time.Second)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("CPU Usage: %.2f%%\n", usage)

	case "info":
		info, err := metrics.GetCPUInfo()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(info)

	case "cores":
		fmt.Println("CPU Cores:", metrics.GetCPUCores())

	case "realtime":
		interval := 1
		if len(args) > 3 {
			val, _ := strconv.Atoi(args[3])
			if val > 0 {
				interval = val
			}
		}

		for {
			usage, err := metrics.GetCPUUsage(time.Duration(interval) * time.Second)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			fmt.Printf("\rCPU Usage: %.2f%%", usage)
		}

	default:
		fmt.Println("Invalid cpu command")
	}
}