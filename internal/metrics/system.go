package metrics

import (
	"os"
	"strings"
)

func GetLoadAverage() (string, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "", err
	}

	fields := strings.Fields(string(data))
	return "1min: " + fields[0] +
		" 5min: " + fields[1] +
		" 15min: " + fields[2], nil
}

func GetUptime() (string, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "", err
	}

	fields := strings.Fields(string(data))
	return fields[0] + " seconds", nil
}

func GetHostname() (string, error) {
	return os.Hostname()
}