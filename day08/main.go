package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func parseLog(line string) (level, message string, err error) {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return "", "", errors.New("bad log line")
	}
	level = strings.ToUpper(strings.TrimSpace(parts[0]))
	message = strings.TrimSpace(parts[1])
	if level != "INFO" && level != "WARN" && level != "ERROR" {
		return "", "", errors.New("unknown level")
	}
	return level, message, nil
}

func main() {
	data, err := os.ReadFile("sample.log")
	if err != nil {
		fmt.Println(err)
		return
	}
	lines := strings.Split(string(data), "\n")
	counts := make(map[string]int)
	bad := 0

	var errMsgs []string
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		level, message, err := parseLog(line)
		if err != nil {
			bad++
		} else {
			counts[level]++
			if level == "ERROR" {
				errMsgs = append(errMsgs, message)
			}
		}
	}
	total := counts["INFO"] + counts["WARN"] + counts["ERROR"] + bad
	fmt.Printf("total: %d\n", total)
	fmt.Printf("INFO: %d\n", counts["INFO"])
	fmt.Printf("WARN: %d\n", counts["WARN"])
	fmt.Printf("ERROR: %d\n", counts["ERROR"])
	fmt.Printf("bad: %d\n", bad)
	for _, msg := range errMsgs {
		fmt.Println(msg)
	}
}
