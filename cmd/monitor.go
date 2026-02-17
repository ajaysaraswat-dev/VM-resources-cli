package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ajaysaraswat/cli/internal/metrics"
)

func handleMonitor(args []string) {

	if len(args) < 3 {
		fmt.Println("Missing monitor subcommand")
		return
	}

	if args[2] == "all" {

		interval := 1
		if len(args) > 3 {
			val, _ := strconv.Atoi(args[3])
			if val > 0 {
				interval = val
			}
		}

		for {
			cpu, err := metrics.GetCPUUsage(time.Duration(interval) * time.Second)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			mem, err := metrics.GetMemoryStats()
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Printf("\rCPU: %.2f%% | Memory: %.2f%%   ", cpu, mem.UsagePct)
		}
	}
}