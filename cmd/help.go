package cmd

import "fmt"

func Help() {

	fmt.Println("VM Monitor CLI")
	fmt.Printf("================\n")

	fmt.Printf("Available Commands:\n")

	fmt.Printf("cpu usage")
	fmt.Printf("cpu info")
	fmt.Printf("cpu cores")
	fmt.Printf("cpu realtime [interval]\n")

	fmt.Println("memory usage")
	fmt.Println("memory info")
	fmt.Printf("memory realtime [interval]\n")

	fmt.Println("system load")
	fmt.Println("system uptime")
	fmt.Printf("system hostname\n")

	fmt.Printf("monitor all [interval]\n")
}