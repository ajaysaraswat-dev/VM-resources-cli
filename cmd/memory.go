package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ajaysaraswat/cli/internal/metrics"
)

func handleMemory(args []string) {

	if len(args) < 3 {
		fmt.Println("Missing memory subcommand")
		return
	}

	switch args[2] {

	case "usage":
		stats, err := metrics.GetMemoryStats()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("Memory Usage: %.2f%%\n", stats.UsagePct)

	case "info":
		info, err := metrics.GetMemoryInfo()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(info)

	case "realtime":
		interval := 1
		if len(args) > 3 {
			val, _ := strconv.Atoi(args[3])
			if val > 0 {
				interval = val
			}
		}

		for {
			stats, err := metrics.GetMemoryStats()
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			fmt.Printf("\rMemory Usage: %.2f%%", stats.UsagePct)
			time.Sleep(time.Duration(interval) * time.Second)
		}

	default:
		fmt.Println("Invalid memory command")
	}
}