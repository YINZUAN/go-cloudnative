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

func main() {
	data, err := os.ReadFile("sample.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	counts := wordCount(string(data))
	fmt.Println(counts)

}
