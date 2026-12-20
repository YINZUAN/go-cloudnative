package main

import (
	"fmt"
	"os"
	"strings"
)

func wordCount(s string) map[string]int {
	m := make(map[string]int)
	for _, w := range strings.Fields(s) {
		m[w]++

	}
	return m
}
func countFile(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return wordCount(string(data)), nil
}

func main() {
	counts, err := countFile("sample.txt")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(counts)
	}

	counts, err = countFile("missing.txt")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(counts)
	}
}
