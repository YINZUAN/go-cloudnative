package main

import (
	"errors"
	"strings"
)

func add(a, b int) int {
	return a + b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func countLevels(levels []string) map[string]int {
	counts := make(map[string]int)
	for _, level := range levels {
		counts[level]++
	}
	return counts
}

func concatPlus(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "go"
	}
	return s
}

func concatBuilder(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("go")
	}
	return b.String()
}

func main() {

}
