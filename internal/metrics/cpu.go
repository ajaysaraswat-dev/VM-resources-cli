package metrics

import (
	"bufio"
	"errors"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func readCPU() (float64, float64, error) {

	file, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return 0, 0, errors.New("cannot read cpu stat")
	}

	fields := strings.Fields(scanner.Text())

	var total float64
	for i := 1; i < len(fields); i++ {
		val, _ := strconv.ParseFloat(fields[i], 64)
		total += val
	}

	idle, _ := strconv.ParseFloat(fields[4], 64)

	return idle, total, nil
}

func GetCPUUsage(interval time.Duration) (float64, error) {

	idle1, total1, err := readCPU()
	if err != nil {
		return 0, err
	}

	time.Sleep(interval)

	idle2, total2, err := readCPU()
	if err != nil {
		return 0, err
	}

	idleDelta := idle2 - idle1
	totalDelta := total2 - total1

	if totalDelta == 0 {
		return 0, errors.New("invalid cpu delta")
	}

	return (1 - idleDelta/totalDelta) * 100, nil
}

func GetCPUCores() int {
	return runtime.NumCPU()
}

func GetCPUInfo() (string, error) {
	data, err := os.ReadFile("/proc/cpuinfo")
	return string(data), err
}