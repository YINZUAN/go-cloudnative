package main

import (
	"errors"
	"fmt"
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
	level, message, err := parseLog("info: serve started")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(level, message)
	}

	level, message, err = parseLog("ERROR: disk full: /dev/sda")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(level, message)
	}

	level, message, err = parseLog("debug: hello")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(level, message)
	}

}
