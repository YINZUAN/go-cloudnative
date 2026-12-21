package main

import (
	"fmt"
	"strconv"
	"strings"
)

// strconv.Atio与error
func parseAge(s string) (int, error) {
	return strconv.Atoi(s)
}

// 泛型函数
func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// 泛型+comparable
func Contains[T comparable](s []T, target T) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	//strings加工流水线
	s := " Go,Kubernetes,Go "
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	parts := strings.Split(s, ",")
	result := strings.Join(parts, "-")
	fmt.Println(result)

	age, err := parseAge("42")
	if err != nil {
		fmt.Println("invalid number")
	} else {
		fmt.Println(age)
	}
	age, err = parseAge("abc")
	if err != nil {
		fmt.Println("invalid number")
	} else {
		fmt.Println(age)
	}

	//数字转字符串
	text := strconv.Itoa(95)
	fmt.Println(text)
	msg := fmt.Sprintf("score:%.2f", 95.5)
	fmt.Println(msg)

	fmt.Println(Max(3, 7))
	fmt.Println(Max(2.5, 1.5))

	fmt.Println(Contains([]string{"go", "k8s"}, "k8s"))
	fmt.Println(Contains([]string{"go", "k8s"}, "rust"))
}
