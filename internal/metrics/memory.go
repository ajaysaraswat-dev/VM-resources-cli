package metrics

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

type MemoryStats struct {
	TotalKB     float64
	AvailableKB float64
	UsedKB      float64
	UsagePct    float64
}

func GetMemoryStats() (MemoryStats, error) {

	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryStats{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var total, available float64

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "MemTotal") {
			fields := strings.Fields(line)
			total, _ = strconv.ParseFloat(fields[1], 64)
		}

		if strings.HasPrefix(line, "MemAvailable") {
			fields := strings.Fields(line)
			available, _ = strconv.ParseFloat(fields[1], 64)
		}
	}

	if total == 0 {
		return MemoryStats{}, errors.New("cannot read memory info")
	}

	used := total - available
	usage := (used / total) * 100

	return MemoryStats{
		TotalKB:     total,
		AvailableKB: available,
		UsedKB:      used,
		UsagePct:    usage,
	}, nil
}

func GetMemoryInfo() (string, error) {
	data, err := os.ReadFile("/proc/meminfo")
	return string(data), err
}